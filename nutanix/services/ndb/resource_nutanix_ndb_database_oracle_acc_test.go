package ndb_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	acc "github.com/terraform-providers/terraform-provider-nutanix/nutanix/acctest"
)

func TestAccEraOracleSIDB(t *testing.T) {
	profile, ok := oracleAccConfigured(testVars.Oracle.SIDB)
	if !ok {
		t.Skip("oracle.sidb profile names are empty in test_config.json")
	}
	r := acc.RandIntBetween(100, 199)
	name := fmt.Sprintf("test-oracle-sidb-%d", r)
	sys, system := oracleAccDBPasswordsIfAcc(t)
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccEraPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckNutanixNDBDatabaseDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccOracleDatabaseConfig(profile, "single_instance", name, "oracle sidb", r, sys, system, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceNameDB, "name", name),
					resource.TestCheckResourceAttr(resourceNameDB, "databasetype", "oracle_database"),
					resource.TestCheckResourceAttr(resourceNameDB, "database_nodes.#", "1"),
					resource.TestCheckResourceAttrSet(resourceNameDB, "time_machine_id"),
				),
			},
			{
				Config: testAccOracleDatabaseConfig(profile, "single_instance", name, "oracle sidb updated", r, sys, system, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceNameDB, "description", "oracle sidb updated"),
				),
			},
		},
	})
}

func TestAccEraOracleSIHA(t *testing.T) {
	profile, ok := oracleAccConfigured(testVars.Oracle.SIHA)
	if !ok {
		t.Skip("oracle.siha profile names are empty in test_config.json")
	}
	r := acc.RandIntBetween(200, 299)
	name := fmt.Sprintf("test-oracle-siha-%d", r)
	sys, system := oracleAccDBPasswordsIfAcc(t)
	asm := oracleAccASMPasswordIfAcc(t)
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccEraPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckNutanixNDBDatabaseDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccOracleDatabaseConfig(profile, "siha", name, "oracle siha", r, sys, system, asm),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceNameDB, "name", name),
					resource.TestCheckResourceAttr(resourceNameDB, "databasetype", "oracle_database"),
					resource.TestCheckResourceAttr(resourceNameDB, "database_nodes.#", "1"),
					resource.TestCheckResourceAttrSet(resourceNameDB, "time_machine_id"),
				),
			},
		},
	})
}

func TestAccEraOracleRAC(t *testing.T) {
	profile, ok := oracleAccConfigured(testVars.Oracle.RAC)
	if !ok {
		t.Skip("oracle.rac profile names are empty in test_config.json")
	}
	r := acc.RandIntBetween(300, 399)
	name := fmt.Sprintf("test-oracle-rac-%d", r)
	sys, system := oracleAccDBPasswordsIfAcc(t)
	asm := oracleAccASMPasswordIfAcc(t)
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccEraPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckNutanixNDBDatabaseDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccOracleDatabaseConfig(profile, "rac", name, "oracle rac", r, sys, system, asm),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceNameDB, "name", name),
					resource.TestCheckResourceAttr(resourceNameDB, "databasetype", "oracle_database"),
					resource.TestCheckResourceAttr(resourceNameDB, "database_nodes.#", "2"),
					resource.TestCheckResourceAttrSet(resourceNameDB, "time_machine_id"),
				),
			},
		},
	})
}

func oracleAccConfigured(profile oracleAccProfile) (oracleAccProfile, bool) {
	ok := profile.SoftwareProfile != "" && profile.ComputeProfile != "" && profile.NetworkProfile != "" &&
		profile.DBParamsProfile != "" && profile.SLA != "" && profile.Cluster != ""
	return profile, ok
}

func oracleAccDBPasswordsIfAcc(t *testing.T) (string, string) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		return "unset", "unset"
	}
	return oracleAccDBPasswords(t)
}

func oracleAccASMPasswordIfAcc(t *testing.T) string {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		return "unset"
	}
	return oracleAccASMPassword(t)
}

func oracleAccDBPasswords(t *testing.T) (string, string) {
	t.Helper()
	sys := os.Getenv("NDB_ORACLE_SYS_PASSWORD")
	system := os.Getenv("NDB_ORACLE_SYSTEM_PASSWORD")
	if sys == "" || system == "" {
		t.Fatal("NDB_ORACLE_SYS_PASSWORD and NDB_ORACLE_SYSTEM_PASSWORD must be set")
	}
	return sys, system
}

func oracleAccASMPassword(t *testing.T) string {
	t.Helper()
	asm := os.Getenv("NDB_ORACLE_SYS_ASM_PASSWORD")
	if asm == "" {
		t.Fatal("NDB_ORACLE_SYS_ASM_PASSWORD must be set")
	}
	return asm
}

func testAccOracleDatabaseConfig(profile oracleAccProfile, topology, name, desc string, r int, sys, system, asm string) string {
	extra := ""
	nodes := ""
	switch topology {
	case "siha":
		extra = fmt.Sprintf(`
			enable_ha = true
			cluster_name = "SIHACL%[1]d"
			sys_asm_password = "%[2]s"
		`, r, asm)
	case "rac":
		extra = fmt.Sprintf(`
			cluster_name = "RACCL%[1]d"
			scan_name = "racscan%[1]d"
			sys_asm_password = "%[2]s"
		`, r, asm)
		nodes = fmt.Sprintf(`
		clustered = true
		nodecount = 2
		nodes {
			vmname = "oracle-rac-%[1]d-1"
			properties {
				name  = "node_type"
				value = "database"
			}
		}
		nodes {
			vmname = "oracle-rac-%[1]d-2"
			properties {
				name  = "node_type"
				value = "database"
			}
		}
		`, r)
	default:
		topology = "single_instance"
	}

	return fmt.Sprintf(`
	data "nutanix_ndb_profiles" "p" {}
	data "nutanix_ndb_slas" "slas" {}
	data "nutanix_ndb_clusters" "clusters" {}

	locals {
		profiles_by_type = {
			for p in data.nutanix_ndb_profiles.p.profiles : p.type => p...
		}
		compute_profiles = {
			for p in local.profiles_by_type.Compute : p.name => p
		}
		network_profiles = {
			for p in local.profiles_by_type.Network : p.name => p
		}
		database_parameter_profiles = {
			for p in local.profiles_by_type.Database_Parameter : p.name => p
		}
		software_profiles = {
			for p in local.profiles_by_type.Software : p.name => p
		}
		slas = {
			for p in data.nutanix_ndb_slas.slas.slas : p.name => p
		}
		clusters = {
			for p in data.nutanix_ndb_clusters.clusters.clusters : p.name => p
		}
	}

	resource "nutanix_ndb_database" "acctest-managed" {
		databasetype             = "oracle_database"
		name                     = "%[1]s"
		description              = "%[2]s"
		softwareprofileid        = local.software_profiles[%[3]q].id
		softwareprofileversionid = local.software_profiles[%[3]q].latest_version_id
		computeprofileid         = local.compute_profiles[%[4]q].id
		networkprofileid         = local.network_profiles[%[5]q].id
		dbparameterprofileid     = local.database_parameter_profiles[%[6]q].id
		nxclusterid              = local.clusters[%[7]q].id
		createdbserver           = true
		%[8]s

		oracle_info {
			topology             = "%[9]s"
			listener_port        = "1521"
			database_size        = "200"
			database_fra_size    = "200"
			dbserver_name        = "oracle-dbserver-%[10]d"
			global_database_name = "ORCL%[10]d"
			db_unique_name       = "ORCL%[10]d"
			oracle_sid           = "ORCL%[10]d"
			sys_password         = "%[11]s"
			system_password      = "%[12]s"
			%[13]s
		}

		timemachineinfo {
			name  = "oracle-tm-%[10]d"
			slaid = local.slas[%[14]q].id
			schedule {
				snapshottimeofday {
					hours   = 1
					minutes = 0
					seconds = 0
				}
				continuousschedule {
					enabled           = true
					logbackupinterval = 120
					snapshotsperday   = 1
				}
				weeklyschedule {
					enabled   = true
					dayofweek = "THURSDAY"
				}
				monthlyschedule {
					enabled    = true
					dayofmonth = 17
				}
				quartelyschedule {
					enabled    = true
					startmonth = "JANUARY"
					dayofmonth = 17
				}
				yearlyschedule {
					enabled    = false
					dayofmonth = 31
					month      = "DECEMBER"
				}
			}
		}
	}
	`, name, desc, profile.SoftwareProfile, profile.ComputeProfile, profile.NetworkProfile, profile.DBParamsProfile, profile.Cluster, nodes, topology, r, sys, system, extra, profile.SLA)
}
