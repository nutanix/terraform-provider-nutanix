package ndb

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/require"
)

// The resolved ids must only be used for the request. They must never end up in the
// state, otherwise the next plan sees a difference with the name based config.
func TestUnitNDBResolveSoftwareProfileDoesNotChangeState(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc := &fakeNameService{
		clusters:  map[string]string{"c-name": "c-id"},
		dbservers: map[string]string{"vm-name": "vm-id"},
	}

	res := ResourceNutanixNDBProfile()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"name":        "p",
		"engine_type": "sqlserver_database",
		"software_profile": []interface{}{map[string]interface{}{
			"sqlserver_database": []interface{}{map[string]interface{}{
				"source_dbserver_name": "vm-name",
			}},
			"available_cluster_names": []interface{}{"c-name"},
		}},
	})

	for _, v := range d.Get("software_profile").([]interface{}) {
		val := deepCopyValue(v).(map[string]interface{})
		require.NoError(t, resolveSoftwareProfileBlock(ctx, svc, val))

		// the copy is resolved
		engine := val["sqlserver_database"].([]interface{})[0].(map[string]interface{})
		require.Equal(t, "vm-id", engine["source_dbserver_id"])
		require.Equal(t, []interface{}{"c-id"}, val["available_cluster_ids"])
	}

	// the resource data is not
	require.Equal(t, "", d.Get("software_profile.0.sqlserver_database.0.source_dbserver_id"))
	require.Empty(t, d.Get("software_profile.0.available_cluster_ids"))
	d.SetId("id")
	state := d.State()
	require.Equal(t, "", state.Attributes["software_profile.0.sqlserver_database.0.source_dbserver_id"])
	require.Equal(t, "", state.Attributes["software_profile.0.available_cluster_ids.0"])
}
