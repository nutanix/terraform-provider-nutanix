package ndb

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	era "github.com/terraform-providers/terraform-provider-nutanix/nutanix/sdks/v3/era"
	"github.com/terraform-providers/terraform-provider-nutanix/utils"
)

const (
	sqlServerTopologyInstance = "instance"
	sqlServerTopologyDatabase = "database"
)

// sqlServerParam describes one sqlserver_database parameter. The slices below are ordered
// so the request body is deterministic.
type sqlServerParam struct {
	name  string
	def   string
	valid []string
}

var (
	sqlServerTrueFalse = []string{"True", "False"}

	sqlServerInstanceParams = []sqlServerParam{
		{"min_server_memory_in_mb", "0", nil},
		{"enable_contained_databases", "False", sqlServerTrueFalse},
		{"max_degree_of_parallelism", "0", nil},
		{"optimize_for_ad_hoc_workloads", "False", sqlServerTrueFalse},
		{"audit_login", "Failed Logins only", []string{
			"None",
			"Failed Logins only",
			"Successful logins only",
			"Both failed and successful logins",
		}},
		{"max_server_memory_in_mb", "2147483647", nil},
	}

	sqlServerDatabaseParams = []sqlServerParam{
		{"database_readonly", "False", sqlServerTrueFalse},
		{"restrict_access", "MULTI_USER", []string{"MULTI_USER", "SINGLE_USER", "RESTRICTED_USER"}},
	}
)

func sqlServerParamsSchema(params []sqlServerParam, exactlyOneOf []string) *schema.Schema {
	fields := map[string]*schema.Schema{}
	for _, p := range params {
		s := &schema.Schema{
			Type:     schema.TypeString,
			Optional: true,
			Default:  p.def,
		}
		if len(p.valid) > 0 {
			s.ValidateFunc = validation.StringInSlice(p.valid, false)
		}
		fields[p.name] = s
	}
	return &schema.Schema{
		Type:         schema.TypeList,
		Optional:     true,
		MaxItems:     1,
		ExactlyOneOf: exactlyOneOf,
		Elem:         &schema.Resource{Schema: fields},
	}
}

// sqlServerDatabaseParameterSchema is the sqlserver_database block of database_parameter_profile.
// Exactly one of instance or database must be given, which also decides the profile topology.
func sqlServerDatabaseParameterSchema() *schema.Schema {
	const path = "database_parameter_profile.0.sqlserver_database.0."
	oneOf := []string{path + sqlServerTopologyInstance, path + sqlServerTopologyDatabase}

	return &schema.Schema{
		Type:     schema.TypeList,
		Optional: true,
		MaxItems: 1,
		ExactlyOneOf: []string{
			"database_parameter_profile.0.postgres_database",
			"database_parameter_profile.0.sqlserver_database",
		},
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				sqlServerTopologyInstance: sqlServerParamsSchema(sqlServerInstanceParams, oneOf),
				sqlServerTopologyDatabase: sqlServerParamsSchema(sqlServerDatabaseParams, oneOf),
			},
		},
	}
}

// sqlServerDatabaseParameterTopology returns instance or database for a sqlserver_database
// parameter profile, and an empty string when the profile is not a sqlserver one.
func sqlServerDatabaseParameterTopology(profile []interface{}) string {
	for _, v := range profile {
		val, ok := v.(map[string]interface{})
		if !ok {
			continue
		}
		ss, ok := val["sqlserver_database"].([]interface{})
		if !ok || len(ss) == 0 {
			continue
		}
		block, ok := ss[0].(map[string]interface{})
		if !ok {
			continue
		}
		for _, tp := range []string{sqlServerTopologyInstance, sqlServerTopologyDatabase} {
			if l, ok := block[tp].([]interface{}); ok && len(l) > 0 {
				return tp
			}
		}
	}
	return ""
}

// expandSQLServerDatabaseParameterProps converts the sqlserver_database block into profile
// properties. A parameter that is not set falls back to its default, so an empty
// instance {} or database {} block still sends the full default set.
func expandSQLServerDatabaseParameterProps(ss []interface{}) []*era.ProfileProperties {
	prop := []*era.ProfileProperties{}
	if len(ss) == 0 {
		return prop
	}
	block, ok := ss[0].(map[string]interface{})
	if !ok {
		return prop
	}

	topologies := []struct {
		name   string
		params []sqlServerParam
	}{
		{sqlServerTopologyInstance, sqlServerInstanceParams},
		{sqlServerTopologyDatabase, sqlServerDatabaseParams},
	}
	for _, tp := range topologies {
		l, ok := block[tp.name].([]interface{})
		if !ok || len(l) == 0 {
			continue
		}
		// an empty block can come through as a nil element
		fields, _ := l[0].(map[string]interface{})
		for _, p := range tp.params {
			value := p.def
			if v, ok := fields[p.name].(string); ok && v != "" {
				value = v
			}
			prop = append(prop, &era.ProfileProperties{
				Name:   utils.StringPtr(p.name),
				Value:  utils.StringPtr(value),
				Secure: false,
			})
		}
	}
	return prop
}
