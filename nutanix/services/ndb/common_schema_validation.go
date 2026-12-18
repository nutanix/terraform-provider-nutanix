package ndb

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var requiredResourceFields map[string]map[string][]string = map[string]map[string][]string{
	"ndb_provision_database": {
		"createdbserver": {
			"databasetype", "softwareprofileid", "softwareprofileversionid", "computeprofileid",
			"networkprofileid", "dbparameterprofileid", "nxclusterid", "sshpublickey", "timemachineinfo", "nodes",
		},
		"registerdbserver": {"databasetype", "dbparameterprofileid", "timemachineinfo", "nodes"},
	},
}

func schemaValidation(resourceName string, d *schema.ResourceData) error {
	if resourceName == "ndb_provision_database" {
		if _, ok := d.GetOk("oracle_info"); ok {
			return validateOracleSIDBProvision(d)
		}
	}

	var diagMap []string
	if vals, ok := requiredResourceFields[resourceName]; ok {
		//nolint:staticcheck
		if dbVal, ok := d.GetOkExists("createdbserver"); ok {
			if dbVal.(bool) {
				createVals := vals["createdbserver"]
				for _, attr := range createVals {
					if _, ok := d.GetOk(attr); !ok {
						diagMap = append(diagMap, attr)
					}
				}
			} else {
				registerVals := vals["registerdbserver"]
				for _, attr := range registerVals {
					if _, ok := d.GetOk(attr); !ok {
						diagMap = append(diagMap, attr)
					}
				}
			}
		}
		if diagMap != nil {
			return fmt.Errorf("missing required fields are %s for %s", diagMap, resourceName)
		}
	}
	return nil
}

// validateOracleSIDBProvision checks an Oracle single-instance, SIHA, or RAC create.
// The Postgres required-field list demands sshpublickey and nodes. Oracle
// single instance and SIHA do not use those. RAC uses nodes and not sshpublickey.
func validateOracleSIDBProvision(d *schema.ResourceData) error {
	if !d.Get("createdbserver").(bool) {
		return fmt.Errorf("oracle provision on an existing db server is not supported")
	}

	if d.Get("databasetype").(string) != "oracle_database" {
		return fmt.Errorf("oracle_info requires databasetype to be \"oracle_database\"")
	}

	required := []string{
		"softwareprofileid",
		"softwareprofileversionid",
		"computeprofileid",
		"networkprofileid",
		"dbparameterprofileid",
		"nxclusterid",
		"timemachineinfo",
	}
	var missing []string
	for _, attr := range required {
		if _, ok := d.GetOk(attr); !ok {
			missing = append(missing, attr)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required fields are %s for ndb_provision_database", missing)
	}

	info := d.Get("oracle_info").([]interface{})
	if len(info) == 0 || info[0] == nil {
		return fmt.Errorf("oracle_info is required to provision an oracle database")
	}
	val := info[0].(map[string]interface{})
	topology, _ := val["topology"].(string)
	if topology == "" {
		topology = "single_instance"
	}

	nodeCount := 0
	if nodes, ok := d.GetOk("nodes"); ok {
		nodeCount = nodes.(*schema.Set).Len()
	}

	switch topology {
	case "single_instance":
		if d.Get("nodecount").(int) != 1 {
			return fmt.Errorf("oracle single instance requires nodecount = 1")
		}
		if d.Get("clustered").(bool) {
			return fmt.Errorf("oracle single instance requires clustered = false")
		}
		if nodeCount > 0 {
			return fmt.Errorf("oracle single instance does not use nodes; set oracle_info.dbserver_name")
		}
		if val["dbserver_name"] == "" {
			return fmt.Errorf("oracle single instance requires oracle_info.dbserver_name")
		}
		if val["enable_ha"] == true {
			return fmt.Errorf("set topology = \"siha\" to enable Oracle SIHA")
		}
		if val["cluster_name"] != "" || val["sys_asm_password"] != "" {
			return fmt.Errorf("cluster_name and sys_asm_password are only used when topology = \"siha\" or topology = \"rac\"")
		}
		if err := rejectRACOnlyOracleArgs(val); err != nil {
			return err
		}
	case "siha":
		if d.Get("nodecount").(int) != 1 {
			return fmt.Errorf("oracle SIHA requires nodecount = 1")
		}
		if d.Get("clustered").(bool) {
			return fmt.Errorf("oracle SIHA requires clustered = false")
		}
		if nodeCount > 0 {
			return fmt.Errorf("oracle SIHA uses oracle_info.dbserver_name with a single-instance network profile")
		}
		if val["dbserver_name"] == "" {
			return fmt.Errorf("oracle SIHA requires oracle_info.dbserver_name")
		}
		if val["cluster_name"] == "" || val["sys_asm_password"] == "" {
			return fmt.Errorf("oracle SIHA requires oracle_info.cluster_name and oracle_info.sys_asm_password")
		}
		if err := rejectRACOnlyOracleArgs(val); err != nil {
			return err
		}
	case "rac":
		if d.Get("nodecount").(int) < 2 {
			return fmt.Errorf("oracle RAC requires nodecount >= 2")
		}
		if !d.Get("clustered").(bool) {
			return fmt.Errorf("oracle RAC requires clustered = true")
		}
		if err := validateOracleRACNodes(d); err != nil {
			return err
		}
		if val["dbserver_name"] == "" {
			return fmt.Errorf("oracle RAC requires oracle_info.dbserver_name")
		}
		if val["cluster_name"] == "" || val["sys_asm_password"] == "" || val["scan_name"] == "" {
			return fmt.Errorf("oracle RAC requires oracle_info.cluster_name, oracle_info.sys_asm_password, and oracle_info.scan_name")
		}
		if val["enable_ha"] == true {
			return fmt.Errorf("oracle RAC sends enable_ha = false; leave enable_ha unset")
		}
	default:
		return fmt.Errorf("oracle topology %q is not supported", topology)
	}
	return validateOracleConditionalArgs(val)
}

func validateOracleConditionalArgs(val map[string]interface{}) error {
	cdb, _ := val["enable_cdb"].(bool)
	pdbName, _ := val["pdb_name"].(string)
	if cdb && pdbName == "" {
		return fmt.Errorf("oracle_info.pdb_name is required when enable_cdb is true")
	}
	if !cdb && pdbName != "" {
		return fmt.Errorf("oracle_info.pdb_name is only used when enable_cdb is true")
	}

	tde, _ := val["enable_tde"].(bool)
	passphrase, _ := val["tde_encryption_passphrase"].(string)
	if tde && passphrase == "" {
		return fmt.Errorf("oracle_info.tde_encryption_passphrase is required when enable_tde is true")
	}
	if !tde && passphrase != "" {
		return fmt.Errorf("oracle_info.tde_encryption_passphrase is only used when enable_tde is true")
	}
	return nil
}

func rejectRACOnlyOracleArgs(val map[string]interface{}) error {
	if val["scan_name"] != "" || val["asm_driver"] != "" {
		return fmt.Errorf("scan_name and asm_driver are only used when topology = \"rac\"")
	}
	return nil
}

func validateOracleRACNodes(d *schema.ResourceData) error {
	nodes, ok := d.GetOk("nodes")
	if !ok {
		return fmt.Errorf("oracle RAC requires a nodes block for each database server VM")
	}
	set := nodes.(*schema.Set)
	if set.Len() != d.Get("nodecount").(int) {
		return fmt.Errorf("oracle RAC requires one nodes block per nodecount")
	}
	for _, raw := range set.List() {
		node := raw.(map[string]interface{})
		vmName, _ := node["vmname"].(string)
		if vmName == "" {
			return fmt.Errorf("oracle RAC requires nodes.vmname")
		}
		if !oracleNodeTypeIsDatabase(node["properties"]) {
			return fmt.Errorf("oracle RAC node %s requires properties { name = \"node_type\", value = \"database\" }", vmName)
		}
	}
	return nil
}

func oracleNodeTypeIsDatabase(raw interface{}) bool {
	set, ok := raw.(*schema.Set)
	if !ok {
		return false
	}
	for _, item := range set.List() {
		prop := item.(map[string]interface{})
		if prop["name"] == "node_type" && prop["value"] == "database" {
			return true
		}
	}
	return false
}
