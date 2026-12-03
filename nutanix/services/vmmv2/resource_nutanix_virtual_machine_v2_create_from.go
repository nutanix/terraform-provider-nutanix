package vmmv2

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"strings"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	prismConfig "github.com/nutanix/ntnx-api-golang-clients/prism-go-client/v4/models/prism/v4/config"
	vmmPrismConfig "github.com/nutanix/ntnx-api-golang-clients/vmm-go-client/v4/models/prism/v4/config"
	"github.com/nutanix/ntnx-api-golang-clients/vmm-go-client/v4/models/vmm/v4/ahv/config"
	"github.com/nutanix/ntnx-api-golang-clients/vmm-go-client/v4/models/vmm/v4/content"
	templatesRequest "github.com/nutanix/ntnx-api-golang-clients/vmm-go-client/v4/models/vmm/v4/request/templates"
	vmRequest "github.com/nutanix/ntnx-api-golang-clients/vmm-go-client/v4/models/vmm/v4/request/vm"
	"github.com/terraform-providers/terraform-provider-nutanix/nutanix/common"
	"github.com/terraform-providers/terraform-provider-nutanix/nutanix/sdks/v4/vmm"
	"github.com/terraform-providers/terraform-provider-nutanix/utils"
)

// expandCreateFrom returns the template or vm reference set in create_from, both nil when it is not set.
// ExactlyOneOf is not used as this schema is also nested in other resources.
func expandCreateFrom(createFrom interface{}) (templateRef, vmRef map[string]interface{}, err error) {
	blocks := common.InterfaceToSlice(createFrom)
	if len(blocks) == 0 {
		return nil, nil, nil
	}
	if block, ok := blocks[0].(map[string]interface{}); ok {
		if refs := common.InterfaceToSlice(block["template_reference"]); len(refs) > 0 && refs[0] != nil {
			templateRef = refs[0].(map[string]interface{})
		}
		if refs := common.InterfaceToSlice(block["vm_reference"]); len(refs) > 0 && refs[0] != nil {
			vmRef = refs[0].(map[string]interface{})
		}
	}
	if (templateRef == nil) == (vmRef == nil) {
		return nil, nil, fmt.Errorf("create_from requires exactly one of template_reference or vm_reference")
	}
	return templateRef, vmRef, nil
}

// keepInheritedWhenUnset suppresses the diff on a block that is not set in config for a VM
// created with create_from, otherwise the next plan removes what the VM inherited.
func keepInheritedWhenUnset(argument string) schema.SchemaDiffSuppressFunc {
	return func(_, _, _ string, d *schema.ResourceData) bool {
		if d.Id() == "" || len(common.InterfaceToSlice(d.Get("create_from"))) == 0 {
			return false
		}
		return !isArgumentConfigured(d.GetRawConfig(), argument)
	}
}

// isArgumentConfigured returns true if the argument is set in config with a non-empty value.
func isArgumentConfigured(rawConfig cty.Value, argument string) bool {
	if rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute(argument) {
		return false
	}
	value := rawConfig.GetAttr(argument)
	if value.IsNull() {
		return false
	}
	// unknown values are set, an empty block list is not
	return !value.IsKnown() || !value.CanIterateElements() || value.LengthInt() > 0
}

// templateOverridableArguments are the arguments applied when the VM is deployed from a template.
var templateOverridableArguments = map[string]bool{
	"create_from": true, "cluster": true, "name": true, "num_sockets": true, "num_cores_per_socket": true,
	"num_threads_per_core": true, "memory_size_bytes": true, "nics": true, "guest_customization": true,
	"power_state": true, "wait_for_ip_timeout": true, "wait_for_ip_routable": true,
}

// cloneOverridableArguments are the arguments applied when the VM is cloned from another VM.
var cloneOverridableArguments = map[string]bool{
	"create_from": true, "name": true, "num_sockets": true, "num_cores_per_socket": true,
	"num_threads_per_core": true, "memory_size_bytes": true, "nics": true, "boot_config": true,
	"guest_customization": true, "power_state": true, "wait_for_ip_timeout": true, "wait_for_ip_routable": true,
}

// createOnlyArguments can only be set by the create VM API, the VM update does not handle them.
var createOnlyArguments = []string{"project", "availability_zone"}

// checkCreateFromArguments returns an error if an argument that cannot be applied to a VM
// created with create_from is set.
func checkCreateFromArguments(rawConfig cty.Value) error {
	for _, argument := range createOnlyArguments {
		if isArgumentConfigured(rawConfig, argument) {
			return fmt.Errorf("%s cannot be set with create_from, the VM keeps the %[1]s of the template or of the source VM", argument)
		}
	}
	return nil
}

// vmHasNics returns true if the VM has at least one NIC.
func vmHasNics(ctx context.Context, conn *vmm.Client, extID string) bool {
	resp, err := conn.VMAPIInstance.GetVmById(ctx, &vmRequest.GetVmByIdRequest{ExtId: utils.StringPtr(extID)})
	if err != nil {
		log.Printf("[WARN] could not read VM(%s) to check its NICs: %v", extID, err)
		return false
	}
	vm, ok := resp.Data.GetValue().(config.Vm)
	return ok && len(vm.Nics) > 0
}

// templateDeploymentForVM builds the request to deploy one VM from a template with the VM overrides.
func templateDeploymentForVM(template map[string]interface{}, vm *config.Vm) (*content.TemplateDeployment, error) {
	if vm.Cluster == nil || utils.StringValue(vm.Cluster.ExtId) == "" {
		return nil, fmt.Errorf("cluster.ext_id is required to deploy a VM from a template")
	}

	deployment := &content.TemplateDeployment{
		NumberOfVms:      utils.IntPtr(1),
		ClusterReference: vm.Cluster.ExtId,
		OverrideVmConfigMap: map[string]content.VmConfigOverride{
			"0": {
				Name:               vm.Name,
				NumSockets:         vm.NumSockets,
				NumCoresPerSocket:  vm.NumCoresPerSocket,
				NumThreadsPerCore:  vm.NumThreadsPerCore,
				MemorySizeBytes:    vm.MemorySizeBytes,
				Nics:               vm.Nics,
				GuestCustomization: vm.GuestCustomization,
			},
		},
	}
	if versionID, ok := template["version_id"].(string); ok && versionID != "" {
		deployment.VersionId = utils.StringPtr(versionID)
	}
	return deployment, nil
}

// deployVMFromTemplate deploys the VM from its template and returns the deploy task.
func deployVMFromTemplate(ctx context.Context, conn *vmm.Client, template map[string]interface{}, vm *config.Vm) (*string, diag.Diagnostics) {
	deployment, err := templateDeploymentForVM(template, vm)
	if err != nil {
		return nil, diag.FromErr(err)
	}

	aJSON, _ := json.MarshalIndent(deployment, "", " ")
	log.Printf("[DEBUG] Vm Deploy From Template Request Payload: %s", string(aJSON))
	resp, err := conn.TemplatesAPIInstance.DeployTemplate(ctx, &templatesRequest.DeployTemplateRequest{
		ExtId: utils.StringPtr(template["ext_id"].(string)),
		Body:  deployment,
	})
	if err != nil {
		return nil, diag.Errorf("error while deploying Virtual Machine from template : %v", err)
	}
	taskRef := resp.Data.GetValue().(vmmPrismConfig.TaskReference)
	return taskRef.ExtId, nil
}

// cloneOverrideForVM builds the clone request with the VM overrides.
func cloneOverrideForVM(vm *config.Vm) (*config.CloneOverrideParams, error) {
	override := &config.CloneOverrideParams{
		Name:               vm.Name,
		NumSockets:         vm.NumSockets,
		NumCoresPerSocket:  vm.NumCoresPerSocket,
		NumThreadsPerCore:  vm.NumThreadsPerCore,
		MemorySizeBytes:    vm.MemorySizeBytes,
		Nics:               vm.Nics,
		GuestCustomization: vm.GuestCustomization,
	}
	if vm.BootConfig != nil {
		override.BootConfig = config.NewOneOfCloneOverrideParamsBootConfig()
		if err := override.BootConfig.SetValue(vm.BootConfig.GetValue()); err != nil {
			return nil, err
		}
	}
	return override, nil
}

// cloneVMFromSource clones the source VM and returns the clone task.
func cloneVMFromSource(ctx context.Context, conn *vmm.Client, sourceExtID string, vm *config.Vm) (*string, diag.Diagnostics) {
	override, err := cloneOverrideForVM(vm)
	if err != nil {
		return nil, diag.FromErr(err)
	}

	source, err := conn.VMAPIInstance.GetVmById(ctx, &vmRequest.GetVmByIdRequest{ExtId: utils.StringPtr(sourceExtID)})
	if err != nil {
		return nil, diag.Errorf("error while reading the Virtual Machine to clone : %v", err)
	}
	args := map[string]interface{}{"If-Match": getEtagHeader(source, conn)}

	aJSON, _ := json.MarshalIndent(override, "", " ")
	log.Printf("[DEBUG] Vm Clone Request Payload: %s", string(aJSON))
	resp, err := conn.VMAPIInstance.CloneVm(ctx, &vmRequest.CloneVmRequest{ExtId: utils.StringPtr(sourceExtID), Body: override}, args)
	if err != nil {
		return nil, diag.Errorf("error while cloning Virtual Machine : %v", err)
	}
	taskRef := resp.Data.GetValue().(vmmPrismConfig.TaskReference)
	return taskRef.ExtId, nil
}

// clonedVMExtIDFromTask returns the ext id of the cloned VM, the clone task also lists the source VM.
func clonedVMExtIDFromTask(task prismConfig.Task, sourceExtID string) (*string, error) {
	for _, entity := range task.EntitiesAffected {
		if utils.StringValue(entity.Rel) == utils.RelEntityTypeVM && utils.StringValue(entity.ExtId) != sourceExtID {
			return entity.ExtId, nil
		}
	}
	return nil, fmt.Errorf("cloned Virtual Machine UUID not found in entities affected")
}

// ignoredArgumentsWarning returns a warning listing the configured arguments that are not applied at creation.
func ignoredArgumentsWarning(d *schema.ResourceData, origin string, overridable map[string]bool) diag.Diagnostics {
	ignored := ignoredArguments(d.GetRawConfig(), overridable)
	if len(ignored) == 0 {
		return nil
	}
	return diag.Diagnostics{{
		Severity: diag.Warning,
		Summary:  "Arguments not applied at creation",
		Detail: fmt.Sprintf("The VM was %s. The following arguments are not applied at creation and will be applied on the next apply: %s",
			origin, strings.Join(ignored, ", ")),
	}}
}

// ignoredArguments returns the sorted list of configured arguments that are not overridable.
func ignoredArguments(rawConfig cty.Value, overridable map[string]bool) []string {
	ignored := make([]string, 0)
	if rawConfig.IsNull() || !rawConfig.IsKnown() {
		return ignored
	}
	for name := range rawConfig.Type().AttributeTypes() {
		if !overridable[name] && isArgumentConfigured(rawConfig, name) {
			ignored = append(ignored, name)
		}
	}
	sort.Strings(ignored)
	return ignored
}
