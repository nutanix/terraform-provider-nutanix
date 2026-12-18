package ndb

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func oracleSIDBResourceData(t *testing.T, extra map[string]interface{}) *schema.ResourceData {
	t.Helper()
	raw := map[string]interface{}{
		"name":                     "ORACLE_SIDB_DB",
		"databasetype":             "oracle_database",
		"softwareprofileid":        "5a4f76ea-4ecf-4716-8b23-c1e7088da203",
		"softwareprofileversionid": "2fa1baf3-be82-4b1e-bef1-f4d7d1ae9dfe",
		"computeprofileid":         "1ab5bdff-557c-49c0-af7a-e857e293e0eb",
		"networkprofileid":         "c36a9c09-67d1-4d40-861c-e215ebc87d25",
		"dbparameterprofileid":     "b26b27dc-3484-4fbf-bbdc-300c0ab9d484",
		"nxclusterid":              "c9a65a8c-720d-42c9-a5ed-12f647df50ec",
		"createdbserver":           true,
		"clustered":                false,
		"nodecount":                1,
		"autotunestagingdrive":     true,
		"oracle_info": []interface{}{
			map[string]interface{}{
				"listener_port":        "1521",
				"database_size":        "200",
				"database_fra_size":    "200",
				"dbserver_name":        "ORACLE_SIDB_DBSVM",
				"global_database_name": "SIDB01",
				"db_unique_name":       "SIDB01",
				"oracle_sid":           "SIDB01",
				"sys_password":         "secret-sys",
				"system_password":      "secret-system",
			},
		},
		"timemachineinfo": []interface{}{
			map[string]interface{}{
				"name":             "ORACLE_SIDB_DB_TM",
				"slaid":            "501361d9-db5e-47af-8102-ff9354b9bd81",
				"autotunelogdrive": true,
				"schedule": []interface{}{
					map[string]interface{}{
						"snapshottimeofday": []interface{}{
							map[string]interface{}{"hours": 1, "minutes": 0, "seconds": 0},
						},
						"continuousschedule": []interface{}{
							map[string]interface{}{"enabled": true, "logbackupinterval": 120, "snapshotsperday": 1},
						},
						"weeklyschedule": []interface{}{
							map[string]interface{}{"enabled": true, "dayofweek": "THURSDAY"},
						},
						"monthlyschedule": []interface{}{
							map[string]interface{}{"enabled": true, "dayofmonth": 17},
						},
						"quartelyschedule": []interface{}{
							map[string]interface{}{"enabled": true, "startmonth": "JANUARY", "dayofmonth": 17},
						},
						"yearlyschedule": []interface{}{
							map[string]interface{}{"enabled": false, "dayofmonth": 31, "month": "DECEMBER"},
						},
					},
				},
			},
		},
	}
	for k, v := range extra {
		raw[k] = v
	}
	return schema.TestResourceDataRaw(t, ResourceDatabaseInstance().Schema, raw)
}

func TestBuildEraRequestOracleSIDB(t *testing.T) {
	d := oracleSIDBResourceData(t, nil)
	require.NoError(t, schemaValidation("ndb_provision_database", d))

	req, err := buildEraRequest(d)
	require.NoError(t, err)

	assert.Equal(t, "oracle_database", *req.Databasetype)
	assert.Equal(t, "ORACLE_SIDB_DB", *req.Name)
	assert.Nil(t, req.Databasedescription)
	assert.Nil(t, req.Sshpublickey)
	assert.Nil(t, req.VMPassword)
	assert.Nil(t, req.DatabaseServerID)
	assert.Empty(t, req.Nodes)
	assert.True(t, req.Createdbserver)
	assert.False(t, req.Clustered)
	assert.Equal(t, 1, *req.Nodecount)
	assert.True(t, req.Autotunestagingdrive)
	assert.Equal(t, "c9a65a8c-720d-42c9-a5ed-12f647df50ec", *req.Nxclusterid)
	assert.True(t, req.Timemachineinfo.Autotunelogdrive)
	assert.Equal(t, "ORACLE_SIDB_DB_TM", req.Timemachineinfo.Name)

	want := []struct {
		name  string
		value interface{}
	}{
		{"listener_port", "1521"},
		{"database_size", "200"},
		{"enable_tde", false},
		{"db_character_set", "AL32UTF8"},
		{"national_character_set", "AL16UTF16"},
		{"working_dir", "/tmp"},
		{"enable_ha", false},
		{"auto_tune_staging_drive", true},
		{"enable_cdb", false},
		{"database_fra_size", "200"},
		{"delete_logs_older_than", "0"},
		{"ensure_vm_host_distribution", false},
		{"dbserver_name", "ORACLE_SIDB_DBSVM"},
		{"global_database_name", "SIDB01"},
		{"db_unique_name", "SIDB01"},
		{"oracle_sid", "SIDB01"},
		{"sys_password", "secret-sys"},
		{"system_password", "secret-system"},
	}
	require.Len(t, req.Actionarguments, len(want))
	for i, arg := range want {
		assert.Equal(t, arg.name, req.Actionarguments[i].Name)
		assert.Equal(t, arg.value, req.Actionarguments[i].Value)
	}
}

func TestBuildEraRequestOracleSIHA(t *testing.T) {
	d := oracleSIDBResourceData(t, map[string]interface{}{
		"oracle_info": []interface{}{
			map[string]interface{}{
				"topology":             "siha",
				"enable_ha":            true,
				"listener_port":        "1521",
				"database_size":        "200",
				"database_fra_size":    "200",
				"dbserver_name":        "TF_SIHA_VM",
				"cluster_name":         "SIHACL01",
				"global_database_name": "TFSIHA1",
				"db_unique_name":       "TFSIHA1",
				"oracle_sid":           "TFSIHA1",
				"sys_password":         "secret-sys",
				"system_password":      "secret-system",
				"sys_asm_password":     "secret-asm",
			},
		},
	})
	require.NoError(t, schemaValidation("ndb_provision_database", d))

	req, err := buildEraRequest(d)
	require.NoError(t, err)
	assert.False(t, req.Clustered)
	assert.Equal(t, 1, *req.Nodecount)
	assert.Empty(t, req.Nodes)

	got := map[string]interface{}{}
	for _, arg := range req.Actionarguments {
		got[arg.Name] = arg.Value
	}
	assert.Equal(t, true, got["enable_ha"])
	assert.Equal(t, "SIHACL01", got["cluster_name"])
	assert.Equal(t, "secret-asm", got["sys_asm_password"])
	assert.Equal(t, "TF_SIHA_VM", got["dbserver_name"])
}

func TestBuildEraRequestOracleRAC(t *testing.T) {
	d := oracleSIDBResourceData(t, map[string]interface{}{
		"clustered": true,
		"nodecount": 3,
		"oracle_info": []interface{}{
			map[string]interface{}{
				"topology":             "rac",
				"listener_port":        "1521",
				"database_size":        "200",
				"database_fra_size":    "200",
				"dbserver_name":        "ORACLE_RAC_DBSVM1",
				"cluster_name":         "oracleracserv1",
				"scan_name":            "oracleracscan111",
				"global_database_name": "RAC01",
				"db_unique_name":       "RAC01",
				"oracle_sid":           "RAC01",
				"sys_password":         "secret-sys",
				"system_password":      "secret-system",
				"sys_asm_password":     "secret-asm",
			},
		},
	})
	require.NoError(t, d.Set("nodes", oracleRACNodes(t, "ORACLE_RAC_DBSVM11", "ORACLE_RAC_DBSVM12", "ORACLE_RAC_DBSVM13")))
	require.NoError(t, schemaValidation("ndb_provision_database", d))

	req, err := buildEraRequest(d)
	require.NoError(t, err)
	assert.True(t, req.Clustered)
	assert.Equal(t, 3, *req.Nodecount)
	require.Len(t, req.Nodes, 3)

	gotNodes := map[string]bool{}
	for _, node := range req.Nodes {
		gotNodes[*node.Vmname] = true
		require.Len(t, node.Properties, 1)
		assert.Equal(t, "node_type", node.Properties[0].Name)
		assert.Equal(t, "database", node.Properties[0].Value)
	}
	assert.Equal(t, map[string]bool{
		"ORACLE_RAC_DBSVM11": true,
		"ORACLE_RAC_DBSVM12": true,
		"ORACLE_RAC_DBSVM13": true,
	}, gotNodes)

	want := []struct {
		name  string
		value interface{}
	}{
		{"listener_port", "1521"},
		{"database_size", "200"},
		{"enable_tde", false},
		{"db_character_set", "AL32UTF8"},
		{"national_character_set", "AL16UTF16"},
		{"working_dir", "/tmp"},
		{"enable_ha", false},
		{"auto_tune_staging_drive", true},
		{"enable_cdb", false},
		{"database_fra_size", "200"},
		{"asm_driver", "None"},
		{"delete_logs_older_than", "0"},
		{"ensure_vm_host_distribution", false},
		{"cluster_name", "oracleracserv1"},
		{"dbserver_name", "ORACLE_RAC_DBSVM1"},
		{"sys_asm_password", "secret-asm"},
		{"scan_name", "oracleracscan111"},
		{"global_database_name", "RAC01"},
		{"db_unique_name", "RAC01"},
		{"oracle_sid", "RAC01"},
		{"sys_password", "secret-sys"},
		{"system_password", "secret-system"},
	}
	require.Len(t, req.Actionarguments, len(want))
	for i, arg := range want {
		assert.Equal(t, arg.name, req.Actionarguments[i].Name, arg.name)
		assert.Equal(t, arg.value, req.Actionarguments[i].Value, arg.name)
	}
}

func oracleRACNodes(t *testing.T, names ...string) *schema.Set {
	t.Helper()
	nodeRes := ResourceDatabaseInstance().Schema["nodes"].Elem.(*schema.Resource)
	propRes := nodeRes.Schema["properties"].Elem.(*schema.Resource)
	items := make([]interface{}, 0, len(names))
	for _, name := range names {
		items = append(items, map[string]interface{}{
			"vmname": name,
			"properties": schema.NewSet(schema.HashResource(propRes), []interface{}{
				map[string]interface{}{"name": "node_type", "value": "database"},
			}),
		})
	}
	return schema.NewSet(schema.HashResource(nodeRes), items)
}

func TestBuildEraRequestOracleConditionalArgs(t *testing.T) {
	d := oracleSIDBResourceData(t, map[string]interface{}{
		"oracle_info": []interface{}{
			map[string]interface{}{
				"listener_port":             "1521",
				"database_size":             "200",
				"database_fra_size":         "200",
				"dbserver_name":             "ORACLE_SIDB_DBSVM",
				"global_database_name":      "SIDB01",
				"db_unique_name":            "SIDB01",
				"oracle_sid":                "SIDB01",
				"sys_password":              "secret-sys",
				"system_password":           "secret-system",
				"enable_cdb":                true,
				"pdb_name":                  "PDB01",
				"enable_tde":                true,
				"tde_encryption_passphrase": "secret-tde",
				"pre_create_script":         "/usr/bin/python /tmp/before.py",
				"post_create_script":        "/usr/bin/python /tmp/after.py",
			},
		},
	})
	require.NoError(t, schemaValidation("ndb_provision_database", d))

	req, err := buildEraRequest(d)
	require.NoError(t, err)
	got := map[string]int{}
	for i, arg := range req.Actionarguments {
		got[arg.Name] = i
	}
	assert.Equal(t, "secret-tde", req.Actionarguments[got["enable_tde"]+1].Value)
	assert.Equal(t, "tde_encryption_passphrase", req.Actionarguments[got["enable_tde"]+1].Name)
	assert.Equal(t, "PDB01", req.Actionarguments[got["enable_cdb"]+1].Value)
	assert.Equal(t, "/usr/bin/python /tmp/before.py", req.Actionarguments[got["pre_create_script"]].Value)
	assert.Less(t, got["pre_create_script"], got["working_dir"])
	assert.Less(t, got["post_create_script"], got["working_dir"])
}

func TestValidateOracleConditionalArgs(t *testing.T) {
	cdb := oracleSIDBResourceData(t, map[string]interface{}{
		"oracle_info": []interface{}{
			map[string]interface{}{
				"listener_port":        "1521",
				"database_size":        "200",
				"database_fra_size":    "200",
				"dbserver_name":        "ORACLE_SIDB_DBSVM",
				"global_database_name": "SIDB01",
				"db_unique_name":       "SIDB01",
				"oracle_sid":           "SIDB01",
				"sys_password":         "secret-sys",
				"system_password":      "secret-system",
				"enable_cdb":           true,
			},
		},
	})
	err := schemaValidation("ndb_provision_database", cdb)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "pdb_name")

	tde := oracleSIDBResourceData(t, map[string]interface{}{
		"oracle_info": []interface{}{
			map[string]interface{}{
				"listener_port":             "1521",
				"database_size":             "200",
				"database_fra_size":         "200",
				"dbserver_name":             "ORACLE_SIDB_DBSVM",
				"global_database_name":      "SIDB01",
				"db_unique_name":            "SIDB01",
				"oracle_sid":                "SIDB01",
				"sys_password":              "secret-sys",
				"system_password":           "secret-system",
				"tde_encryption_passphrase": "secret-tde",
			},
		},
	})
	err = schemaValidation("ndb_provision_database", tde)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "tde_encryption_passphrase")
}

func TestValidateOracleSIDBRejectsHAShape(t *testing.T) {
	d := oracleSIDBResourceData(t, map[string]interface{}{
		"nodecount": 2,
	})
	err := schemaValidation("ndb_provision_database", d)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "nodecount = 1")
}
