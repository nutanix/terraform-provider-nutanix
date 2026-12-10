package vmmv2

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	taskPoll "github.com/nutanix/ntnx-api-golang-clients/prism-go-client/v4/models/prism/v4/config"
	import4 "github.com/nutanix/ntnx-api-golang-clients/prism-go-client/v4/models/prism/v4/request/tasks"
	vmmPrism "github.com/nutanix/ntnx-api-golang-clients/vmm-go-client/v4/models/prism/v4/config"
	vmmConfig "github.com/nutanix/ntnx-api-golang-clients/vmm-go-client/v4/models/vmm/v4/ahv/config"
	import3 "github.com/nutanix/ntnx-api-golang-clients/vmm-go-client/v4/models/vmm/v4/request/vm"
	conns "github.com/terraform-providers/terraform-provider-nutanix/nutanix"
	"github.com/terraform-providers/terraform-provider-nutanix/nutanix/common"
	"github.com/terraform-providers/terraform-provider-nutanix/utils"
)

// ResourceNutanixNGTInsertIsoV2 TF schema for NGT install/uninstall
func ResourceNutanixNGTInsertIsoV2() *schema.Resource {
	return &schema.Resource{
		CreateContext: ResourceNutanixNGTInsertIsoV2Create,
		ReadContext:   ResourceNutanixNGTInsertIsoV2Read,
		UpdateContext: ResourceNutanixNGTInsertIsoV2Update,
		DeleteContext: ResourceNutanixNGTInsertIsoV2Delete,
		Schema: map[string]*schema.Schema{
			"ext_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			ngtCapabilitiesKey: {
				Type:          schema.TypeList,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{ngtCapabilitiesDeprecatedKey},
				Elem: &schema.Schema{
					Type:         schema.TypeString,
					ValidateFunc: validation.StringInSlice([]string{"SELF_SERVICE_RESTORE", "VSS_SNAPSHOT"}, false),
				},
			},
			ngtCapabilitiesDeprecatedKey: {
				Type:          schema.TypeList,
				Optional:      true,
				Computed:      true,
				Deprecated:    ngtCapabilitiesDeprecationMsg,
				ConflictsWith: []string{ngtCapabilitiesKey},
				Elem: &schema.Schema{
					Type:         schema.TypeString,
					ValidateFunc: validation.StringInSlice([]string{"SELF_SERVICE_RESTORE", "VSS_SNAPSHOT"}, false),
				},
			},
			"is_config_only": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"version": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"is_installed": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"is_enabled": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"is_iso_inserted": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"available_version": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"guest_os_version": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"is_reachable": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"is_vss_snapshot_capable": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"is_vm_mobility_drivers_installed": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"cdrom_ext_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"vm_ext_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"action": {
				Type:         schema.TypeString,
				Optional:     true,
				Default:      "insert",
				ValidateFunc: validation.StringInSlice([]string{"insert", "eject"}, false),
			},
		},
	}
}

// Install NGT on Vm
func ResourceNutanixNGTInsertIsoV2Create(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	conn := meta.(*conns.Client).VmmAPI

	if action, ok := d.GetOk("action"); ok && action.(string) == "insert" {
		extID := d.Get("ext_id")
		getGuestToolsByIdRequest := import3.GetGuestToolsByIdRequest{
			ExtId: utils.StringPtr(extID.(string)),
		}
		readResp, err := conn.VMAPIInstance.GetGuestToolsById(ctx, &getGuestToolsByIdRequest)
		if err != nil {
			return diag.Errorf("error while fetching Vm : %v", err)
		}
		args := make(map[string]interface{})
		args["If-Match"] = getEtagHeader(readResp, conn)

		body := &vmmConfig.GuestToolsInsertConfig{}

		// prepare the body
		if capabilities, ok := d.GetOk(ngtCapabilitiesConfigKey(d)); ok {
			capabilitiesList := capabilities.([]interface{})
			capabilitiesSet := make(map[vmmConfig.NgtCapability]bool)
			// capabilitiesListStr := make([]string, len(capabilitiesList))
			for _, v := range capabilitiesList {
				var cap vmmConfig.NgtCapability
				if v.(string) == "SELF_SERVICE_RESTORE" {
					cap = 2 // Assuming 2 represents SELF_SERVICE_RESTORE
				} else if v.(string) == "VSS_SNAPSHOT" {
					cap = 3 // Assuming 3 represents VSS_SNAPSHOT
				}
				// Step 3: Add capability to the set
				capabilitiesSet[cap] = true
			}
			// Convert the set back to a slice for the API call
			capabilitiesListStr := make([]vmmConfig.NgtCapability, 0, len(capabilitiesSet))
			for cap := range capabilitiesSet {
				capabilitiesListStr = append(capabilitiesListStr, cap)
			}

			body.Capabilities = capabilitiesListStr
		}

		if isConfigOnly, ok := d.GetOk("is_config_only"); ok {
			body.IsConfigOnly = utils.BoolPtr(isConfigOnly.(bool))
		}

		aJSON, _ := json.MarshalIndent(body, "", "  ")
		log.Printf("[DEBUG] Inserting NGT ISO Request Body: %s", string(aJSON))

		insertVmGuestToolsRequest := import3.InsertVmGuestToolsRequest{
			ExtId: utils.StringPtr(extID.(string)),
			Body:  body,
		}
		resp, err := conn.VMAPIInstance.InsertVmGuestTools(ctx, &insertVmGuestToolsRequest, args)
		if err != nil {
			return diag.Errorf("error while Inserting  gest tools ISO : %v", err)
		}

		TaskRef := resp.Data.GetValue().(vmmPrism.TaskReference)
		taskUUID := TaskRef.ExtId

		taskconn := meta.(*conns.Client).PrismAPI
		// Wait for the NGT ISO to be inserted
		stateConf := &resource.StateChangeConf{
			Pending: []string{"PENDING", "RUNNING", "QUEUED"},
			Target:  []string{"SUCCEEDED"},
			Refresh: common.TaskStateRefreshPrismTaskGroupFunc(ctx, taskconn, utils.StringValue(taskUUID)),
			Timeout: d.Timeout(schema.TimeoutCreate),
		}

		if _, errWaitTask := stateConf.WaitForStateContext(ctx); errWaitTask != nil {
			return diag.Errorf("error waiting for NGT ISO insert (%s) to complete: %s", utils.StringValue(taskUUID), errWaitTask)
		}

		// Get UUID from TASK API
		getTaskByIdRequest := import4.GetTaskByIdRequest{
			ExtId: utils.StringPtr(*taskUUID),
		}
		taskResp, err := taskconn.TaskRefAPI.GetTaskById(ctx, &getTaskByIdRequest)
		if err != nil {
			return diag.Errorf("error while fetching NGT ISO insert task (%s): %v", utils.StringValue(taskUUID), err)
		}
		taskDetails := taskResp.Data.GetValue().(taskPoll.Task)

		aJSON, _ = json.MarshalIndent(taskDetails, "", "  ")
		log.Printf("[DEBUG] NGT ISO Insert Task Details: %s", string(aJSON))

		for _, entity := range taskDetails.EntitiesAffected {
			if utils.StringValue(entity.Rel) == utils.RelEntityTypeCDROM {
				d.Set("cdrom_ext_id", utils.StringValue(entity.ExtId))
			}
		}

		// This is an action resource that does not maintain state.
		// The resource ID is set to the task ExtId for traceability.
		d.SetId(utils.StringValue(taskDetails.ExtId))

		return ResourceNutanixNGTInsertIsoV2Read(ctx, d, meta)
	}
	return diag.Errorf("Action %s is not supported for NGT ISO Insert", d.Get("action").(string))
}

// Read NGT Configuration
func ResourceNutanixNGTInsertIsoV2Read(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	conn := meta.(*conns.Client).VmmAPI

	extID := d.Get("ext_id").(string)
	getGuestToolsByIdRequest := import3.GetGuestToolsByIdRequest{
		ExtId: utils.StringPtr(extID),
	}
	resp, err := conn.VMAPIInstance.GetGuestToolsById(ctx, &getGuestToolsByIdRequest)
	if err != nil {
		return diag.Errorf("error while fetching Gest Tool : %v", err)
	}
	getResp := resp.Data.GetValue().(vmmConfig.GuestTools)

	if err := d.Set("version", getResp.Version); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("is_installed", getResp.IsInstalled); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("is_enabled", getResp.IsEnabled); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("is_iso_inserted", getResp.IsIsoInserted); err != nil {
		return diag.FromErr(err)
	}
	if err := setNgtCapabilities(d, flattenCapabilities(getResp.Capabilities)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("available_version", getResp.AvailableVersion); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("guest_os_version", getResp.GuestOsVersion); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("is_reachable", getResp.IsReachable); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("is_vss_snapshot_capable", getResp.IsVssSnapshotCapable); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("is_vm_mobility_drivers_installed", getResp.IsVmMobilityDriversInstalled); err != nil {
		return diag.FromErr(err)
	}
	// Check if cdrom_ext_id is present and not null in the state file
	cdromExtID, cdromExists := d.GetOk("cdrom_ext_id")
	if cdromExists && cdromExtID != nil && cdromExtID.(string) != "" {
		if err := d.Set("cdrom_ext_id", cdromExtID.(string)); err != nil {
			return diag.FromErr(err)
		}
	} else {
		// We need to find the CD-ROM ext id with iso_type GUEST_TOOLS, if possible
		getVmByIdRequest := import3.GetVmByIdRequest{
			ExtId: utils.StringPtr(extID),
		}
		vmResp, err := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
		if err != nil {
			return diag.Errorf("error while fetching vm details which helps us to set cdrom_ext_id : %v", err)
		}
		vmObj := vmResp.Data.GetValue().(vmmConfig.Vm)
		// Check that CdRoms is not nil and loop through the CdRoms to find the GUEST_TOOLS ISO
		if len(vmObj.CdRoms) > 0 {
			for _, cdrom := range vmObj.CdRoms {
				if cdrom.IsoType.GetName() == "GUEST_TOOLS" {
					if err := d.Set("cdrom_ext_id", utils.StringValue(cdrom.ExtId)); err != nil {
						return diag.FromErr(err)
					}
					break
				}
			}
		}
	}
	// Set the vm_ext_id to the state file
	if err := d.Set("vm_ext_id", extID); err != nil {
		return diag.FromErr(err)
	}
	return nil
}

// ResourceNutanixNGTInsertIsoV2Update  Not supported
func ResourceNutanixNGTInsertIsoV2Update(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	if action, ok := d.GetOk("action"); ok && action.(string) == "eject" {
		log.Printf("[DEBUG] ResourceNutanixNGTInsertIsoV2Update : Action %s", action.(string))
		diags := ejectCdromISO(ctx, d, meta)
		if diags.HasError() {
			// Ejection failed, set the action to INSERT to avoid Terraform from saving "EJECT" in state
			d.Set("action", "insert")
			return diags
		}
		return ResourceNutanixNGTInsertIsoV2Read(ctx, d, meta)
	}
	return ResourceNutanixNGTInsertIsoV2Create(ctx, d, meta)
}

// ResourceNutanixNGTInsertIsoV2Delete eject the ngt iso from the cd-rom of the vm
func ResourceNutanixNGTInsertIsoV2Delete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	log.Printf("[DEBUG] ResourceNutanixNGTInsertIsoV2Delete : Ejecting NGT ISO from the CD-ROM %s of the VM %s", d.Get("cdrom_ext_id").(string), d.Get("vm_ext_id").(string))

	cdromExtID, cdromExists := d.GetOk("cdrom_ext_id")
	if action, ok := d.GetOk("action"); ok && action.(string) == "eject" || !cdromExists || cdromExtID.(string) == "" {
		return diag.Diagnostics{{
			Severity: diag.Warning,
			Summary:  "NGT ISO is not inserted on the CD-ROM of the VM or ejected earlier using an action, Ignoring the request to eject the NGT ISO",
		}}
	}
	return ejectCdromISO(ctx, d, meta)
}

func ejectCdromISO(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	conn := meta.(*conns.Client).VmmAPI
	vmExtID := d.Get("vm_ext_id").(string)
	cdromVal, cdromExists := d.GetOk("cdrom_ext_id")
	if !cdromExists || cdromVal == nil || cdromVal.(string) == "" {
		log.Printf("[DEBUG] ejectCdromISO: cdrom_ext_id is empty or not set, ISO was already ejected. Skipping.")
		return diag.Diagnostics{{
			Severity: diag.Warning,
			Summary:  "NGT ISO was already ejected (cdrom_ext_id is empty), skipping eject operation",
		}}
	}
	extID := cdromVal.(string)
	log.Printf("[DEBUG] Ejecting ISO from the CD-ROM %s of the VM %s", extID, vmExtID)

	// This operation is async. Under cluster load, the task may sit in QUEUED state for a
	// long time, and the VM ETag can change before the task actually starts, leading to a
	// VM_ETAG_MISMATCH failure. In that case, re-fetch the latest ETag and retry.
	const maxAttempts = 5
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		getVmByIdRequest := import3.GetVmByIdRequest{
			ExtId: utils.StringPtr(vmExtID),
		}
		readResp, err := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
		if err != nil {
			return diag.Errorf("error while reading vm : %v", err)
		}
		// Extract E-Tag Header
		args := make(map[string]interface{})
		args["If-Match"] = getEtagHeader(readResp, conn)

		// Eject the ISO from the CD-ROM of the VM
		ejectCdRomByIdRequest := import3.EjectCdRomByIdRequest{
			VmExtId: utils.StringPtr(vmExtID),
			ExtId:   utils.StringPtr(extID),
		}
		resp, err := conn.VMAPIInstance.EjectCdRomById(ctx, &ejectCdRomByIdRequest, args)
		if err != nil {
			return diag.Errorf("error while ejecting cd-rom : %v", err)
		}

		TaskRef := resp.Data.GetValue().(vmmPrism.TaskReference)
		taskUUID := TaskRef.ExtId

		taskconn := meta.(*conns.Client).PrismAPI

		// Wait for the CD-ROM to be ejected
		stateConf := &resource.StateChangeConf{
			Pending: []string{"PENDING", "RUNNING", "QUEUED"},
			Target:  []string{"SUCCEEDED"},
			Refresh: common.TaskStateRefreshPrismTaskGroupFunc(ctx, taskconn, utils.StringValue(taskUUID)),
			Timeout: d.Timeout(schema.TimeoutDelete),
		}

		if _, errWaitTask := stateConf.WaitForStateContext(ctx); errWaitTask != nil {
			// Retry only for the known ETag mismatch failure mode.
			if attempt < maxAttempts && isVmmEtagMismatchErr(errWaitTask) {
				log.Printf("[DEBUG] ISO EJECTION failed due to VM ETag mismatch (attempt %d/%d). Retrying with refreshed ETag. Task UUID: %s, error: %s",
					attempt, maxAttempts, utils.StringValue(taskUUID), errWaitTask)
				time.Sleep(2 * time.Second)
				continue
			}
			return diag.Errorf("ISO EJECTION FAILED: REASON: %s : Task UUID: %s", errWaitTask, utils.StringValue(taskUUID))
		}
		return nil
	}

	// Unreachable because the loop always returns on success or failure.
	return nil
}
