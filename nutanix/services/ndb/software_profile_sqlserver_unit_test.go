package ndb

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/require"
	"github.com/terraform-providers/terraform-provider-nutanix/utils"
)

func TestUnitNDBExpandSoftwareProfilePropSQLServerInstaller(t *testing.T) {
	t.Parallel()

	props := expandSoftwareProfileProp([]interface{}{map[string]interface{}{
		"source_dbserver_id": "vm-id",
		"installer_file_locations": []interface{}{
			`\\10.0.0.1\Backup\sql.iso`,
			`\\10.0.0.2\c$\patch.exe`,
			`\\10.0.0.1\Backup\sql.iso`, // duplicates are sent as given
		},
		"patch_location_username":   `.\administrator`,
		"patch_location_password":   "secret",
		"base_profile_version_name": "v (1.0)",
	}})

	got := map[string]string{}
	var names []string
	for _, p := range props {
		got[utils.StringValue(p.Name)] = utils.StringValue(p.Value)
		names = append(names, utils.StringValue(p.Name))
		require.False(t, p.Secure)
	}

	require.Equal(t, []string{
		"SOURCE_DBSERVER_ID",
		"PATCH_LOCATION_USERNAME",
		"PATCH_LOCATION_PASSWORD",
		"INSTALLER_FILE_LOCATIONS",
		"BASE_PROFILE_VERSION_NAME",
	}, names)
	require.Equal(t, `.\administrator`, got["PATCH_LOCATION_USERNAME"])
	require.Equal(t, "secret", got["PATCH_LOCATION_PASSWORD"])
	require.Equal(t, `\\10.0.0.1\Backup\sql.iso,\\10.0.0.2\c$\patch.exe,\\10.0.0.1\Backup\sql.iso`, got["INSTALLER_FILE_LOCATIONS"])
}

func TestUnitNDBExpandSoftwareProfilePropWithoutInstaller(t *testing.T) {
	t.Parallel()

	props := expandSoftwareProfileProp([]interface{}{map[string]interface{}{
		"source_dbserver_id":       "vm-id",
		"installer_file_locations": []interface{}{},
		"patch_location_username":  "",
		"patch_location_password":  "",
	}})
	require.Len(t, props, 1)
	require.Equal(t, "SOURCE_DBSERVER_ID", utils.StringValue(props[0].Name))
}

func TestUnitNDBSoftwareProfileInstallerSchema(t *testing.T) {
	t.Parallel()

	validate := func(res *schema.Resource, cfg map[string]interface{}) bool {
		return !res.Validate(terraform.NewResourceConfigRaw(cfg)).HasError()
	}

	profile := ResourceNutanixNDBProfile()
	sw := func(engine string, block map[string]interface{}) map[string]interface{} {
		return map[string]interface{}{
			"name":             "p",
			"software_profile": []interface{}{map[string]interface{}{engine: []interface{}{block}}},
		}
	}
	installer := []interface{}{`\\10.0.0.1\Backup\sql.iso`}

	t.Run("profile: installer files only", func(t *testing.T) {
		t.Parallel()
		require.True(t, validate(profile, sw("sqlserver_database", map[string]interface{}{
			"source_dbserver_id":       "vm",
			"installer_file_locations": installer,
		})))
	})
	t.Run("profile: username and password together", func(t *testing.T) {
		t.Parallel()
		require.True(t, validate(profile, sw("sqlserver_database", map[string]interface{}{
			"source_dbserver_id":       "vm",
			"installer_file_locations": installer,
			"patch_location_username":  "u",
			"patch_location_password":  "p",
		})))
	})
	t.Run("profile: username without password", func(t *testing.T) {
		t.Parallel()
		require.False(t, validate(profile, sw("sqlserver_database", map[string]interface{}{
			"source_dbserver_id":      "vm",
			"patch_location_username": "u",
		})))
	})
	t.Run("profile: password without username", func(t *testing.T) {
		t.Parallel()
		require.False(t, validate(profile, sw("sqlserver_database", map[string]interface{}{
			"source_dbserver_id":      "vm",
			"patch_location_password": "p",
		})))
	})
	t.Run("profile: not available for postgres", func(t *testing.T) {
		t.Parallel()
		require.False(t, validate(profile, sw("postgres_database", map[string]interface{}{
			"source_dbserver_id":       "vm",
			"installer_file_locations": installer,
		})))
	})

	t.Run("password is write only and sensitive", func(t *testing.T) {
		t.Parallel()
		engine := profile.Schema["software_profile"].Elem.(*schema.Resource).Schema["sqlserver_database"].Elem.(*schema.Resource)
		pw := engine.Schema["patch_location_password"]
		require.True(t, pw.WriteOnly)
		require.True(t, pw.Sensitive)
	})

	version := ResourceNutanixNDBSoftwareVersionProfile()
	base := func(block map[string]interface{}) map[string]interface{} {
		return map[string]interface{}{
			"profile_id":         "p",
			"name":               "v",
			"engine_type":        "sqlserver_database",
			"sqlserver_database": []interface{}{block},
		}
	}
	t.Run("version: username and password together", func(t *testing.T) {
		t.Parallel()
		require.True(t, validate(version, base(map[string]interface{}{
			"source_dbserver_id":       "vm",
			"installer_file_locations": installer,
			"patch_location_username":  "u",
			"patch_location_password":  "p",
		})))
	})
	t.Run("version: username without password", func(t *testing.T) {
		t.Parallel()
		require.False(t, validate(version, base(map[string]interface{}{
			"source_dbserver_id":      "vm",
			"patch_location_username": "u",
		})))
	})
}
