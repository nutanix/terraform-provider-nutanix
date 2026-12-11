package vmmv2

import (
	"context"
	"encoding/json"
	"log"
	"reflect"
	"sort"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	taskPoll "github.com/nutanix/ntnx-api-golang-clients/prism-go-client/v4/models/prism/v4/config"
	import1 "github.com/nutanix/ntnx-api-golang-clients/prism-go-client/v4/models/prism/v4/request/tasks"
	vmmPrism "github.com/nutanix/ntnx-api-golang-clients/vmm-go-client/v4/models/prism/v4/config"
	vmmConfig "github.com/nutanix/ntnx-api-golang-clients/vmm-go-client/v4/models/vmm/v4/ahv/config"
	import2 "github.com/nutanix/ntnx-api-golang-clients/vmm-go-client/v4/models/vmm/v4/request/vm"
	conns "github.com/terraform-providers/terraform-provider-nutanix/nutanix"
	"github.com/terraform-providers/terraform-provider-nutanix/nutanix/common"
	"github.com/terraform-providers/terraform-provider-nutanix/utils"
)

// ResourceNutanixNGTInstallationV2 TF schema for NGT install/uninstall
func ResourceNutanixNGTInstallationV2() *schema.Resource {
	return &schema.Resource{
		CreateContext: ResourceNutanixNGTInstallationV4Create,
		ReadContext:   ResourceNutanixNGTInstallationV4Read,
		UpdateContext: ResourceNutanixNGTInstallationV4Update,
		DeleteContext: ResourceNutanixNGTInstallationV4Delete,
		Schema: map[string]*schema.Schema{
			"ext_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			"credential": {
				Type:     schema.TypeList,
				MaxItems: 1,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"username": {
							Type:     schema.TypeString,
							Required: true,
						},
						"password": {
							Type:      schema.TypeString,
							Required:  true,
							Sensitive: true,
						},
					},
				},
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
				DiffSuppressFunc: suppressNgtCapabilitiesOrderDiff(ngtCapabilitiesKey),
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
				DiffSuppressFunc: suppressNgtCapabilitiesOrderDiff(ngtCapabilitiesDeprecatedKey),
			},
			"reboot_preference": {
				Type:     schema.TypeList,
				MaxItems: 1,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"schedule_type": {
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validation.StringInSlice([]string{"SKIP", "IMMEDIATE", "LATER"}, false),
						},
						"schedule": {
							Type:     schema.TypeList,
							Optional: true,
							MaxItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"start_time": {
										Type:     schema.TypeString,
										Required: true,
									},
								},
							},
						},
					},
				},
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
				Optional: true,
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
		},
	}
}

// ResourceNutanixNGTInstallationV4Create Install NGT on Vm
func ResourceNutanixNGTInstallationV4Create(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	conn := meta.(*conns.Client).VmmAPI

	vmmExtID := utils.StringPtr(d.Get("ext_id").(string))

	log.Printf("[DEBUG] vmmExtId : %s", *vmmExtID)
	body := &vmmConfig.GuestToolsInstallConfig{}

	getGuestToolsByIdRequest := import2.GetGuestToolsByIdRequest{
		ExtId: vmmExtID,
	}
	readResp, err := conn.VMAPIInstance.GetGuestToolsById(ctx, &getGuestToolsByIdRequest)
	if err != nil {
		return diag.Errorf("error while fetching Vm NGT Configuration : %v", err)
	}

	//get the etag value
	args := make(map[string]interface{})
	args["If-Match"] = getEtagHeader(readResp, conn)

	// prepare the body
	if capabilities, ok := d.GetOk(ngtCapabilitiesConfigKey(d)); ok && len(capabilities.([]interface{})) > 0 {
		capabilitiesList := make([]vmmConfig.NgtCapability, 0)
		const two, three = 2, 3
		capabilityMap := map[string]interface{}{
			"SELF_SERVICE_RESTORE": two,
			"VSS_SNAPSHOT":         three,
		}
		for _, capabilityValue := range capabilities.([]interface{}) {
			var capabilityObj vmmConfig.NgtCapability
			pVal := capabilityMap[capabilityValue.(string)]
			if pVal != nil {
				capabilityObj = vmmConfig.NgtCapability(pVal.(int))
				capabilitiesList = append(capabilitiesList, capabilityObj)
			}
		}
		body.Capabilities = capabilitiesList
	}
	if credential, ok := d.GetOk("credential"); ok {
		credentialList := credential.([]interface{})
		credentialListStr := credentialList[0].(map[string]interface{})
		body.Credential = &vmmConfig.Credential{
			Username: utils.StringPtr(credentialListStr["username"].(string)),
			Password: utils.StringPtr(credentialListStr["password"].(string)),
		}
	}
	if rebootPreference, ok := d.GetOk("reboot_preference"); ok {
		if len(rebootPreference.([]interface{})) > 0 {
			rp := rebootPreference.([]interface{})[0].(map[string]interface{})
			const two, three, four = 2, 3, 4
			scheduleTypesMap := map[string]int{
				"SKIP":      two,
				"IMMEDIATE": three,
				"LATER":     four,
			}
			rebootPreferenceObj := &vmmConfig.RebootPreference{
				ScheduleType: (*vmmConfig.ScheduleType)(utils.IntPtr(scheduleTypesMap[(rp["schedule_type"].(string))])),
			}
			if scheduleType, ok := rp["schedule_type"].(string); ok && scheduleType == "LATER" {
				if schedule, ok := rp["schedule"]; ok && len(schedule.([]interface{})) > 0 {
					s := schedule.([]interface{})[0].(map[string]interface{})
					t, errTime := time.Parse(time.RFC3339, s["start_time"].(string))
					if errTime != nil {
						return diag.Errorf("error while installing gest tools : parsing start_time err:  %v", errTime)
					}
					rebootPreferenceObj.Schedule = &vmmConfig.RebootPreferenceSchedule{
						StartTime: utils.Time(t),
					}
				}
			}
			body.RebootPreference = rebootPreferenceObj
		}
	}

	aJSON, _ := json.Marshal(body)
	log.Printf("[DEBUG] Installing NGT Request Body: %s", aJSON)
	installVmGuestToolsRequest := import2.InstallVmGuestToolsRequest{
		ExtId: vmmExtID,
		Body:  body,
	}
	installResp, err := conn.VMAPIInstance.InstallVmGuestTools(ctx, &installVmGuestToolsRequest, args)
	if err != nil {
		return diag.Errorf("error while installing gest tools  : %v", err)
	}

	TaskRef := installResp.Data.GetValue().(vmmPrism.TaskReference)
	taskUUID := TaskRef.ExtId

	taskconn := meta.(*conns.Client).PrismAPI
	// Wait for the NGT to be installed
	stateConf := &resource.StateChangeConf{
		Pending: []string{"PENDING", "RUNNING", "QUEUED"},
		Target:  []string{"SUCCEEDED"},
		Refresh: common.TaskStateRefreshPrismTaskGroupFunc(ctx, taskconn, utils.StringValue(taskUUID)),
		Timeout: d.Timeout(schema.TimeoutCreate),
	}

	if _, errWaitTask := stateConf.WaitForStateContext(ctx); errWaitTask != nil {
		return diag.Errorf("error waiting for NGT installation (%s) to complete: %s", utils.StringValue(taskUUID), errWaitTask)
	}

	// Get UUID from TASK API
	getTaskByIdRequest := import1.GetTaskByIdRequest{
		ExtId: taskUUID,
	}
	taskResp, err := taskconn.TaskRefAPI.GetTaskById(ctx, &getTaskByIdRequest)
	if err != nil {
		return diag.Errorf("error while fetching NGT installation task (%s): %v", utils.StringValue(taskUUID), err)
	}
	taskDetails := taskResp.Data.GetValue().(taskPoll.Task)

	aJSON, _ = json.MarshalIndent(taskDetails, "", " ")
	log.Printf("[DEBUG] NGT Installation Task Details: %s", string(aJSON))

	uuid, err := common.ExtractEntityUUIDFromTask(taskDetails, utils.RelEntityTypeVM, "VM")
	if err != nil {
		return diag.FromErr(err)
	}
	d.SetId(utils.StringValue(uuid))

	// Delay/sleep for 1 Minute
	time.Sleep(1 * time.Minute)

	return ResourceNutanixNGTInstallationV4Read(ctx, d, meta)
}

// ResourceNutanixNGTInstallationV4Read Read NGT Configuration
func ResourceNutanixNGTInstallationV4Read(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	conn := meta.(*conns.Client).VmmAPI

	extID := d.Id()
	getGuestToolsByIdRequest := import2.GetGuestToolsByIdRequest{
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
	return nil
}

// ResourceNutanixNGTInstallationV4Update Update NGT Configuration
func ResourceNutanixNGTInstallationV4Update(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	conn := meta.(*conns.Client).VmmAPI

	extID := d.Get("ext_id").(string)

	getGuestToolsByIdRequest := import2.GetGuestToolsByIdRequest{
		ExtId: utils.StringPtr(extID),
	}
	readResp, err := conn.VMAPIInstance.GetGuestToolsById(ctx, &getGuestToolsByIdRequest)
	if err != nil {
		return diag.Errorf("error while fetching NGT  : %v", err)
	}
	args := make(map[string]interface{})
	args["If-Match"] = getEtagHeader(readResp, conn)

	getResp := readResp.Data.GetValue().(vmmConfig.GuestTools)
	updateSpec := getResp
	//
	// updateSpec.IsReachable = getResp.IsReachable
	//updateSpec.Version = getResp.Version
	//updateSpec.IsInstalled = getResp.IsInstalled
	//updateSpec.IsIsoInserted = getResp.IsIsoInserted
	//updateSpec.AvailableVersion = getResp.AvailableVersion
	//updateSpec.GuestOsVersion = getResp.GuestOsVersion
	//updateSpec.IsVssSnapshotCapable = getResp.IsVssSnapshotCapable
	//updateSpec.IsVmMobilityDriversInstalled = getResp.IsVmMobilityDriversInstalled

	if capabilitiesKey := ngtCapabilitiesConfigKey(d); d.HasChange(capabilitiesKey) {
		capabilities := d.Get(capabilitiesKey)
		capabilitiesList := make([]vmmConfig.NgtCapability, 0)
		const two, three = 2, 3
		capabilityMap := map[string]interface{}{
			"SELF_SERVICE_RESTORE": two,
			"VSS_SNAPSHOT":         three,
		}
		for _, capabilityValue := range capabilities.([]interface{}) {
			var capabilityObj vmmConfig.NgtCapability
			pVal := capabilityMap[capabilityValue.(string)]
			if pVal != nil {
				capabilityObj = vmmConfig.NgtCapability(pVal.(int))
				capabilitiesList = append(capabilitiesList, capabilityObj)
			}
		}
		updateSpec.Capabilities = capabilitiesList
	}

	if d.HasChange("is_enabled") {
		updateSpec.IsEnabled = utils.BoolPtr(d.Get("is_enabled").(bool))
	}

	aJSON, _ := json.Marshal(updateSpec)
	log.Printf("[DEBUG] updateSpec Update : %s", string(aJSON))

	if reflect.DeepEqual(getResp, updateSpec) {
		log.Printf("[DEBUG] NGT Configuration is same, no update required")
		return nil
	}

	updateGuestToolsByIdRequest := import2.UpdateGuestToolsByIdRequest{
		ExtId: utils.StringPtr(extID),
		Body:  &updateSpec,
	}
	resp, err := conn.VMAPIInstance.UpdateGuestToolsById(ctx, &updateGuestToolsByIdRequest, args)
	if err != nil {
		return diag.Errorf("error while updating gest tools  : %v", err)
	}

	TaskRef := resp.Data.GetValue().(vmmPrism.TaskReference)
	taskUUID := TaskRef.ExtId

	taskconn := meta.(*conns.Client).PrismAPI
	// Wait for the NGT to be updated
	stateConf := &resource.StateChangeConf{
		Pending: []string{"PENDING", "RUNNING", "QUEUED"},
		Target:  []string{"SUCCEEDED"},
		Refresh: common.TaskStateRefreshPrismTaskGroupFunc(ctx, taskconn, utils.StringValue(taskUUID)),
		Timeout: d.Timeout(schema.TimeoutUpdate),
	}

	if _, errWaitTask := stateConf.WaitForStateContext(ctx); errWaitTask != nil {
		return diag.Errorf("error waiting for NGT update (%s) to complete: %s", utils.StringValue(taskUUID), errWaitTask)
	}

	return ResourceNutanixNGTInstallationV4Read(ctx, d, meta)
}

// ResourceNutanixNGTInstallationV4Delete Uninstall NGT from Vm
func ResourceNutanixNGTInstallationV4Delete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	conn := meta.(*conns.Client).VmmAPI

	extID := d.Get("ext_id").(string)

	taskconn := meta.(*conns.Client).PrismAPI

	// This operation is async. Under cluster load (or during parallel destroys), the task can
	// sit queued and the VM ETag can change before it actually starts, leading to VM_ETAG_MISMATCH.
	// In that case, re-fetch the latest ETag and retry.
	const maxAttempts = 5
	var taskUUID *string
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		getVmByIdRequest := import2.GetVmByIdRequest{
			ExtId: utils.StringPtr(extID),
		}
		readResp, err := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
		if err != nil {
			return diag.Errorf("error while fetching Vm : %v", err)
		}
		args := make(map[string]interface{})
		args["If-Match"] = getEtagHeader(readResp, conn)

		uninstallVmGuestToolsRequest := import2.UninstallVmGuestToolsRequest{
			ExtId: utils.StringPtr(extID),
		}
		resp, err := conn.VMAPIInstance.UninstallVmGuestTools(ctx, &uninstallVmGuestToolsRequest, args)
		if err != nil {
			return diag.Errorf("error while uninstalling gest tools  : %v", err)
		}

		TaskRef := resp.Data.GetValue().(vmmPrism.TaskReference)
		taskUUID = TaskRef.ExtId

		stateConf := &resource.StateChangeConf{
			Pending: []string{"PENDING", "RUNNING", "QUEUED"},
			Target:  []string{"SUCCEEDED"},
			Refresh: common.TaskStateRefreshPrismTaskGroupFunc(ctx, taskconn, utils.StringValue(taskUUID)),
			Timeout: d.Timeout(schema.TimeoutDelete),
		}

		if _, errWaitTask := stateConf.WaitForStateContext(ctx); errWaitTask != nil {
			if attempt < maxAttempts && isVmmEtagMismatchErr(errWaitTask) {
				log.Printf("[DEBUG] NGT uninstall failed due to VM ETag mismatch (attempt %d/%d). Retrying with refreshed ETag. Task UUID: %s, error: %s",
					attempt, maxAttempts, utils.StringValue(taskUUID), errWaitTask)
				time.Sleep(2 * time.Second)
				continue
			}
			getTaskByIdRequest := import1.GetTaskByIdRequest{
				ExtId: taskUUID,
			}
			taskResp, err := taskconn.TaskRefAPI.GetTaskById(ctx, &getTaskByIdRequest)
			if err != nil {
				taskDetails := taskResp.Data.GetValue().(taskPoll.Task)
				aJSON, _ := json.MarshalIndent(taskDetails, "", " ")
				log.Printf("[DEBUG] NGT Uninstallation Task Details: %s", string(aJSON))
				return diag.Errorf("error while uninstalling gest tools, in Get UUID from TASK API  : %v", err)
			}
			taskDetails := taskResp.Data.GetValue().(taskPoll.Task)
			aJSON, _ := json.MarshalIndent(taskDetails, "", " ")
			log.Printf("[DEBUG] NGT Uninstallation Task Details: %s", string(aJSON))
		}
		break
	}
	return nil
}

// suppressNgtCapabilitiesOrderDiff ignores ordering differences in the capabilities list attr.
func suppressNgtCapabilitiesOrderDiff(attr string) schema.SchemaDiffSuppressFunc {
	return func(k, old, new string, d *schema.ResourceData) bool {
		log.Printf("[DEBUG] DiffSuppressFunc for %s", attr)

		if d.HasChange(attr) {
			oldCap, newCap := d.GetChange(attr)
			log.Printf("[DEBUG] oldCap : %v", oldCap)
			log.Printf("[DEBUG] newCap : %v", newCap)

			oldList := oldCap.([]interface{})
			newList := newCap.([]interface{})

			if len(oldList) != len(newList) {
				log.Printf("[DEBUG] capabilities are different")
				return false
			}

			sort.SliceStable(oldList, func(i, j int) bool {
				return oldList[i].(string) < oldList[j].(string)
			})
			sort.SliceStable(newList, func(i, j int) bool {
				return newList[i].(string) < newList[j].(string)
			})

			aJSON, _ := json.Marshal(oldList)
			log.Printf("[DEBUG] oldList : %s", aJSON)
			aJSON, _ = json.Marshal(newList)
			log.Printf("[DEBUG] newList : %s", aJSON)

			if reflect.DeepEqual(oldList, newList) {
				log.Printf("[DEBUG] capabilities are same")
				return true
			}
			log.Printf("[DEBUG] capabilities are different")
			return false
		}
		return false
	}
}
