package vmmv2

import (
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/require"
)

// ngtResourceDataWithConfig builds ResourceData whose raw config sets only the given attributes.
func ngtResourceDataWithConfig(t *testing.T, r *schema.Resource, attrs map[string]cty.Value) *schema.ResourceData {
	t.Helper()
	vals := map[string]cty.Value{}
	for name, ty := range r.CoreConfigSchema().ImpliedType().AttributeTypes() {
		vals[name] = cty.NullVal(ty)
	}
	for name, v := range attrs {
		vals[name] = v
	}
	return r.Data(&terraform.InstanceState{RawConfig: cty.ObjectVal(vals)})
}

func TestUnitNgtCapabilitiesSchemas(t *testing.T) {
	t.Parallel()

	for name, r := range map[string]*schema.Resource{
		"installation": ResourceNutanixNGTInstallationV2(),
		"insert_iso":   ResourceNutanixNGTInsertIsoV2(),
	} {
		require.NoError(t, r.InternalValidate(nil, true), name)
		require.Empty(t, r.Schema[ngtCapabilitiesKey].Deprecated, name)
		require.True(t, r.Schema[ngtCapabilitiesKey].Optional, name)
		require.NotEmpty(t, r.Schema[ngtCapabilitiesDeprecatedKey].Deprecated, name)
		require.Contains(t, r.Schema[ngtCapabilitiesKey].ConflictsWith, ngtCapabilitiesDeprecatedKey, name)
	}

	for name, r := range map[string]*schema.Resource{
		"upgrade":       ResourceNutanixNGTUpgradeV2(),
		"configuration": DatasourceNutanixNGTConfigurationV4(),
	} {
		require.True(t, r.Schema[ngtCapabilitiesKey].Computed, name)
		require.NotEmpty(t, r.Schema[ngtCapabilitiesDeprecatedKey].Deprecated, name)
	}
}

func TestUnitNgtCapabilitiesConfigKey(t *testing.T) {
	t.Parallel()

	r := ResourceNutanixNGTInstallationV2()
	caps := cty.ListVal([]cty.Value{cty.StringVal("VSS_SNAPSHOT")})

	t.Run("correct spelling", func(t *testing.T) {
		t.Parallel()
		d := ngtResourceDataWithConfig(t, r, map[string]cty.Value{ngtCapabilitiesKey: caps})
		require.Equal(t, ngtCapabilitiesKey, ngtCapabilitiesConfigKey(d))
	})

	t.Run("deprecated spelling", func(t *testing.T) {
		t.Parallel()
		d := ngtResourceDataWithConfig(t, r, map[string]cty.Value{ngtCapabilitiesDeprecatedKey: caps})
		require.Equal(t, ngtCapabilitiesDeprecatedKey, ngtCapabilitiesConfigKey(d))
	})

	t.Run("unset", func(t *testing.T) {
		t.Parallel()
		d := ngtResourceDataWithConfig(t, r, nil)
		require.Equal(t, ngtCapabilitiesKey, ngtCapabilitiesConfigKey(d))
	})
}

func TestUnitSetNgtCapabilities(t *testing.T) {
	t.Parallel()

	d := ResourceNutanixNGTInstallationV2().Data(nil)
	require.NoError(t, setNgtCapabilities(d, []string{"SELF_SERVICE_RESTORE", "VSS_SNAPSHOT"}))
	want := []interface{}{"SELF_SERVICE_RESTORE", "VSS_SNAPSHOT"}
	require.Equal(t, want, d.Get(ngtCapabilitiesKey))
	require.Equal(t, want, d.Get(ngtCapabilitiesDeprecatedKey))
}
