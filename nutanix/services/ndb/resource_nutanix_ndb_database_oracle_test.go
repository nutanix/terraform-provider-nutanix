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

func TestOracleSchemaRequiredAndOptional(t *testing.T) {
	info := ResourceDatabaseInstance().Schema["oracle_info"].Elem.(*schema.Resource).Schema

	required := []string{
		"listener_port", "database_size", "database_fra_size",
		"global_database_name", "db_unique_name", "oracle_sid",
		"sys_password", "system_password",
	}
	// Optional in the schema. Validation requires some of these only after a topology or checkbox is set.
	optional := []string{
		"topology", "dbserver_name", "cluster_name", "sys_asm_password", "scan_name", "asm_driver",
		"db_character_set", "national_character_set", "working_dir",
		"pre_create_script", "post_create_script", "delete_logs_older_than",
		"enable_tde", "tde_encryption_passphrase", "enable_ha", "enable_cdb", "pdb_name",
		"auto_tune_staging_drive", "ensure_vm_host_distribution",
	}
	for _, name := range required {
		assert.Truef(t, info[name].Required, "%s must be required", name)
		assert.Falsef(t, info[name].Optional, "%s must not be optional", name)
	}
	for _, name := range optional {
		assert.Truef(t, info[name].Optional, "%s must stay optional until its checkbox or topology requires it", name)
		assert.Falsef(t, info[name].Required, "%s must not be schema-required", name)
	}
	assert.True(t, info["sys_password"].Sensitive)
	assert.True(t, info["system_password"].Sensitive)
	assert.True(t, info["sys_asm_password"].Sensitive)
	assert.True(t, info["tde_encryption_passphrase"].Sensitive)
}

func TestOracleRequirementMatrix(t *testing.T) {
	sidb := func(overrides map[string]interface{}) map[string]interface{} {
		info := map[string]interface{}{
			"listener_port":        "1521",
			"database_size":        "200",
			"database_fra_size":    "200",
			"dbserver_name":        "ORACLE_SIDB_DBSVM",
			"global_database_name": "SIDB01",
			"db_unique_name":       "SIDB01",
			"oracle_sid":           "SIDB01",
			"sys_password":         "secret-sys",
			"system_password":      "secret-system",
		}
		for key, value := range overrides {
			if value == nil {
				delete(info, key)
				continue
			}
			info[key] = value
		}
		return info
	}
	siha := func(overrides map[string]interface{}) map[string]interface{} {
		info := sidb(map[string]interface{}{
			"topology":         "siha",
			"cluster_name":     "SIHACL01",
			"sys_asm_password": "secret-asm",
		})
		for key, value := range overrides {
			if value == nil {
				delete(info, key)
				continue
			}
			info[key] = value
		}
		return info
	}
	rac := func(overrides map[string]interface{}) map[string]interface{} {
		info := sidb(map[string]interface{}{
			"topology":         "rac",
			"dbserver_name":    "ORACLE_RAC_DBSVM1",
			"cluster_name":     "oracleracserv1",
			"sys_asm_password": "secret-asm",
			"scan_name":        "oracleracscan111",
		})
		for key, value := range overrides {
			if value == nil {
				delete(info, key)
				continue
			}
			info[key] = value
		}
		return info
	}

	cases := []struct {
		name    string
		extra   map[string]interface{}
		nodes   []string
		wantErr string
	}{
		{name: "single instance required fields only", extra: map[string]interface{}{"oracle_info": []interface{}{sidb(nil)}}},
		{name: "single instance missing dbserver name", extra: map[string]interface{}{"oracle_info": []interface{}{sidb(map[string]interface{}{"dbserver_name": nil})}}, wantErr: "dbserver_name"},
		{name: "single instance ha checkbox", extra: map[string]interface{}{"oracle_info": []interface{}{sidb(map[string]interface{}{"enable_ha": true})}}, wantErr: "topology = \"siha\""},
		{name: "single instance cluster name", extra: map[string]interface{}{"oracle_info": []interface{}{sidb(map[string]interface{}{"cluster_name": "SIHACL01"})}}, wantErr: "cluster_name"},
		{name: "single instance asm password", extra: map[string]interface{}{"oracle_info": []interface{}{sidb(map[string]interface{}{"sys_asm_password": "secret-asm"})}}, wantErr: "sys_asm_password"},
		{name: "single instance scan name", extra: map[string]interface{}{"oracle_info": []interface{}{sidb(map[string]interface{}{"scan_name": "scan1"})}}, wantErr: "scan_name"},
		{name: "single instance asm driver", extra: map[string]interface{}{"oracle_info": []interface{}{sidb(map[string]interface{}{"asm_driver": "None"})}}, wantErr: "asm_driver"},
		{name: "single instance clustered", extra: map[string]interface{}{"clustered": true}, wantErr: "clustered = false"},
		{name: "single instance nodes", extra: map[string]interface{}{"oracle_info": []interface{}{sidb(nil)}}, nodes: []string{"vm1"}, wantErr: "does not use nodes"},
		{name: "missing software profile", extra: map[string]interface{}{"softwareprofileid": ""}, wantErr: "softwareprofileid"},
		{name: "missing software profile version", extra: map[string]interface{}{"softwareprofileversionid": ""}, wantErr: "softwareprofileversionid"},
		{name: "missing compute profile", extra: map[string]interface{}{"computeprofileid": ""}, wantErr: "computeprofileid"},
		{name: "missing network profile", extra: map[string]interface{}{"networkprofileid": ""}, wantErr: "networkprofileid"},
		{name: "missing db parameter profile", extra: map[string]interface{}{"dbparameterprofileid": ""}, wantErr: "dbparameterprofileid"},
		{name: "missing cluster", extra: map[string]interface{}{"nxclusterid": ""}, wantErr: "nxclusterid"},
		{name: "missing time machine", extra: map[string]interface{}{"timemachineinfo": []interface{}{}}, wantErr: "timemachineinfo"},
		{name: "wrong database type", extra: map[string]interface{}{"databasetype": "postgres_database"}, wantErr: "oracle_database"},
		{name: "existing db server", extra: map[string]interface{}{"createdbserver": false}, wantErr: "existing db server"},
		{name: "cdb checked without pdb", extra: map[string]interface{}{"oracle_info": []interface{}{sidb(map[string]interface{}{"enable_cdb": true})}}, wantErr: "pdb_name"},
		{name: "cdb checked with pdb", extra: map[string]interface{}{"oracle_info": []interface{}{sidb(map[string]interface{}{"enable_cdb": true, "pdb_name": "PDB01"})}}},
		{name: "pdb without cdb", extra: map[string]interface{}{"oracle_info": []interface{}{sidb(map[string]interface{}{"pdb_name": "PDB01"})}}, wantErr: "pdb_name is only used"},
		{name: "tde checked without passphrase", extra: map[string]interface{}{"oracle_info": []interface{}{sidb(map[string]interface{}{"enable_tde": true})}}, wantErr: "tde_encryption_passphrase is required"},
		{name: "tde checked with passphrase", extra: map[string]interface{}{"oracle_info": []interface{}{sidb(map[string]interface{}{"enable_tde": true, "tde_encryption_passphrase": "secret-tde"})}}},
		{name: "passphrase without tde", extra: map[string]interface{}{"oracle_info": []interface{}{sidb(map[string]interface{}{"tde_encryption_passphrase": "secret-tde"})}}, wantErr: "tde_encryption_passphrase is only used"},
		{name: "scripts stay optional", extra: map[string]interface{}{"oracle_info": []interface{}{sidb(map[string]interface{}{"pre_create_script": "/tmp/before.sh", "post_create_script": "/tmp/after.sh"})}}},
		{name: "siha required fields", extra: map[string]interface{}{"oracle_info": []interface{}{siha(nil)}}},
		{name: "siha missing cluster name", extra: map[string]interface{}{"oracle_info": []interface{}{siha(map[string]interface{}{"cluster_name": nil})}}, wantErr: "cluster_name"},
		{name: "siha missing asm password", extra: map[string]interface{}{"oracle_info": []interface{}{siha(map[string]interface{}{"sys_asm_password": nil})}}, wantErr: "sys_asm_password"},
		{name: "siha missing dbserver name", extra: map[string]interface{}{"oracle_info": []interface{}{siha(map[string]interface{}{"dbserver_name": nil})}}, wantErr: "dbserver_name"},
		{name: "siha scan name", extra: map[string]interface{}{"oracle_info": []interface{}{siha(map[string]interface{}{"scan_name": "scan1"})}}, wantErr: "scan_name"},
		{name: "siha nodes", extra: map[string]interface{}{"oracle_info": []interface{}{siha(nil)}}, nodes: []string{"vm1"}, wantErr: "dbserver_name"},
		{name: "siha cdb without pdb", extra: map[string]interface{}{"oracle_info": []interface{}{siha(map[string]interface{}{"enable_cdb": true})}}, wantErr: "pdb_name"},
		{name: "rac required fields", extra: map[string]interface{}{"clustered": true, "nodecount": 2, "oracle_info": []interface{}{rac(nil)}}, nodes: []string{"vm1", "vm2"}},
		{name: "rac missing scan name", extra: map[string]interface{}{"clustered": true, "nodecount": 2, "oracle_info": []interface{}{rac(map[string]interface{}{"scan_name": nil})}}, nodes: []string{"vm1", "vm2"}, wantErr: "scan_name"},
		{name: "rac missing cluster name", extra: map[string]interface{}{"clustered": true, "nodecount": 2, "oracle_info": []interface{}{rac(map[string]interface{}{"cluster_name": nil})}}, nodes: []string{"vm1", "vm2"}, wantErr: "cluster_name"},
		{name: "rac missing asm password", extra: map[string]interface{}{"clustered": true, "nodecount": 2, "oracle_info": []interface{}{rac(map[string]interface{}{"sys_asm_password": nil})}}, nodes: []string{"vm1", "vm2"}, wantErr: "sys_asm_password"},
		{name: "rac missing dbserver name", extra: map[string]interface{}{"clustered": true, "nodecount": 2, "oracle_info": []interface{}{rac(map[string]interface{}{"dbserver_name": nil})}}, nodes: []string{"vm1", "vm2"}, wantErr: "dbserver_name"},
		{name: "rac ha checkbox", extra: map[string]interface{}{"clustered": true, "nodecount": 2, "oracle_info": []interface{}{rac(map[string]interface{}{"enable_ha": true})}}, nodes: []string{"vm1", "vm2"}, wantErr: "enable_ha = false"},
		{name: "rac not clustered", extra: map[string]interface{}{"clustered": false, "nodecount": 2, "oracle_info": []interface{}{rac(nil)}}, nodes: []string{"vm1", "vm2"}, wantErr: "clustered = true"},
		{name: "rac one node", extra: map[string]interface{}{"clustered": true, "nodecount": 1, "oracle_info": []interface{}{rac(nil)}}, wantErr: "nodecount >= 2"},
		{name: "rac node count mismatch", extra: map[string]interface{}{"clustered": true, "nodecount": 3, "oracle_info": []interface{}{rac(nil)}}, nodes: []string{"vm1", "vm2"}, wantErr: "one nodes block per nodecount"},
		{name: "rac no nodes", extra: map[string]interface{}{"clustered": true, "nodecount": 2, "oracle_info": []interface{}{rac(nil)}}, wantErr: "nodes block"},
		{name: "rac tde without passphrase", extra: map[string]interface{}{"clustered": true, "nodecount": 2, "oracle_info": []interface{}{rac(map[string]interface{}{"enable_tde": true})}}, nodes: []string{"vm1", "vm2"}, wantErr: "tde_encryption_passphrase"},
		{name: "rac cdb with pdb", extra: map[string]interface{}{"clustered": true, "nodecount": 2, "oracle_info": []interface{}{rac(map[string]interface{}{"enable_cdb": true, "pdb_name": "PDB01"})}}, nodes: []string{"vm1", "vm2"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := oracleSIDBResourceData(t, tc.extra)
			if tc.nodes != nil {
				require.NoError(t, d.Set("nodes", oracleRACNodes(t, tc.nodes...)))
			}
			err := schemaValidation("ndb_provision_database", d)
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.wantErr)
		})
	}
}
