package ndb

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/require"
	"github.com/terraform-providers/terraform-provider-nutanix/utils"
)

func sqlServerPropMap(t *testing.T, db []interface{}) (map[string]string, []string) {
	t.Helper()
	got := map[string]string{}
	var names []string
	for _, v := range db {
		val := v.(map[string]interface{})
		ss, _ := val["sqlserver_database"].([]interface{})
		for _, p := range expandSQLServerDatabaseParameterProps(ss) {
			require.False(t, p.Secure)
			got[utils.StringValue(p.Name)] = utils.StringValue(p.Value)
			names = append(names, utils.StringValue(p.Name))
		}
	}
	return got, names
}

func TestUnitNDBSQLServerDatabaseParameterDefaults(t *testing.T) {
	t.Parallel()

	res := ResourceNutanixNDBProfile()
	require.NoError(t, res.InternalValidate(nil, true))

	// empty instance {} and database {} blocks send the full default set
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"name":        "p",
		"engine_type": "sqlserver_database",
		"database_parameter_profile": []interface{}{map[string]interface{}{
			"sqlserver_database": []interface{}{map[string]interface{}{
				"instance": []interface{}{map[string]interface{}{}},
			}},
		}},
	})
	db := d.Get("database_parameter_profile").([]interface{})
	require.Equal(t, "instance", sqlServerDatabaseParameterTopology(db))

	got, names := sqlServerPropMap(t, db)
	require.Equal(t, []string{
		"min_server_memory_in_mb",
		"enable_contained_databases",
		"max_degree_of_parallelism",
		"optimize_for_ad_hoc_workloads",
		"audit_login",
		"max_server_memory_in_mb",
	}, names)
	require.Equal(t, map[string]string{
		"min_server_memory_in_mb":       "0",
		"enable_contained_databases":    "False",
		"max_degree_of_parallelism":     "0",
		"optimize_for_ad_hoc_workloads": "False",
		"audit_login":                   "Failed Logins only",
		"max_server_memory_in_mb":       "2147483647",
	}, got)

	d = schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"name":        "p",
		"engine_type": "sqlserver_database",
		"database_parameter_profile": []interface{}{map[string]interface{}{
			"sqlserver_database": []interface{}{map[string]interface{}{
				"database": []interface{}{map[string]interface{}{
					"restrict_access": "SINGLE_USER",
				}},
			}},
		}},
	})
	db = d.Get("database_parameter_profile").([]interface{})
	require.Equal(t, "database", sqlServerDatabaseParameterTopology(db))

	got, names = sqlServerPropMap(t, db)
	require.Equal(t, []string{"database_readonly", "restrict_access"}, names)
	require.Equal(t, map[string]string{
		"database_readonly": "False",
		"restrict_access":   "SINGLE_USER",
	}, got)
}

func TestUnitNDBSQLServerDatabaseParameterTopology(t *testing.T) {
	t.Parallel()

	// postgres and empty profiles have no sqlserver topology
	require.Equal(t, "", sqlServerDatabaseParameterTopology(nil))
	require.Equal(t, "", sqlServerDatabaseParameterTopology([]interface{}{
		map[string]interface{}{
			"postgres_database":  []interface{}{map[string]interface{}{"max_connections": "100"}},
			"sqlserver_database": []interface{}{},
		},
	}))
}

func TestUnitNDBBuildDatabaseProfilePropertiesNoPanic(t *testing.T) {
	t.Parallel()

	// sqlserver only: the empty postgres_database list must not panic
	props := buildDatabaseProfileProperties([]interface{}{
		map[string]interface{}{
			"postgres_database": []interface{}{},
			"sqlserver_database": []interface{}{map[string]interface{}{
				"database": []interface{}{map[string]interface{}{"restrict_access": "MULTI_USER"}},
			}},
		},
	})
	require.Len(t, props, 2)

	// postgres only keeps working
	props = buildDatabaseProfileProperties([]interface{}{
		map[string]interface{}{
			"postgres_database":  []interface{}{map[string]interface{}{"max_connections": "100"}},
			"sqlserver_database": []interface{}{},
		},
	})
	require.Len(t, props, 1)
	require.Equal(t, "max_connections", utils.StringValue(props[0].Name))
}

func TestUnitNDBSQLServerDatabaseParameterSchemaValidation(t *testing.T) {
	t.Parallel()

	res := ResourceNutanixNDBProfile()
	valid := func(dbp map[string]interface{}) bool {
		cfg := map[string]interface{}{
			"name":                       "p",
			"engine_type":                "sqlserver_database",
			"database_parameter_profile": []interface{}{dbp},
		}
		return !res.Validate(terraform.NewResourceConfigRaw(cfg)).HasError()
	}
	block := func(k string, v map[string]interface{}) map[string]interface{} {
		return map[string]interface{}{k: []interface{}{v}}
	}

	require.True(t, valid(map[string]interface{}{
		"sqlserver_database": []interface{}{block("instance", map[string]interface{}{"audit_login": "None"})},
	}))
	require.True(t, valid(map[string]interface{}{
		"sqlserver_database": []interface{}{block("database", map[string]interface{}{"restrict_access": "RESTRICTED_USER"})},
	}))

	// invalid enum values
	require.False(t, valid(map[string]interface{}{
		"sqlserver_database": []interface{}{block("instance", map[string]interface{}{"audit_login": "Always"})},
	}))
	require.False(t, valid(map[string]interface{}{
		"sqlserver_database": []interface{}{block("instance", map[string]interface{}{"enable_contained_databases": "yes"})},
	}))
	require.False(t, valid(map[string]interface{}{
		"sqlserver_database": []interface{}{block("database", map[string]interface{}{"restrict_access": "ONE_USER"})},
	}))

	// instance and database together, or neither
	require.False(t, valid(map[string]interface{}{
		"sqlserver_database": []interface{}{map[string]interface{}{
			"instance": []interface{}{map[string]interface{}{}},
			"database": []interface{}{map[string]interface{}{}},
		}},
	}))
	require.False(t, valid(map[string]interface{}{
		"sqlserver_database": []interface{}{map[string]interface{}{}},
	}))

	// postgres and sqlserver together
	require.False(t, valid(map[string]interface{}{
		"postgres_database":  []interface{}{map[string]interface{}{}},
		"sqlserver_database": []interface{}{block("instance", map[string]interface{}{})},
	}))
}
