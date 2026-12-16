package ndb

import (
	"context"
	"errors"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/require"
	era "github.com/terraform-providers/terraform-provider-nutanix/nutanix/sdks/v3/era"
	"github.com/terraform-providers/terraform-provider-nutanix/utils"
)

// fakeNameService only implements the lookups used by the name resolution helpers.
// Calling any other method panics because the embedded interface is nil.
type fakeNameService struct {
	era.Service
	clusters  map[string]string // name -> id
	dbservers map[string]string // name -> id
	err       error
	calls     int
}

func (f *fakeNameService) GetCluster(_ context.Context, _ string, name string) (*era.ListClusterResponse, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	if id, ok := f.clusters[name]; ok {
		return &era.ListClusterResponse{ID: utils.StringPtr(id)}, nil
	}
	// NDB can answer with an empty object when nothing matches
	return &era.ListClusterResponse{}, nil
}

func (f *fakeNameService) GetDBServerVM(_ context.Context, filter *era.DBServerFilterRequest) (*era.DBServerVMResponse, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	if id, ok := f.dbservers[utils.StringValue(filter.Name)]; ok {
		return &era.DBServerVMResponse{ID: utils.StringPtr(id)}, nil
	}
	return &era.DBServerVMResponse{}, nil
}

func TestUnitNDBResolveDBServerID(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("no name returns the id without any call", func(t *testing.T) {
		t.Parallel()
		svc := &fakeNameService{}
		got, err := resolveDBServerID(ctx, svc, "id-1", "")
		require.NoError(t, err)
		require.Equal(t, "id-1", got)
		require.Equal(t, 0, svc.calls)
	})
	t.Run("empty id and name", func(t *testing.T) {
		t.Parallel()
		got, err := resolveDBServerID(ctx, &fakeNameService{}, "", "")
		require.NoError(t, err)
		require.Equal(t, "", got)
	})
	t.Run("name found", func(t *testing.T) {
		t.Parallel()
		svc := &fakeNameService{dbservers: map[string]string{"vm-1": "id-1"}}
		got, err := resolveDBServerID(ctx, svc, "", "vm-1")
		require.NoError(t, err)
		require.Equal(t, "id-1", got)
		require.Equal(t, 1, svc.calls)
	})
	t.Run("name not found", func(t *testing.T) {
		t.Parallel()
		_, err := resolveDBServerID(ctx, &fakeNameService{}, "", "missing")
		require.ErrorContains(t, err, `"missing" not found`)
	})
	t.Run("api error", func(t *testing.T) {
		t.Parallel()
		_, err := resolveDBServerID(ctx, &fakeNameService{err: errors.New("boom")}, "", "vm-1")
		require.ErrorContains(t, err, "boom")
		require.ErrorContains(t, err, `"vm-1"`)
	})
}

func TestUnitNDBResolveClusterIDs(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("no names returns the ids without any call", func(t *testing.T) {
		t.Parallel()
		svc := &fakeNameService{}
		got, err := resolveClusterIDs(ctx, svc, []string{"c1", "c2"}, nil)
		require.NoError(t, err)
		require.Equal(t, []string{"c1", "c2"}, got)
		require.Equal(t, 0, svc.calls)
	})
	t.Run("names found", func(t *testing.T) {
		t.Parallel()
		svc := &fakeNameService{clusters: map[string]string{"a": "id-a", "b": "id-b"}}
		got, err := resolveClusterIDs(ctx, svc, nil, []string{"a", "b"})
		require.NoError(t, err)
		require.Equal(t, []string{"id-a", "id-b"}, got)
		require.Equal(t, 2, svc.calls)
	})
	t.Run("one name not found", func(t *testing.T) {
		t.Parallel()
		svc := &fakeNameService{clusters: map[string]string{"a": "id-a"}}
		_, err := resolveClusterIDs(ctx, svc, nil, []string{"a", "missing"})
		require.ErrorContains(t, err, `"missing" not found`)
	})
	t.Run("api error", func(t *testing.T) {
		t.Parallel()
		_, err := resolveClusterIDs(ctx, &fakeNameService{err: errors.New("boom")}, nil, []string{"a"})
		require.ErrorContains(t, err, "boom")
	})
}

func TestUnitNDBResolveSoftwareProfileBlock(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc := &fakeNameService{
		clusters:  map[string]string{"c-name": "c-id"},
		dbservers: map[string]string{"vm-name": "vm-id"},
	}

	t.Run("names are resolved to ids", func(t *testing.T) {
		t.Parallel()
		val := map[string]interface{}{
			"sqlserver_database": []interface{}{map[string]interface{}{
				"source_dbserver_id":   "",
				"source_dbserver_name": "vm-name",
			}},
			"postgres_database":       []interface{}{},
			"available_cluster_ids":   []interface{}{},
			"available_cluster_names": []interface{}{"c-name"},
		}
		require.NoError(t, resolveSoftwareProfileBlock(ctx, svc, val))

		req := &era.ProfileRequest{}
		expandSoftwareProfileBlock(val, req)
		require.Len(t, req.Properties, 1)
		require.Equal(t, "SOURCE_DBSERVER_ID", utils.StringValue(req.Properties[0].Name))
		require.Equal(t, "vm-id", utils.StringValue(req.Properties[0].Value))
		require.Len(t, req.AvailableClusterIds, 1)
		require.Equal(t, "c-id", utils.StringValue(req.AvailableClusterIds[0]))
	})
	t.Run("ids are left alone and no lookup is made", func(t *testing.T) {
		t.Parallel()
		noCalls := &fakeNameService{}
		val := map[string]interface{}{
			"postgres_database": []interface{}{map[string]interface{}{
				"source_dbserver_id": "vm-id",
			}},
			"sqlserver_database":    []interface{}{},
			"available_cluster_ids": []interface{}{"c-id"},
		}
		require.NoError(t, resolveSoftwareProfileBlock(ctx, noCalls, val))
		require.Equal(t, 0, noCalls.calls)
		require.Equal(t, []interface{}{"c-id"}, val["available_cluster_ids"])
	})
	t.Run("unknown name fails", func(t *testing.T) {
		t.Parallel()
		val := map[string]interface{}{
			"sqlserver_database": []interface{}{map[string]interface{}{
				"source_dbserver_name": "missing",
			}},
		}
		require.Error(t, resolveSoftwareProfileBlock(ctx, svc, val))
	})
	t.Run("empty block from an empty config", func(t *testing.T) {
		t.Parallel()
		val := map[string]interface{}{"sqlserver_database": []interface{}{nil}}
		require.NoError(t, resolveSoftwareProfileBlock(ctx, svc, val))
	})
}

func TestUnitNDBSoftwareProfileNameSchemaValidation(t *testing.T) {
	t.Parallel()
	validate := func(res *schema.Resource, cfg map[string]interface{}) bool {
		return !res.Validate(terraform.NewResourceConfigRaw(cfg)).HasError()
	}

	profile := ResourceNutanixNDBProfile()
	sw := func(block map[string]interface{}) map[string]interface{} {
		return map[string]interface{}{
			"name":             "p",
			"engine_type":      "sqlserver_database",
			"software_profile": []interface{}{block},
		}
	}

	t.Run("profile: names only", func(t *testing.T) {
		t.Parallel()
		require.True(t, validate(profile, sw(map[string]interface{}{
			"sqlserver_database":      []interface{}{map[string]interface{}{"source_dbserver_name": "vm"}},
			"available_cluster_names": []interface{}{"c"},
		})))
	})
	t.Run("profile: ids only", func(t *testing.T) {
		t.Parallel()
		require.True(t, validate(profile, sw(map[string]interface{}{
			"sqlserver_database":    []interface{}{map[string]interface{}{"source_dbserver_id": "vm"}},
			"available_cluster_ids": []interface{}{"c"},
		})))
	})
	t.Run("profile: dbserver id and name together", func(t *testing.T) {
		t.Parallel()
		require.False(t, validate(profile, sw(map[string]interface{}{
			"sqlserver_database": []interface{}{map[string]interface{}{
				"source_dbserver_id":   "vm",
				"source_dbserver_name": "vm",
			}},
		})))
	})
	t.Run("profile: postgres dbserver id and name together", func(t *testing.T) {
		t.Parallel()
		require.False(t, validate(profile, sw(map[string]interface{}{
			"topology": "single",
			"postgres_database": []interface{}{map[string]interface{}{
				"source_dbserver_id":   "vm",
				"source_dbserver_name": "vm",
			}},
		})))
	})
	t.Run("profile: cluster ids and names together", func(t *testing.T) {
		t.Parallel()
		require.False(t, validate(profile, sw(map[string]interface{}{
			"sqlserver_database":      []interface{}{map[string]interface{}{"source_dbserver_id": "vm"}},
			"available_cluster_ids":   []interface{}{"c"},
			"available_cluster_names": []interface{}{"c"},
		})))
	})

	version := ResourceNutanixNDBSoftwareVersionProfile()
	base := func(extra map[string]interface{}) map[string]interface{} {
		cfg := map[string]interface{}{"profile_id": "p", "name": "v", "engine_type": "sqlserver_database"}
		for k, v := range extra {
			cfg[k] = v
		}
		return cfg
	}

	t.Run("version: names only", func(t *testing.T) {
		t.Parallel()
		require.True(t, validate(version, base(map[string]interface{}{
			"sqlserver_database":      []interface{}{map[string]interface{}{"source_dbserver_name": "vm"}},
			"available_cluster_names": []interface{}{"c"},
		})))
	})
	t.Run("version: dbserver id and name together", func(t *testing.T) {
		t.Parallel()
		require.False(t, validate(version, base(map[string]interface{}{
			"sqlserver_database": []interface{}{map[string]interface{}{
				"source_dbserver_id":   "vm",
				"source_dbserver_name": "vm",
			}},
		})))
	})
	t.Run("version: cluster ids and names together", func(t *testing.T) {
		t.Parallel()
		require.False(t, validate(version, base(map[string]interface{}{
			"sqlserver_database":      []interface{}{map[string]interface{}{"source_dbserver_id": "vm"}},
			"available_cluster_ids":   []interface{}{"c"},
			"available_cluster_names": []interface{}{"c"},
		})))
	})
}
