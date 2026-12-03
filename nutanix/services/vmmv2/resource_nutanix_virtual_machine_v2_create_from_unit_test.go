package vmmv2

import (
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	prismConfig "github.com/nutanix/ntnx-api-golang-clients/prism-go-client/v4/models/prism/v4/config"
	"github.com/nutanix/ntnx-api-golang-clients/vmm-go-client/v4/models/vmm/v4/ahv/config"
	"github.com/stretchr/testify/require"
	"github.com/terraform-providers/terraform-provider-nutanix/utils"
)

func TestUnitVirtualMachineV2CreateFromSchema(t *testing.T) {
	r := ResourceNutanixVirtualMachineV2()
	require.NoError(t, r.InternalValidate(nil, true))

	createFrom := r.Schema["create_from"]
	require.True(t, createFrom.Optional)
	require.True(t, createFrom.ForceNew, "the origin of an existing VM cannot change")
	require.Equal(t, 1, createFrom.MaxItems)
	elem := createFrom.Elem.(*schema.Resource).Schema
	template := elem["template_reference"].Elem.(*schema.Resource).Schema
	require.True(t, template["ext_id"].Required)
	require.True(t, template["version_id"].Optional)
	require.True(t, template["version_id"].ForceNew)
	require.True(t, elem["vm_reference"].Elem.(*schema.Resource).Schema["ext_id"].Required)
}

func TestUnitExpandCreateFrom(t *testing.T) {
	ref := []interface{}{map[string]interface{}{"ext_id": "id-1"}}
	none := []interface{}{}

	templateRef, vmRef, err := expandCreateFrom(none)
	require.NoError(t, err)
	require.Nil(t, templateRef)
	require.Nil(t, vmRef)

	templateRef, vmRef, err = expandCreateFrom([]interface{}{map[string]interface{}{"template_reference": ref, "vm_reference": none}})
	require.NoError(t, err)
	require.Equal(t, "id-1", templateRef["ext_id"])
	require.Nil(t, vmRef)

	templateRef, vmRef, err = expandCreateFrom([]interface{}{map[string]interface{}{"template_reference": none, "vm_reference": ref}})
	require.NoError(t, err)
	require.Nil(t, templateRef)
	require.Equal(t, "id-1", vmRef["ext_id"])

	_, _, err = expandCreateFrom([]interface{}{map[string]interface{}{"template_reference": ref, "vm_reference": ref}})
	require.Error(t, err, "both references")
	_, _, err = expandCreateFrom([]interface{}{map[string]interface{}{"template_reference": none, "vm_reference": none}})
	require.Error(t, err, "no reference")
	_, _, err = expandCreateFrom([]interface{}{nil})
	require.Error(t, err, "empty block")
}

func TestUnitTemplateDeploymentForVM(t *testing.T) {
	vm := &config.Vm{
		Name:              utils.StringPtr("vm-from-template"),
		NumSockets:        utils.IntPtr(2),
		NumCoresPerSocket: utils.IntPtr(1),
		MemorySizeBytes:   utils.Int64Ptr(4294967296),
		Cluster:           &config.ClusterReference{ExtId: utils.StringPtr("cluster-1")},
		Nics:              []config.Nic{{}},
	}

	t.Run("one VM with the overridable arguments", func(t *testing.T) {
		got, err := templateDeploymentForVM(map[string]interface{}{"ext_id": "template-1", "version_id": ""}, vm)
		require.NoError(t, err)
		require.Equal(t, 1, utils.IntValue(got.NumberOfVms))
		require.Equal(t, "cluster-1", utils.StringValue(got.ClusterReference))
		require.Nil(t, got.VersionId)
		require.Len(t, got.OverrideVmConfigMap, 1)
		override := got.OverrideVmConfigMap["0"]
		require.Equal(t, "vm-from-template", utils.StringValue(override.Name))
		require.Equal(t, 2, utils.IntValue(override.NumSockets))
		require.Equal(t, 1, utils.IntValue(override.NumCoresPerSocket))
		require.Nil(t, override.NumThreadsPerCore)
		require.Equal(t, int64(4294967296), utils.Int64Value(override.MemorySizeBytes))
		require.Len(t, override.Nics, 1)
		require.Nil(t, override.GuestCustomization)
	})

	t.Run("pinned template version", func(t *testing.T) {
		got, err := templateDeploymentForVM(map[string]interface{}{"ext_id": "template-1", "version_id": "version-2"}, vm)
		require.NoError(t, err)
		require.Equal(t, "version-2", utils.StringValue(got.VersionId))
	})

	t.Run("cluster is required", func(t *testing.T) {
		_, err := templateDeploymentForVM(map[string]interface{}{"ext_id": "template-1"}, &config.Vm{})
		require.ErrorContains(t, err, "cluster.ext_id is required")
	})
}

func TestUnitTemplateIgnoredArguments(t *testing.T) {
	rawConfig := cty.ObjectVal(map[string]cty.Value{
		"name":         cty.StringVal("vm-from-template"),
		"num_sockets":  cty.NumberIntVal(2),
		"create_from":  cty.ListVal([]cty.Value{cty.EmptyObjectVal}),
		"power_state":  cty.StringVal("ON"),
		"description":  cty.StringVal("not overridable"),
		"disks":        cty.ListVal([]cty.Value{cty.EmptyObjectVal}),
		"cd_roms":      cty.ListValEmpty(cty.EmptyObject),
		"machine_type": cty.NullVal(cty.String),
	})
	require.Equal(t, []string{"description", "disks"}, ignoredArguments(rawConfig, templateOverridableArguments))
	require.Empty(t, ignoredArguments(cty.NullVal(cty.EmptyObject), templateOverridableArguments))

	// boot_config is applied by a clone, cluster is not
	rawConfig = cty.ObjectVal(map[string]cty.Value{
		"boot_config": cty.ListVal([]cty.Value{cty.EmptyObjectVal}),
		"cluster":     cty.ListVal([]cty.Value{cty.EmptyObjectVal}),
	})
	require.Equal(t, []string{"cluster"}, ignoredArguments(rawConfig, cloneOverridableArguments))
	require.Equal(t, []string{"boot_config"}, ignoredArguments(rawConfig, templateOverridableArguments))
}

func TestUnitCheckCreateFromArguments(t *testing.T) {
	block := cty.ListVal([]cty.Value{cty.EmptyObjectVal})
	require.NoError(t, checkCreateFromArguments(cty.ObjectVal(map[string]cty.Value{"name": cty.StringVal("vm")})))
	require.Error(t, checkCreateFromArguments(cty.ObjectVal(map[string]cty.Value{"project": block})))
	require.Error(t, checkCreateFromArguments(cty.ObjectVal(map[string]cty.Value{"availability_zone": block})))
}

func TestUnitIsArgumentConfigured(t *testing.T) {
	rawConfig := cty.ObjectVal(map[string]cty.Value{
		"disks":   cty.ListVal([]cty.Value{cty.EmptyObjectVal}),
		"cd_roms": cty.ListValEmpty(cty.EmptyObject),
		"gpus":    cty.NullVal(cty.List(cty.EmptyObject)),
		"nics":    cty.UnknownVal(cty.List(cty.EmptyObject)),
	})
	require.True(t, isArgumentConfigured(rawConfig, "disks"))
	require.False(t, isArgumentConfigured(rawConfig, "cd_roms"), "an empty list is not a declaration")
	require.False(t, isArgumentConfigured(rawConfig, "gpus"))
	require.True(t, isArgumentConfigured(rawConfig, "nics"), "an unknown value is a declaration")
	require.False(t, isArgumentConfigured(rawConfig, "not_an_argument"))
	require.False(t, isArgumentConfigured(cty.NullVal(cty.EmptyObject), "disks"))
}

var inheritedArguments = []string{"disks", "cd_roms", "gpus", "nics", "guest_tools"}

// Without create_from, removing a block from the config still removes it from the VM.
func TestUnitKeepInheritedWhenUnsetNoCreateFrom(t *testing.T) {
	r := ResourceNutanixVirtualMachineV2()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{"name": "plain"})
	d.SetId("vm-1")
	for _, name := range inheritedArguments {
		require.NotNil(t, r.Schema[name].DiffSuppressFunc, name)
		require.False(t, r.Schema[name].DiffSuppressFunc(name+".#", "1", "0", d), name)
	}
}

func TestUnitKeepInheritedWhenUnsetCreateFrom(t *testing.T) {
	r := ResourceNutanixVirtualMachineV2()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"create_from": []interface{}{map[string]interface{}{
			"vm_reference": []interface{}{map[string]interface{}{"ext_id": "vm-0"}},
		}},
	})
	for _, name := range inheritedArguments {
		require.False(t, r.Schema[name].DiffSuppressFunc(name+".#", "1", "0", d), "%s on create", name)
	}
	d.SetId("vm-1")
	for _, name := range inheritedArguments {
		require.True(t, r.Schema[name].DiffSuppressFunc(name+".#", "1", "0", d), name)
	}
}

func TestUnitCloneOverrideForVM(t *testing.T) {
	override, err := cloneOverrideForVM(&config.Vm{})
	require.NoError(t, err)
	require.Nil(t, override.Name)
	require.Nil(t, override.NumSockets)
	require.Nil(t, override.BootConfig)

	bootConfig := config.NewOneOfVmBootConfig()
	require.NoError(t, bootConfig.SetValue(*config.NewUefiBoot()))
	override, err = cloneOverrideForVM(&config.Vm{
		Name:            utils.StringPtr("clone"),
		NumSockets:      utils.IntPtr(2),
		MemorySizeBytes: utils.Int64Ptr(1024),
		BootConfig:      bootConfig,
	})
	require.NoError(t, err)
	require.Equal(t, "clone", *override.Name)
	require.Equal(t, 2, *override.NumSockets)
	require.Equal(t, int64(1024), *override.MemorySizeBytes)
	_, isUefi := override.BootConfig.GetValue().(config.UefiBoot)
	require.True(t, isUefi)
}

func TestUnitClonedVMExtIDFromTask(t *testing.T) {
	vm := utils.StringPtr(utils.RelEntityTypeVM)
	task := prismConfig.Task{EntitiesAffected: []prismConfig.EntityReference{
		{ExtId: utils.StringPtr("source"), Rel: vm},
		{ExtId: utils.StringPtr("clone"), Rel: vm},
	}}
	extID, err := clonedVMExtIDFromTask(task, "source")
	require.NoError(t, err)
	require.Equal(t, "clone", *extID)

	_, err = clonedVMExtIDFromTask(prismConfig.Task{EntitiesAffected: task.EntitiesAffected[:1]}, "source")
	require.Error(t, err)
}
