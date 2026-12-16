package ndb

import (
	"context"
	"errors"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/require"
	era "github.com/terraform-providers/terraform-provider-nutanix/nutanix/sdks/v3/era"
	"github.com/terraform-providers/terraform-provider-nutanix/utils"
)

// fakeClusterService answers cluster lookups by id or by name.
type fakeClusterService struct {
	era.Service
	byID   map[string]string // id -> name
	byName map[string]string // name -> id
	err    error
}

func (f *fakeClusterService) GetCluster(_ context.Context, id, name string) (*era.ListClusterResponse, error) {
	if f.err != nil {
		return nil, f.err
	}
	if id != "" {
		if n, ok := f.byID[id]; ok {
			return &era.ListClusterResponse{ID: utils.StringPtr(id), Uniquename: utils.StringPtr(n)}, nil
		}
	}
	if name != "" {
		if i, ok := f.byName[name]; ok {
			return &era.ListClusterResponse{ID: utils.StringPtr(i), Uniquename: utils.StringPtr(name)}, nil
		}
	}
	return &era.ListClusterResponse{}, nil
}

func networkPropMap(props []*era.ProfileProperties) (map[string]string, []string) {
	got := map[string]string{}
	var names []string
	for _, p := range props {
		got[utils.StringValue(p.Name)] = utils.StringValue(p.Value)
		names = append(names, utils.StringValue(p.Name))
	}
	return got, names
}

func TestUnitNDBExpandNetworkSingleInstanceOptionalIPSelection(t *testing.T) {
	t.Parallel()

	got, names := networkPropMap(expandNetworkSingleInstance([]interface{}{map[string]interface{}{
		"vlan_name":                   "vlan-1",
		"enable_ip_address_selection": "",
	}}))
	require.Equal(t, []string{"VLAN_NAME"}, names)
	require.Equal(t, "vlan-1", got["VLAN_NAME"])

	got, names = networkPropMap(expandNetworkSingleInstance([]interface{}{map[string]interface{}{
		"vlan_name":                   "vlan-1",
		"enable_ip_address_selection": "true",
	}}))
	require.Equal(t, []string{"VLAN_NAME", "ENABLE_IP_ADDRESS_SELECTION"}, names)
	require.Equal(t, "true", got["ENABLE_IP_ADDRESS_SELECTION"])
}

func TestUnitNDBExpandNetworkHAInstance(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc := &fakeClusterService{
		byID:   map[string]string{"id-1": "c1", "id-2": "c2"},
		byName: map[string]string{"c1": "id-1", "c2": "id-2"},
	}

	t.Run("names and ids are resolved both ways", func(t *testing.T) {
		t.Parallel()
		props, err := expandNetworkHAInstance(ctx, svc, []interface{}{map[string]interface{}{
			"vlan_name":    []interface{}{"vlan-a", "vlan-b"},
			"cluster_name": []interface{}{"c1", "c2"},
		}})
		require.NoError(t, err)
		got, names := networkPropMap(props)
		// num_of_clusters defaults to the number of vlans, ip selection is not sent
		require.Equal(t, "2", got["NUM_CLUSTERS"])
		require.NotContains(t, names, "ENABLE_IP_ADDRESS_SELECTION")
		require.Equal(t, "vlan-a", got["VLAN_NAME_0"])
		require.Equal(t, "vlan-b", got["VLAN_NAME_1"])
		require.Equal(t, "c1", got["CLUSTER_NAME_0"])
		require.Equal(t, "id-1", got["CLUSTER_ID_0"])
		require.Equal(t, "c2", got["CLUSTER_NAME_1"])
		require.Equal(t, "id-2", got["CLUSTER_ID_1"])
	})

	t.Run("explicit values", func(t *testing.T) {
		t.Parallel()
		props, err := expandNetworkHAInstance(ctx, svc, []interface{}{map[string]interface{}{
			"num_of_clusters":             "2",
			"enable_ip_address_selection": "true",
			"vlan_name":                   []interface{}{"vlan-a", "vlan-b"},
			"cluster_id":                  []interface{}{"id-1", "id-2"},
		}})
		require.NoError(t, err)
		got, _ := networkPropMap(props)
		require.Equal(t, "2", got["NUM_CLUSTERS"])
		require.Equal(t, "true", got["ENABLE_IP_ADDRESS_SELECTION"])
		require.Equal(t, "c1", got["CLUSTER_NAME_0"])
		require.Equal(t, "c2", got["CLUSTER_NAME_1"])
	})

	t.Run("unknown cluster returns an error", func(t *testing.T) {
		t.Parallel()
		_, err := expandNetworkHAInstance(ctx, svc, []interface{}{map[string]interface{}{
			"cluster_name": []interface{}{"missing"},
		}})
		require.ErrorContains(t, err, `"missing" not found`)

		_, err = expandNetworkHAInstance(ctx, svc, []interface{}{map[string]interface{}{
			"cluster_id": []interface{}{"missing"},
		}})
		require.ErrorContains(t, err, `"missing" not found`)
	})

	t.Run("api error returns an error", func(t *testing.T) {
		t.Parallel()
		_, err := expandNetworkHAInstance(ctx, &fakeClusterService{err: errors.New("boom")}, []interface{}{map[string]interface{}{
			"cluster_name": []interface{}{"c1"},
		}})
		require.ErrorContains(t, err, "boom")
	})
}

func TestUnitNDBExpandVersionClusterAssociation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc := &fakeClusterService{byName: map[string]string{"c1": "id-1"}}

	// no nil entries, ids and names are both supported
	out, err := expandVersionClusterAssociation(ctx, svc, []interface{}{
		map[string]interface{}{"nx_cluster_id": "id-0", "nx_cluster_name": ""},
		map[string]interface{}{"nx_cluster_id": "", "nx_cluster_name": "c1"},
	})
	require.NoError(t, err)
	require.Len(t, out, 2)
	require.Equal(t, "id-0", utils.StringValue(out[0].NxClusterID))
	require.Equal(t, "id-1", utils.StringValue(out[1].NxClusterID))

	// neither or both set
	_, err = expandVersionClusterAssociation(ctx, svc, []interface{}{map[string]interface{}{}})
	require.ErrorContains(t, err, "exactly one of nx_cluster_id or nx_cluster_name")
	_, err = expandVersionClusterAssociation(ctx, svc, []interface{}{
		map[string]interface{}{"nx_cluster_id": "id-0", "nx_cluster_name": "c1"},
	})
	require.ErrorContains(t, err, "exactly one of nx_cluster_id or nx_cluster_name")

	// unknown name
	_, err = expandVersionClusterAssociation(ctx, svc, []interface{}{map[string]interface{}{"nx_cluster_name": "x"}})
	require.ErrorContains(t, err, `"x" not found`)

	// empty list gives an empty, non-nil result
	out, err = expandVersionClusterAssociation(ctx, svc, nil)
	require.NoError(t, err)
	require.NotNil(t, out)
	require.Empty(t, out)
}

func TestUnitNDBNetworkProfileTopology(t *testing.T) {
	t.Parallel()

	single := []interface{}{map[string]interface{}{"single_instance": []interface{}{map[string]interface{}{}}}}
	ha := []interface{}{map[string]interface{}{"ha_instance": []interface{}{map[string]interface{}{}}}}

	// postgres is sent as given
	got, err := networkProfileTopology(map[string]interface{}{"topology": "single"})
	require.NoError(t, err)
	require.Equal(t, "single", got)

	// sqlserver single instance is sent as ALL
	got, err = networkProfileTopology(map[string]interface{}{"topology": "single", "sqlserver_database": single})
	require.NoError(t, err)
	require.Equal(t, "ALL", got)

	got, err = networkProfileTopology(map[string]interface{}{"topology": "cluster", "sqlserver_database": ha})
	require.NoError(t, err)
	require.Equal(t, "cluster", got)

	// topology must match the instance block
	_, err = networkProfileTopology(map[string]interface{}{"topology": "cluster", "sqlserver_database": single})
	require.ErrorContains(t, err, "ha_instance")
	_, err = networkProfileTopology(map[string]interface{}{"topology": "single", "sqlserver_database": ha})
	require.ErrorContains(t, err, "single_instance")
}

func TestUnitNDBExpandNetworkProfileBlock(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc := &fakeClusterService{byName: map[string]string{"c1": "id-1"}}

	req := &era.ProfileRequest{}
	err := expandNetworkProfileBlock(ctx, svc, map[string]interface{}{
		"topology":           "single",
		"postgres_database":  []interface{}{},
		"sqlserver_database": []interface{}{map[string]interface{}{"single_instance": []interface{}{map[string]interface{}{"vlan_name": "vlan-1"}}}},
		"version_cluster_association": []interface{}{
			map[string]interface{}{"nx_cluster_name": "c1"},
		},
	}, req)
	require.NoError(t, err)
	require.Len(t, req.Properties, 1)
	require.Equal(t, "VLAN_NAME", utils.StringValue(req.Properties[0].Name))
	require.Len(t, req.VersionClusterAssociation, 1)
	require.Equal(t, "id-1", utils.StringValue(req.VersionClusterAssociation[0].NxClusterID))
}

func TestUnitNDBNetworkProfileSchemaValidation(t *testing.T) {
	t.Parallel()

	res := ResourceNutanixNDBProfile()
	require.NoError(t, res.InternalValidate(nil, true))

	valid := func(np map[string]interface{}) bool {
		cfg := map[string]interface{}{
			"name":            "p",
			"engine_type":     "sqlserver_database",
			"network_profile": []interface{}{np},
		}
		return !res.Validate(terraform.NewResourceConfigRaw(cfg)).HasError()
	}
	single := []interface{}{map[string]interface{}{"vlan_name": "v"}}

	require.True(t, valid(map[string]interface{}{
		"topology": "single",
		"sqlserver_database": []interface{}{map[string]interface{}{
			"single_instance": single,
		}},
		"version_cluster_association": []interface{}{map[string]interface{}{"nx_cluster_name": "c"}},
	}))
	require.True(t, valid(map[string]interface{}{
		"topology": "cluster",
		"sqlserver_database": []interface{}{map[string]interface{}{
			"ha_instance": []interface{}{map[string]interface{}{
				"vlan_name":                   []interface{}{"a"},
				"cluster_name":                []interface{}{"c"},
				"enable_ip_address_selection": "true",
			}},
		}},
	}))
	require.True(t, valid(map[string]interface{}{
		"topology":          "single",
		"postgres_database": []interface{}{map[string]interface{}{"single_instance": single}},
	}))

	// topology is still required
	require.False(t, valid(map[string]interface{}{
		"sqlserver_database": []interface{}{map[string]interface{}{"single_instance": single}},
	}))
	// an engine block is required, and only one
	require.False(t, valid(map[string]interface{}{"topology": "single"}))
	require.False(t, valid(map[string]interface{}{
		"topology":           "single",
		"postgres_database":  []interface{}{map[string]interface{}{"single_instance": single}},
		"sqlserver_database": []interface{}{map[string]interface{}{"single_instance": single}},
	}))
}
