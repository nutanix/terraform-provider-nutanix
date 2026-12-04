package vmmv2

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	prismConfig "github.com/nutanix/ntnx-api-golang-clients/vmm-go-client/v4/models/prism/v4/config"
	"github.com/nutanix/ntnx-api-golang-clients/vmm-go-client/v4/models/vmm/v4/ahv/config"
	import1 "github.com/nutanix/ntnx-api-golang-clients/vmm-go-client/v4/models/vmm/v4/request/vm"
	conns "github.com/terraform-providers/terraform-provider-nutanix/nutanix"
	"github.com/terraform-providers/terraform-provider-nutanix/nutanix/common"
	"github.com/terraform-providers/terraform-provider-nutanix/nutanix/sdks/v4/vmm"
	"github.com/terraform-providers/terraform-provider-nutanix/utils"
)

const (
	DefaultTimeoutCreate = 15 * time.Minute
	DefaultTimeoutUpdate = 15 * time.Minute
	DefaultTimeoutDelete = 15 * time.Minute
)

// ExpandDiskFunc converts a list of disk config (interface{}) to SDK disk types.
// Used by ApplyDiskDeletions, ApplyDiskUpdates, ApplyDiskAdditions so callers can pass their resource-specific expandDisk.
type ExpandDiskFunc func(disks []interface{}) []config.Disk

func getEtagHeader(resp interface{}, conn *vmm.Client) *string {
	// Extract E-Tag Header
	etagValue := conn.VMAPIInstance.ApiClient.GetEtag(resp)
	return utils.StringPtr(etagValue)
}

func isVmmEtagMismatchErr(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "If-Match header value passed") ||
		strings.Contains(msg, "VM_ETAG_MISMATCH") ||
		strings.Contains(msg, "VMM-30303")
}

// isVmmNotFoundErr reports whether err indicates the VM is already gone.
// Sync promote can delete the source VM while a terraform destroy delete-task
// is still running; treat that as successful destroy.
func isVmmNotFoundErr(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "because it is not found") ||
		strings.Contains(msg, "could not find the entity") ||
		strings.Contains(msg, "entity not found") ||
		strings.Contains(msg, "\"code\":\"404\"") ||
		(strings.Contains(msg, "not found") && strings.Contains(msg, "vm"))
}

func backingVMDisk(backingInfo *config.OneOfDiskBackingInfo) (config.VmDisk, bool) {
	if backingInfo == nil {
		return config.VmDisk{}, false
	}
	vmDisk, ok := backingInfo.GetValue().(config.VmDisk)
	return vmDisk, ok
}

// buildDiskUpdateSpec returns the UpdateDiskById body for a disk and whether it differs
// from the current disk. The body starts from the disk as returned by the API, so values
// the API treats as non-updatable are sent back unchanged. The data source and storage
// container are dropped (the API rejects them on update), then the configured address,
// size and flash mode are applied when they differ from the current ones.
func buildDiskUpdateSpec(current, desired config.Disk) (config.Disk, bool) {
	currentVMDisk, ok := backingVMDisk(current.BackingInfo)
	if !ok {
		return desired, true
	}

	body := current
	changed := false

	if want := desired.DiskAddress; want != nil {
		address := config.DiskAddress{}
		if current.DiskAddress != nil {
			address = *current.DiskAddress
		}
		if want.BusType != nil && (address.BusType == nil || *address.BusType != *want.BusType) {
			address.BusType = want.BusType
			changed = true
		}
		if want.Index != nil && (address.Index == nil || *address.Index != *want.Index) {
			address.Index = utils.IntPtr(*want.Index)
			changed = true
		}
		body.DiskAddress = &address
	}

	vmDisk := currentVMDisk
	vmDisk.DataSource = nil
	vmDisk.StorageContainer = nil
	if desiredVMDisk, ok := backingVMDisk(desired.BackingInfo); ok {
		if size := desiredVMDisk.DiskSizeBytes; size != nil && (vmDisk.DiskSizeBytes == nil || *vmDisk.DiskSizeBytes != *size) {
			vmDisk.DiskSizeBytes = utils.Int64Ptr(*size)
			changed = true
		}
		if want := desiredVMDisk.StorageConfig; want != nil && want.IsFlashModeEnabled != nil {
			currentConfig := vmDisk.StorageConfig
			currentFlashMode := currentConfig != nil && currentConfig.IsFlashModeEnabled != nil && *currentConfig.IsFlashModeEnabled
			if *want.IsFlashModeEnabled != currentFlashMode {
				storageConfig := config.NewVmDiskStorageConfig()
				if currentConfig != nil {
					*storageConfig = *currentConfig
				}
				storageConfig.IsFlashModeEnabled = utils.BoolPtr(*want.IsFlashModeEnabled)
				vmDisk.StorageConfig = storageConfig
				changed = true
			}
		}
	}
	if vmDisk.ObjectType_ == nil {
		vmDisk.ObjectType_ = config.NewVmDisk().ObjectType_
	}
	backingInfo := config.NewOneOfDiskBackingInfo()
	backingInfo.SetValue(vmDisk)
	body.BackingInfo = backingInfo

	return body, changed
}

func waitForDiskTask(ctx context.Context, d *schema.ResourceData, meta interface{}, taskUUID *string, timeoutType string, operation string) diag.Diagnostics {
	taskconn := meta.(*conns.Client).PrismAPI
	stateConf := &resource.StateChangeConf{
		Pending: []string{"PENDING", "RUNNING", "QUEUED"},
		Target:  []string{"SUCCEEDED"},
		Refresh: common.TaskStateRefreshPrismTaskGroupFunc(ctx, taskconn, utils.StringValue(taskUUID)),
		Timeout: d.Timeout(timeoutType),
	}
	if _, errWait := stateConf.WaitForStateContext(ctx); errWait != nil {
		return diag.Errorf("error waiting for disk (%s) to %s: %s", utils.StringValue(taskUUID), operation, errWait)
	}
	return nil
}

// ApplyDiskDeletions deletes the given disks from the VM and waits for each task.
func ApplyDiskDeletions(ctx context.Context, d *schema.ResourceData, meta interface{}, conn *vmm.Client, vmID string, deletedDisks []interface{}, expandDisk ExpandDiskFunc) diag.Diagnostics {
	if len(deletedDisks) == 0 {
		return nil
	}
	for _, disk := range deletedDisks {
		diskInputs := expandDisk([]interface{}{disk})
		if len(diskInputs) == 0 {
			continue
		}
		diskInput := diskInputs[0]
		diskExtID := diskInput.ExtId
		getVmByIdRequest := import1.GetVmByIdRequest{
			ExtId: utils.StringPtr(vmID),
		}
		readVMResp, err := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
		if err != nil {
			return diag.Errorf("error while fetching vm : %v", err)
		}
		args := make(map[string]interface{})
		args["If-Match"] = getEtagHeader(readVMResp, conn)

		deleteDiskByIdRequest := import1.DeleteDiskByIdRequest{
			VmExtId: utils.StringPtr(vmID),
			ExtId:   diskExtID,
		}
		resp, err := conn.VMAPIInstance.DeleteDiskById(ctx, &deleteDiskByIdRequest, args)
		if err != nil {
			return diag.Errorf("error while deleting Disk : %v", err)
		}
		taskRef := resp.Data.GetValue().(prismConfig.TaskReference)
		if err := waitForDiskTask(ctx, d, meta, taskRef.ExtId, schema.TimeoutDelete, "be deleted"); err != nil {
			return err
		}
	}
	return nil
}

// ApplyDiskUpdates updates the given disks on the VM and waits for each task.
// Each request body is built from the disk as currently returned by the API (see buildDiskUpdateSpec).
func ApplyDiskUpdates(ctx context.Context, d *schema.ResourceData, meta interface{}, conn *vmm.Client, vmID string, updatedDisks []interface{}, expandDisk ExpandDiskFunc) diag.Diagnostics {
	if len(updatedDisks) == 0 {
		return nil
	}
	for _, disk := range updatedDisks {
		diskInputs := expandDisk([]interface{}{disk})
		if len(diskInputs) == 0 {
			continue
		}
		diskExtID := diskInputs[0].ExtId
		if diskExtID == nil {
			return diag.Errorf("error while updating Disk : missing disk ext_id")
		}

		getDiskByIdRequest := import1.GetDiskByIdRequest{
			VmExtId: utils.StringPtr(vmID),
			ExtId:   diskExtID,
		}
		readDiskResp, err := conn.VMAPIInstance.GetDiskById(ctx, &getDiskByIdRequest)
		if err != nil {
			return diag.Errorf("error while fetching Disk %s : %v", utils.StringValue(diskExtID), err)
		}
		if readDiskResp.Data == nil {
			return diag.Errorf("error while fetching Disk %s : empty response", utils.StringValue(diskExtID))
		}
		currentDisk, ok := readDiskResp.Data.GetValue().(config.Disk)
		if !ok {
			return diag.Errorf("error while fetching Disk %s : unexpected response type %T", utils.StringValue(diskExtID), readDiskResp.Data.GetValue())
		}

		diskInput, changed := buildDiskUpdateSpec(currentDisk, diskInputs[0])
		if !changed {
			log.Printf("[DEBUG] Disk %s already matches the configuration, skipping update", utils.StringValue(diskExtID))
			continue
		}

		getVmByIdRequest := import1.GetVmByIdRequest{
			ExtId: utils.StringPtr(vmID),
		}
		readVMResp, err := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
		if err != nil {
			return diag.Errorf("error while fetching vm : %v", err)
		}
		args := make(map[string]interface{})
		args["If-Match"] = getEtagHeader(readVMResp, conn)

		updateDiskByIdRequest := import1.UpdateDiskByIdRequest{
			VmExtId: utils.StringPtr(vmID),
			ExtId:   diskExtID,
			Body:    &diskInput,
		}
		resp, err := conn.VMAPIInstance.UpdateDiskById(ctx, &updateDiskByIdRequest, args)
		if err != nil {
			return diag.Errorf("error while updating Disk : %v", err)
		}
		taskRef := resp.Data.GetValue().(prismConfig.TaskReference)
		if err := waitForDiskTask(ctx, d, meta, taskRef.ExtId, schema.TimeoutUpdate, "be updated"); err != nil {
			return err
		}
	}
	return nil
}

// ApplyDiskAdditions creates the given disks on the VM and waits for each task.
func ApplyDiskAdditions(ctx context.Context, d *schema.ResourceData, meta interface{}, conn *vmm.Client, vmID string, addedDisks []interface{}, expandDisk ExpandDiskFunc) diag.Diagnostics {
	if len(addedDisks) == 0 {
		return nil
	}
	for _, disk := range addedDisks {
		diskInputs := expandDisk([]interface{}{disk})
		if len(diskInputs) == 0 {
			continue
		}
		diskInput := diskInputs[0]
		getVmByIdRequest := import1.GetVmByIdRequest{
			ExtId: utils.StringPtr(vmID),
		}
		readVMResp, err := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
		if err != nil {
			return diag.Errorf("error while fetching vm : %v", err)
		}
		args := make(map[string]interface{})
		args["If-Match"] = getEtagHeader(readVMResp, conn)

		createDiskRequest := import1.CreateDiskRequest{
			VmExtId: utils.StringPtr(vmID),
			Body:    &diskInput,
		}
		resp, err := conn.VMAPIInstance.CreateDisk(ctx, &createDiskRequest, args)
		if err != nil {
			return diag.Errorf("error while creating Disk : %v", err)
		}
		taskRef := resp.Data.GetValue().(prismConfig.TaskReference)
		if err := waitForDiskTask(ctx, d, meta, taskRef.ExtId, schema.TimeoutCreate, "add"); err != nil {
			return err
		}
	}
	return nil
}
