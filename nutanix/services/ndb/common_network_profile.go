package ndb

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	era "github.com/terraform-providers/terraform-provider-nutanix/nutanix/sdks/v3/era"
	"github.com/terraform-providers/terraform-provider-nutanix/utils"
)

// networkEngineSchema is the per engine block (postgres_database, sqlserver_database)
// of network_profile. Exactly one engine block must be given.
func networkEngineSchema() *schema.Schema {
	return &schema.Schema{
		Type:     schema.TypeList,
		Optional: true,
		MaxItems: 1,
		ExactlyOneOf: []string{
			"network_profile.0.postgres_database",
			"network_profile.0.sqlserver_database",
		},
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"single_instance": {
					Type:     schema.TypeList,
					Optional: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"vlan_name": {
								Type:     schema.TypeString,
								Optional: true,
							},
							"enable_ip_address_selection": {
								Type:     schema.TypeString,
								Optional: true,
							},
						},
					},
				},
				"ha_instance": {
					Type:     schema.TypeList,
					Optional: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"vlan_name": {
								Type:     schema.TypeList,
								Optional: true,
								Elem: &schema.Schema{
									Type: schema.TypeString,
								},
							},
							"cluster_name": {
								Type:     schema.TypeList,
								Optional: true,
								Elem: &schema.Schema{
									Type: schema.TypeString,
								},
							},
							"cluster_id": {
								Type:     schema.TypeList,
								Optional: true,
								Elem: &schema.Schema{
									Type: schema.TypeString,
								},
							},
							"num_of_clusters": {
								Type:     schema.TypeString,
								Optional: true,
							},
							"enable_ip_address_selection": {
								Type:     schema.TypeString,
								Optional: true,
							},
						},
					},
				},
			},
		},
	}
}

// networkClusterAssociationSchema is version_cluster_association of network_profile.
// Exactly one of nx_cluster_id or nx_cluster_name is expected per block, which is checked
// in expandVersionClusterAssociation because the block can be repeated.
func networkClusterAssociationSchema() *schema.Schema {
	return &schema.Schema{
		Type:     schema.TypeList,
		Optional: true,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"nx_cluster_id": {
					Type:     schema.TypeString,
					Optional: true,
				},
				"nx_cluster_name": {
					Type:     schema.TypeString,
					Optional: true,
				},
			},
		},
	}
}

// expandVersionClusterAssociation converts version_cluster_association blocks, resolving
// nx_cluster_name to the cluster id.
func expandVersionClusterAssociation(ctx context.Context, svc era.Service, list []interface{}) ([]*era.VersionClusterAssociation, error) {
	out := make([]*era.VersionClusterAssociation, 0, len(list))
	for _, v := range list {
		val, ok := v.(map[string]interface{})
		if !ok {
			continue
		}
		id, _ := val["nx_cluster_id"].(string)
		name, _ := val["nx_cluster_name"].(string)
		if (id == "") == (name == "") {
			return nil, fmt.Errorf("exactly one of nx_cluster_id or nx_cluster_name must be set in version_cluster_association")
		}
		if name != "" {
			ids, err := resolveClusterIDs(ctx, svc, nil, []string{name})
			if err != nil {
				return nil, err
			}
			id = ids[0]
		}
		out = append(out, &era.VersionClusterAssociation{
			NxClusterID: utils.StringPtr(id),
		})
	}
	return out, nil
}

// networkProfileTopology returns the topology to send to NDB for a network_profile block.
// For sqlserver_database a single instance profile is sent as ALL and the topology must match
// the instance block that is used.
func networkProfileTopology(val map[string]interface{}) (string, error) {
	topology, _ := val["topology"].(string)

	ss, _ := val["sqlserver_database"].([]interface{})
	if len(ss) == 0 {
		return topology, nil
	}
	block, _ := ss[0].(map[string]interface{})
	single, _ := block["single_instance"].([]interface{})
	ha, _ := block["ha_instance"].([]interface{})

	switch {
	case topology == "single" && len(single) > 0 && len(ha) == 0:
		return "ALL", nil
	case topology == "cluster" && len(ha) > 0 && len(single) == 0:
		return "cluster", nil
	}
	want := "single_instance"
	if topology == "cluster" {
		want = "ha_instance"
	}
	return "", fmt.Errorf("network_profile topology %q requires only a %s block inside sqlserver_database", topology, want)
}

// expandNetworkProfileBlock fills the properties and cluster association of a network_profile block.
func expandNetworkProfileBlock(ctx context.Context, svc era.Service, val map[string]interface{}, req *era.ProfileRequest) error {
	for _, engine := range []string{"postgres_database", "sqlserver_database"} {
		ps, _ := val[engine].([]interface{})
		if len(ps) == 0 {
			continue
		}
		props, err := expandNetworkProfileProperties(ctx, svc, ps)
		if err != nil {
			return err
		}
		req.Properties = props
	}

	if cls, ok := val["version_cluster_association"].([]interface{}); ok {
		out, err := expandVersionClusterAssociation(ctx, svc, cls)
		if err != nil {
			return err
		}
		req.VersionClusterAssociation = out
	}
	return nil
}
