package ndb

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/url"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	conns "github.com/terraform-providers/terraform-provider-nutanix/nutanix"
	era "github.com/terraform-providers/terraform-provider-nutanix/nutanix/sdks/v3/era"
	"github.com/terraform-providers/terraform-provider-nutanix/utils"
)

var (
	eraDelay            = 1 * time.Minute
	EraProvisionTimeout = 75 * time.Minute
)

func ResourceDatabaseInstance() *schema.Resource {
	return &schema.Resource{
		CreateContext: createDatabaseInstance,
		ReadContext:   readDatabaseInstance,
		UpdateContext: updateDatabaseInstance,
		DeleteContext: deleteDatabaseInstance,
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(EraProvisionTimeout),
			Update: schema.DefaultTimeout(EraProvisionTimeout),
			Delete: schema.DefaultTimeout(EraProvisionTimeout),
		},
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Schema: map[string]*schema.Schema{
			"database_instance_id": {
				Type:     schema.TypeString,
				Computed: true,
				Optional: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},

			"databasetype": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},

			"name": {
				Type:     schema.TypeString,
				Required: true,
			},

			"softwareprofileid": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},

			"softwareprofileversionid": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},

			"computeprofileid": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},

			"networkprofileid": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"dbparameterprofileid": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},

			"newdbservertimezone": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},

			"nxclusterid": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},

			"sshpublickey": {
				Type:      schema.TypeString,
				Optional:  true,
				ForceNew:  true,
				Sensitive: true,
			},

			"createdbserver": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  true,
			},

			"dbserverid": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},

			"clustered": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
				ForceNew: true,
			},

			"autotunestagingdrive": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  true,
			},

			"nodecount": {
				Type:     schema.TypeInt,
				Optional: true,
				Default:  1,
				ForceNew: true,
			},

			"vm_password": {
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
			},

			"actionarguments": actionArgumentsSchema(),

			"timemachineinfo": timeMachineInfoSchema(),

			"nodes": nodesSchema(),

			"properties": {
				Type:        schema.TypeList,
				Description: "List of all the properties",
				Computed:    true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "",
						},

						"value": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "",
						},
					},
				},
			},
			"postgresql_info": {
				Type:          schema.TypeList,
				Optional:      true,
				MaxItems:      1,
				ConflictsWith: []string{"oracle_info"},
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"listener_port": {
							Type:     schema.TypeString,
							Required: true,
						},
						"database_size": {
							Type:     schema.TypeString,
							Required: true,
						},
						"auto_tune_staging_drive": {
							Type:     schema.TypeBool,
							Optional: true,
							Default:  true,
						},
						"allocate_pg_hugepage": {
							Type:     schema.TypeBool,
							Optional: true,
							Default:  false,
						},
						"cluster_database": {
							Type:     schema.TypeBool,
							Optional: true,
							Default:  false,
						},
						"auth_method": {
							Type:     schema.TypeString,
							Optional: true,
							Default:  "md5",
						},
						"database_names": {
							Type:     schema.TypeString,
							Required: true,
						},
						"db_password": {
							Type:      schema.TypeString,
							Required:  true,
							Sensitive: true,
						},
						"pre_create_script": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"post_create_script": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"ha_instance": {
							Type:     schema.TypeList,
							Optional: true,
							MaxItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"cluster_name": {
										Type:     schema.TypeString,
										Required: true,
									},
									"cluster_description": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"patroni_cluster_name": {
										Type:     schema.TypeString,
										Required: true,
									},
									"proxy_read_port": {
										Type:     schema.TypeString,
										Required: true,
									},
									"proxy_write_port": {
										Type:     schema.TypeString,
										Required: true,
									},
									"provision_virtual_ip": {
										Type:     schema.TypeBool,
										Optional: true,
										Default:  true,
									},
									"deploy_haproxy": {
										Type:     schema.TypeBool,
										Optional: true,
										Default:  false,
									},
									"enable_synchronous_mode": {
										Type:     schema.TypeBool,
										Optional: true,
										Default:  true,
									},
									"failover_mode": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"node_type": {
										Type:     schema.TypeString,
										Optional: true,
										Default:  "database",
									},
									"archive_wal_expire_days": {
										Type:     schema.TypeInt,
										Optional: true,
										Default:  -1,
									},
									"backup_policy": {
										Type:     schema.TypeString,
										Optional: true,
										Default:  "primary_only",
									},
									"enable_peer_auth": {
										Type:     schema.TypeBool,
										Optional: true,
										Default:  false,
									},
								},
							},
						},
					},
				},
			},

			"oracle_info": oracleInfoSchema(),

			"maintenance_tasks": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"maintenance_window_id": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"tasks": {
							Type:     schema.TypeList,
							Optional: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"task_type": {
										Type:         schema.TypeString,
										Optional:     true,
										ValidateFunc: validation.StringInSlice([]string{"OS_PATCHING", "DB_PATCHING"}, false),
									},
									"pre_command": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"post_command": {
										Type:     schema.TypeString,
										Optional: true,
									},
								},
							},
						},
					},
				},
			},
			"cluster_info": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"cluster_ip_infos": {
							Type:     schema.TypeList,
							Required: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"nx_cluster_id": {
										Type:     schema.TypeString,
										Required: true,
									},
									"ip_infos": {
										Type:     schema.TypeList,
										Optional: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"ip_type": {
													Type:     schema.TypeString,
													Optional: true,
												},
												"ip_addresses": {
													Type:     schema.TypeList,
													Optional: true,
													Elem: &schema.Schema{
														Type: schema.TypeString,
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
			// delete arguments for database instance
			"delete": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  true,
			},
			"remove": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"soft_remove": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"forced": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"delete_time_machine": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  true,
			},
			"delete_logical_cluster": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  true,
			},

			// Computed values
			"date_created": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"date_modified": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"tags": dataSourceEraDBInstanceTags(),
			"clone": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"database_name": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"type": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"database_cluster_type": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"dbserver_logical_cluster_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"time_machine_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"time_zone": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"info": dataSourceEraDatabaseInfo(),
			"metric": {
				Type:     schema.TypeMap,
				Computed: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"parent_database_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"lcm_config":   dataSourceEraLCMConfig(),
			"time_machine": dataSourceEraTimeMachine(),
			"dbserver_logical_cluster": {
				Type:     schema.TypeMap,
				Computed: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"database_nodes":   dataSourceEraDatabaseNodes(),
			"linked_databases": dataSourceEraLinkedDatabases(),
		},
	}
}

func createDatabaseInstance(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	conn := meta.(*conns.Client).Era

	// check for resource schema validation
	er := schemaValidation("ndb_provision_database", d)
	if er != nil {
		return diag.FromErr(er)
	}

	log.Println("Creating the request!!!")
	req, err := buildEraRequest(d)
	if err != nil {
		return diag.FromErr(err)
	}

	resp, err := conn.Service.ProvisionDatabase(ctx, req)
	if err != nil {
		return diag.Errorf("error while sending request...........:\n %s\n\n", err.Error())
	}
	d.SetId(resp.Entityid)

	// Get Operation ID from response of ProvisionDatabaseResponse and poll for the operation to get completed.
	opID := resp.Operationid
	if opID == "" {
		return diag.Errorf("error: operation ID is an empty string")
	}
	opReq := era.GetOperationRequest{
		OperationID: opID,
	}

	log.Printf("polling for operation with id: %s\n", opID)

	// Poll for operation here - Operation GET Call
	stateConf := &resource.StateChangeConf{
		Pending: []string{"PENDING"},
		Target:  []string{"COMPLETED", "FAILED"},
		Refresh: eraRefresh(ctx, conn, opReq),
		Timeout: d.Timeout(schema.TimeoutCreate),
		Delay:   eraDelay,
	}

	if _, errWaitTask := stateConf.WaitForStateContext(ctx); errWaitTask != nil {
		return diag.Errorf("error waiting for db Instance	 (%s) to create: %s", resp.Entityid, errWaitTask)
	}
	log.Printf("NDB database with %s id created successfully", d.Id())
	return readDatabaseInstance(ctx, d, meta)
}

func buildEraRequest(d *schema.ResourceData) (*era.ProvisionDatabaseRequest, error) {
	return &era.ProvisionDatabaseRequest{
		Databasetype:             utils.StringPtr(d.Get("databasetype").(string)),
		Name:                     utils.StringPtr(d.Get("name").(string)),
		Databasedescription:      optionalStringPtr(d.Get("description").(string)),
		Softwareprofileid:        utils.StringPtr(d.Get("softwareprofileid").(string)),
		Softwareprofileversionid: utils.StringPtr(d.Get("softwareprofileversionid").(string)),
		Computeprofileid:         utils.StringPtr(d.Get("computeprofileid").(string)),
		Networkprofileid:         utils.StringPtr(d.Get("networkprofileid").(string)),
		Dbparameterprofileid:     utils.StringPtr(d.Get("dbparameterprofileid").(string)),
		DatabaseServerID:         optionalStringPtr(d.Get("dbserverid").(string)),
		Timemachineinfo:          buildTimeMachineFromResourceData(d.Get("timemachineinfo").(*schema.Set)),
		Actionarguments:          expandActionArguments(d),
		Createdbserver:           d.Get("createdbserver").(bool),
		Nodecount:                utils.IntPtr(d.Get("nodecount").(int)),
		Nxclusterid:              utils.StringPtr(d.Get("nxclusterid").(string)),
		Sshpublickey:             optionalStringPtr(d.Get("sshpublickey").(string)),
		Clustered:                d.Get("clustered").(bool),
		Nodes:                    buildNodesFromResourceData(d.Get("nodes").(*schema.Set)),
		Autotunestagingdrive:     d.Get("autotunestagingdrive").(bool),
		VMPassword:               optionalStringPtr(d.Get("vm_password").(string)),
		Tags:                     expandTags(d.Get("tags").([]interface{})),
		MaintenanceTasks:         expandMaintenanceTasks(d.Get("maintenance_tasks").([]interface{})),
		ClusterInfo:              expandClusterInfo(d.Get("cluster_info").([]interface{})),
	}, nil
}

func readDatabaseInstance(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	c := m.(*conns.Client).Era
	if c == nil {
		return diag.Errorf("era is nil")
	}

	databaseInstanceID := ""
	if databaseInsID, ok := FromContext(ctx); ok {
		databaseInstanceID = databaseInsID
	} else {
		databaseInstanceID = d.Id()
	}

	resp, err := c.Service.GetDatabaseInstance(ctx, databaseInstanceID)
	if err != nil {
		return diag.FromErr(err)
	}

	if resp != nil {
		if err = d.Set("database_instance_id", databaseInstanceID); err != nil {
			return diag.FromErr(err)
		}

		if err = d.Set("description", resp.Description); err != nil {
			return diag.FromErr(err)
		}

		if err = d.Set("name", resp.Name); err != nil {
			return diag.FromErr(err)
		}

		props := []interface{}{}
		for _, prop := range resp.Properties {
			props = append(props, map[string]interface{}{
				"name":  prop.Name,
				"value": prop.Value,
			})
		}
		if err := d.Set("properties", props); err != nil {
			return diag.FromErr(err)
		}

		if err := d.Set("date_created", resp.Datecreated); err != nil {
			return diag.FromErr(err)
		}

		if err := d.Set("date_modified", resp.Datemodified); err != nil {
			return diag.FromErr(err)
		}

		if err := d.Set("tags", flattenDBTags(resp.Tags)); err != nil {
			return diag.FromErr(err)
		}

		if err := d.Set("clone", resp.Clone); err != nil {
			return diag.FromErr(err)
		}

		if err := d.Set("database_name", resp.Databasename); err != nil {
			return diag.FromErr(err)
		}

		if err := d.Set("type", resp.Type); err != nil {
			return diag.FromErr(err)
		}

		if err := d.Set("database_cluster_type", resp.Databaseclustertype); err != nil {
			return diag.FromErr(err)
		}

		if err := d.Set("status", resp.Status); err != nil {
			return diag.FromErr(err)
		}

		if err := d.Set("dbserver_logical_cluster_id", resp.Dbserverlogicalclusterid); err != nil {
			return diag.FromErr(err)
		}

		if err := d.Set("time_machine_id", resp.Timemachineid); err != nil {
			return diag.FromErr(err)
		}

		if err := d.Set("time_zone", resp.Timezone); err != nil {
			return diag.FromErr(err)
		}

		if err := d.Set("info", flattenDBInfo(resp.Info)); err != nil {
			return diag.FromErr(err)
		}

		if err := d.Set("metric", resp.Metric); err != nil {
			return diag.FromErr(err)
		}

		if err := d.Set("parent_database_id", resp.ParentDatabaseID); err != nil {
			return diag.FromErr(err)
		}

		if err := d.Set("lcm_config", flattenDBLcmConfig(resp.Lcmconfig)); err != nil {
			return diag.FromErr(err)
		}

		if err := d.Set("time_machine", flattenDBTimeMachine(resp.TimeMachine)); err != nil {
			return diag.FromErr(err)
		}

		if err := d.Set("dbserver_logical_cluster", resp.Dbserverlogicalcluster); err != nil {
			return diag.FromErr(err)
		}

		if err := d.Set("database_nodes", flattenDBNodes(resp.Databasenodes)); err != nil {
			return diag.FromErr(err)
		}

		if err := d.Set("linked_databases", flattenDBLinkedDbs(resp.Linkeddatabases)); err != nil {
			return diag.FromErr(err)
		}
	}
	return nil
}

func updateDatabaseInstance(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	c := m.(*conns.Client).Era
	if c == nil {
		return diag.Errorf("era is nil")
	}

	dbID := d.Id()
	name := d.Get("name").(string)
	description := d.Get("description").(string)

	tags := make([]*era.Tags, 0)
	if d.HasChange("tags") {
		tags = expandTags(d.Get("tags").([]interface{}))
	}

	updateReq := era.UpdateDatabaseRequest{
		Name:             name,
		Description:      description,
		Tags:             tags,
		Resetname:        true,
		Resetdescription: true,
		Resettags:        true,
	}

	res, err := c.Service.UpdateDatabase(ctx, &updateReq, dbID)
	if err != nil {
		return diag.FromErr(err)
	}

	if res != nil {
		if err = d.Set("description", res.Description); err != nil {
			return diag.FromErr(err)
		}

		if err = d.Set("name", res.Name); err != nil {
			return diag.FromErr(err)
		}
	}
	log.Printf("NDB database with %s id updated successfully", d.Id())
	return readDatabaseInstance(ctx, d, m)
}

func deleteDatabaseInstance(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	conn := m.(*conns.Client).Era
	if conn == nil {
		return diag.Errorf("era is nil")
	}

	dbID := d.Id()
	createdbserver := d.Get("createdbserver").(bool)
	deleteLogicalCluster := d.Get("delete_logical_cluster").(bool)

	// 1. Capture DPC and VM IDs live BEFORE starting deletion
	// This is a defensive measure: if NDB's standard cleanup removes the database object
	// but orphans the infrastructure nodes, we must already have the IDs to trigger a manual wipe.
	vmIDs, dbServerClusterID := captureDatabaseNodeIDs(ctx, d, conn)

	log.Printf("[INFO] NDB Cleanup: Cleanup plan for Database %s (DPC: %s, VMs: %v)", dbID, dbServerClusterID, vmIDs)

	// 2. Perform standard Database Deletion
	req := &era.DeleteDatabaseRequest{
		Delete:               d.Get("delete").(bool),
		Remove:               d.Get("remove").(bool),
		Softremove:           d.Get("soft_remove").(bool),
		Forced:               d.Get("forced").(bool),
		Deletetimemachine:    d.Get("delete_time_machine").(bool),
		Deletelogicalcluster: deleteLogicalCluster,
	}

	res, err := conn.Service.DeleteDatabase(ctx, req, dbID)
	if err != nil {
		return diag.FromErr(err)
	}

	// Use specific cleanup refresh that handles Status 17 (Warning) gracefully
	if err := waitForCleanupOperation(ctx, conn, res.Operationid, d.Timeout(schema.TimeoutDelete)); err != nil {
		return diag.FromErr(err)
	}
	log.Printf("NDB database with %s id is deleted successfully", dbID)

	// 3. Handle cleanup for orphaned VMs/DPCs (Workaround for NDB API limitation in HA)
	deleteFlag := d.Get("delete").(bool)
	if deleteFlag && createdbserver && deleteLogicalCluster {
		if err := cleanupOrphanedNodes(ctx, d, conn, dbServerClusterID, vmIDs); err != nil {
			return diag.FromErr(err)
		}
	}

	return nil
}

// captureDatabaseNodeIDs fetches VM and DPC IDs from the resource state and NDB API
func captureDatabaseNodeIDs(ctx context.Context, d *schema.ResourceData, conn *era.Client) ([]string, string) {
	var vmIDs []string
	var dbServerClusterID string

	if nodes, ok := d.Get("database_nodes").([]interface{}); ok {
		for _, node := range nodes {
			nodeMap, ok := node.(map[string]interface{})
			if !ok {
				continue
			}
			vmID, _ := nodeMap["dbserver_id"].(string)
			if vmID == "" {
				continue
			}
			vmIDs = append(vmIDs, vmID)

			// If DPC ID is not found yet, try fetching it live from the first VM
			if dbServerClusterID == "" {
				vmResp, err := conn.Service.ReadDBServerVM(ctx, vmID)
				if err != nil {
					log.Printf("[DEBUG] NDB Cleanup: Could not fetch VM details for %s: %s", vmID, err)
					continue
				}
				if vmResp != nil && vmResp.DbserverClusterID != nil {
					dbServerClusterID = *vmResp.DbserverClusterID
				}
			}
		}
	}
	return vmIDs, dbServerClusterID
}

// waitForCleanupOperation polls for an NDB operation to complete, treating Status 17 as success
func waitForCleanupOperation(ctx context.Context, conn *era.Client, opID string, timeout time.Duration) error {
	if opID == "" {
		return fmt.Errorf("operation ID is empty")
	}
	stateConf := &resource.StateChangeConf{
		Pending: []string{"PENDING"},
		Target:  []string{"COMPLETED", "FAILED"},
		Refresh: cleanupRefresh(ctx, conn, era.GetOperationRequest{OperationID: opID}),
		Timeout: timeout,
		Delay:   eraDelay,
	}
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}

// cleanupRefresh is a specific state refresher for deletion flows that treats Status 17 (Warning) as COMPLETED
func cleanupRefresh(ctx context.Context, conn *era.Client, opID era.GetOperationRequest) resource.StateRefreshFunc {
	return func() (interface{}, string, error) {
		opRes, err := conn.Service.GetOperation(opID)
		if err != nil {
			if retryableNDBPollError(err) {
				log.Printf("[WARN] NDB cleanup operation %s poll will retry: %s", opID.OperationID, err)
				return nil, "PENDING", nil
			}
			return nil, "FAILED", err
		}
		// Status 5: COMPLETED, Status 17: WARNING (treated as COMPLETED for cleanup)
		if *opRes.Status == "5" || *opRes.Status == "17" || *opRes.Status == "4" {
			if *opRes.Status == "5" || *opRes.Status == "17" {
				if *opRes.Status == "17" {
					log.Printf("[INFO] NDB Cleanup: Operation %s finished with warnings, proceeding with cleanup", opID.OperationID)
				}
				return opRes, "COMPLETED", nil
			}
			return opRes, "FAILED",
				fmt.Errorf("error_detail: %s, percentage_complete: %s", utils.StringValue(opRes.Message), utils.StringValue(opRes.Percentagecomplete))
		}
		return opRes, "PENDING", nil
	}
}

// cleanupOrphanedNodes handles explicit deletion of HA Clusters (DPCs) and remaining VMs
func cleanupOrphanedNodes(ctx context.Context, d *schema.ResourceData, conn *era.Client, dpcID string, vmIDs []string) error {
	// 1. Try HA DB Server Cluster (DPC) cleanup first
	if dpcID != "" {
		log.Printf("[INFO] NDB Cleanup: Triggering DPC cleanup for %s", dpcID)
		dpcReq := &era.DeleteDPCRequest{
			Delete: true,
			DBServers: era.DPCDBServersOptions{
				Delete:            true,
				DeleteVgs:         true,
				DeleteVmSnapshots: true,
			},
		}
		dpcRes, err := conn.Service.DeleteDBServerCluster(ctx, dpcReq, dpcID)
		if err != nil {
			return fmt.Errorf("DPC cleanup failed to trigger for %s: %s", dpcID, err)
		}
		if dpcRes != nil && dpcRes.Operationid != "" {
			if err := waitForCleanupOperation(ctx, conn, dpcRes.Operationid, d.Timeout(schema.TimeoutDelete)); err != nil {
				return fmt.Errorf("DPC %s cleanup operation failed: %s", dpcID, err)
			}
			log.Printf("[INFO] NDB Cleanup: DPC %s deleted successfully", dpcID)
			return nil // Success, individual VMs are gone too
		}
	}

	// 2. Fallback: individual VM cleanup for remaining nodes
	for _, vmID := range vmIDs {
		log.Printf("[INFO] NDB Cleanup: Triggering fallback VM cleanup for %s", vmID)
		vmReq := &era.DeleteDBServerVMRequest{
			Delete:            true,
			DeleteVgs:         true,
			DeleteVMSnapshots: true,
		}
		vmRes, err := conn.Service.DeleteDBServerVM(ctx, vmReq, vmID)
		if err != nil {
			return fmt.Errorf("VM %s cleanup failed to trigger: %s", vmID, err)
		}
		if vmRes != nil && vmRes.Operationid != "" {
			if err := waitForCleanupOperation(ctx, conn, vmRes.Operationid, d.Timeout(schema.TimeoutDelete)); err != nil {
				return fmt.Errorf("VM %s cleanup operation failed: %s", vmID, err)
			}
			log.Printf("[INFO] NDB Cleanup: VM cleanup successfully for %s", vmID)
		}
	}
	return nil
}

func optionalStringPtr(v string) *string {
	if len(v) == 0 {
		return nil
	}
	return utils.StringPtr(v)
}

func oracleInfoSchema() *schema.Schema {
	return &schema.Schema{
		Type:          schema.TypeList,
		Optional:      true,
		MaxItems:      1,
		ForceNew:      true,
		ConflictsWith: []string{"postgresql_info"},
		Description:   "Oracle provision arguments. single_instance, siha, and rac are supported.",
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"topology": {
					Type:         schema.TypeString,
					Optional:     true,
					Default:      "single_instance",
					ForceNew:     true,
					ValidateFunc: validation.StringInSlice([]string{"single_instance", "siha", "rac"}, false),
					Description:  "Oracle deployment shape. single_instance, siha, or rac. siha sets enable_ha. siha and rac require cluster_name and sys_asm_password. rac also requires scan_name, clustered, and nodes.",
				},
				"listener_port": {
					Type:        schema.TypeString,
					Required:    true,
					ForceNew:    true,
					Description: "Oracle listener port.",
				},
				"database_size": {
					Type:        schema.TypeString,
					Required:    true,
					ForceNew:    true,
					Description: "Initial database size in GB.",
				},
				"database_fra_size": {
					Type:        schema.TypeString,
					Required:    true,
					ForceNew:    true,
					Description: "Fast recovery area size in GB.",
				},
				"dbserver_name": {
					Type:        schema.TypeString,
					Optional:    true,
					ForceNew:    true,
					Description: "Database server name sent to NDB. Required for single_instance, siha, and rac. RAC node VM names are set on nodes.vmname.",
				},
				"cluster_name": {
					Type:        schema.TypeString,
					Optional:    true,
					ForceNew:    true,
					Description: "Database server cluster name. Required when topology is siha or rac.",
				},
				"sys_asm_password": {
					Type:        schema.TypeString,
					Optional:    true,
					ForceNew:    true,
					Sensitive:   true,
					Description: "ASM SYS password. Required when topology is siha or rac.",
				},
				"scan_name": {
					Type:        schema.TypeString,
					Optional:    true,
					ForceNew:    true,
					Description: "SCAN name. Required when topology is rac.",
				},
				"asm_driver": {
					Type:        schema.TypeString,
					Optional:    true,
					ForceNew:    true,
					Description: "ASM driver. Sent for rac. Defaults to None when unset.",
				},
				"global_database_name": {
					Type:        schema.TypeString,
					Required:    true,
					ForceNew:    true,
					Description: "Oracle global database name.",
				},
				"db_unique_name": {
					Type:        schema.TypeString,
					Required:    true,
					ForceNew:    true,
					Description: "Oracle DB_UNIQUE_NAME.",
				},
				"oracle_sid": {
					Type:        schema.TypeString,
					Required:    true,
					ForceNew:    true,
					Description: "Oracle SID.",
				},
				"sys_password": {
					Type:        schema.TypeString,
					Required:    true,
					ForceNew:    true,
					Sensitive:   true,
					Description: "Password for the SYS user.",
				},
				"system_password": {
					Type:        schema.TypeString,
					Required:    true,
					ForceNew:    true,
					Sensitive:   true,
					Description: "Password for the SYSTEM user.",
				},
				"db_character_set": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "AL32UTF8",
					ForceNew:    true,
					Description: "Database character set.",
				},
				"national_character_set": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "AL16UTF16",
					ForceNew:    true,
					Description: "National character set.",
				},
				"working_dir": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "/tmp",
					ForceNew:    true,
					Description: "Working directory used during provision.",
				},
				"pre_create_script": {
					Type:        schema.TypeString,
					Optional:    true,
					ForceNew:    true,
					Description: "OS command run before the database is created.",
				},
				"post_create_script": {
					Type:        schema.TypeString,
					Optional:    true,
					ForceNew:    true,
					Description: "OS command run after the database is created.",
				},
				"delete_logs_older_than": {
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "0",
					ForceNew:    true,
					Description: "Age, in days, after which logs are deleted. 0 keeps the NDB default.",
				},
				"enable_tde": {
					Type:        schema.TypeBool,
					Optional:    true,
					Default:     false,
					ForceNew:    true,
					Description: "Enable Transparent Data Encryption.",
				},
				"tde_encryption_passphrase": {
					Type:        schema.TypeString,
					Optional:    true,
					ForceNew:    true,
					Sensitive:   true,
					Description: "TDE encryption passphrase. Required when enable_tde is true.",
				},
				"enable_ha": {
					Type:        schema.TypeBool,
					Optional:    true,
					Default:     false,
					ForceNew:    true,
					Description: "Sent as enable_ha. topology = siha forces this to true.",
				},
				"enable_cdb": {
					Type:        schema.TypeBool,
					Optional:    true,
					Default:     false,
					ForceNew:    true,
					Description: "Create the database as a container database.",
				},
				"pdb_name": {
					Type:        schema.TypeString,
					Optional:    true,
					ForceNew:    true,
					Description: "Pluggable database name. Required when enable_cdb is true.",
				},
				"auto_tune_staging_drive": {
					Type:        schema.TypeBool,
					Optional:    true,
					Default:     true,
					ForceNew:    true,
					Description: "Auto-tune the staging drive. Also sent as a top-level autoTuneStagingDrive value via autotunestagingdrive.",
				},
				"ensure_vm_host_distribution": {
					Type:        schema.TypeBool,
					Optional:    true,
					Default:     false,
					ForceNew:    true,
					Description: "Place database server VMs on different hosts.",
				},
			},
		},
	}
}

func appendOracleActionArguments(d *schema.ResourceData, args []*era.Actionarguments) []*era.Actionarguments {
	oracle, ok := d.GetOk("oracle_info")
	if !ok || len(oracle.([]interface{})) == 0 {
		return args
	}
	val := oracle.([]interface{})[0].(map[string]interface{})
	topology, _ := val["topology"].(string)
	if topology == "" {
		topology = "single_instance"
	}
	// siha forces enable_ha. The RAC capture sends enable_ha false.
	enableHA := topology == "siha" || (topology != "rac" && val["enable_ha"] == true)

	// Order matches the NDB single-instance provision body. False booleans are sent.
	// Conditional arguments are inserted only when set, so the default body stays the same.
	// asm_driver is inserted for RAC, after database_fra_size, where the RAC capture places it.
	args = append(args,
		&era.Actionarguments{Name: "listener_port", Value: val["listener_port"]},
		&era.Actionarguments{Name: "database_size", Value: val["database_size"]},
		&era.Actionarguments{Name: "enable_tde", Value: val["enable_tde"]},
	)
	if phrase, _ := val["tde_encryption_passphrase"].(string); phrase != "" {
		args = append(args, &era.Actionarguments{Name: "tde_encryption_passphrase", Value: phrase})
	}
	args = append(args,
		&era.Actionarguments{Name: "db_character_set", Value: val["db_character_set"]},
		&era.Actionarguments{Name: "national_character_set", Value: val["national_character_set"]},
	)
	if preScript, _ := val["pre_create_script"].(string); preScript != "" {
		args = append(args, &era.Actionarguments{Name: "pre_create_script", Value: preScript})
	}
	if postScript, _ := val["post_create_script"].(string); postScript != "" {
		args = append(args, &era.Actionarguments{Name: "post_create_script", Value: postScript})
	}
	args = append(args,
		&era.Actionarguments{Name: "working_dir", Value: val["working_dir"]},
		&era.Actionarguments{Name: "enable_ha", Value: enableHA},
		&era.Actionarguments{Name: "auto_tune_staging_drive", Value: val["auto_tune_staging_drive"]},
		&era.Actionarguments{Name: "enable_cdb", Value: val["enable_cdb"]},
	)
	if pdbName, _ := val["pdb_name"].(string); pdbName != "" {
		args = append(args, &era.Actionarguments{Name: "pdb_name", Value: pdbName})
	}
	args = append(args, &era.Actionarguments{Name: "database_fra_size", Value: val["database_fra_size"]})
	if topology == "rac" {
		driver, _ := val["asm_driver"].(string)
		if driver == "" {
			driver = "None"
		}
		args = append(args, &era.Actionarguments{Name: "asm_driver", Value: driver})
	}
	args = append(args,
		&era.Actionarguments{Name: "delete_logs_older_than", Value: val["delete_logs_older_than"]},
		&era.Actionarguments{Name: "ensure_vm_host_distribution", Value: val["ensure_vm_host_distribution"]},
	)
	if topology == "rac" {
		return appendRACActionArguments(args, val)
	}
	if name, _ := val["dbserver_name"].(string); name != "" {
		args = append(args, &era.Actionarguments{Name: "dbserver_name", Value: name})
	}
	if clusterName, _ := val["cluster_name"].(string); clusterName != "" {
		args = append(args, &era.Actionarguments{Name: "cluster_name", Value: clusterName})
	}
	args = append(args,
		&era.Actionarguments{Name: "global_database_name", Value: val["global_database_name"]},
		&era.Actionarguments{Name: "db_unique_name", Value: val["db_unique_name"]},
		&era.Actionarguments{Name: "oracle_sid", Value: val["oracle_sid"]},
		&era.Actionarguments{Name: "sys_password", Value: val["sys_password"]},
		&era.Actionarguments{Name: "system_password", Value: val["system_password"]},
	)
	if asmPassword, _ := val["sys_asm_password"].(string); asmPassword != "" {
		args = append(args, &era.Actionarguments{Name: "sys_asm_password", Value: asmPassword})
	}
	return args
}

// appendRACActionArguments follows the captured RAC provision order:
// cluster_name, dbserver_name, sys_asm_password, scan_name, then the database identity arguments.
func appendRACActionArguments(args []*era.Actionarguments, val map[string]interface{}) []*era.Actionarguments {
	if clusterName, _ := val["cluster_name"].(string); clusterName != "" {
		args = append(args, &era.Actionarguments{Name: "cluster_name", Value: clusterName})
	}
	if name, _ := val["dbserver_name"].(string); name != "" {
		args = append(args, &era.Actionarguments{Name: "dbserver_name", Value: name})
	}
	if asmPassword, _ := val["sys_asm_password"].(string); asmPassword != "" {
		args = append(args, &era.Actionarguments{Name: "sys_asm_password", Value: asmPassword})
	}
	if scanName, _ := val["scan_name"].(string); scanName != "" {
		args = append(args, &era.Actionarguments{Name: "scan_name", Value: scanName})
	}
	return append(args,
		&era.Actionarguments{Name: "global_database_name", Value: val["global_database_name"]},
		&era.Actionarguments{Name: "db_unique_name", Value: val["db_unique_name"]},
		&era.Actionarguments{Name: "oracle_sid", Value: val["oracle_sid"]},
		&era.Actionarguments{Name: "sys_password", Value: val["sys_password"]},
		&era.Actionarguments{Name: "system_password", Value: val["system_password"]},
	)
}

func expandActionArguments(d *schema.ResourceData) []*era.Actionarguments {
	args := []*era.Actionarguments{}
	args = appendOracleActionArguments(d, args)
	if post, ok := d.GetOk("postgresql_info"); ok && (len(post.([]interface{}))) > 0 {
		brr := post.([]interface{})

		for _, arg := range brr {
			val := arg.(map[string]interface{})
			if plist, pok := val["listener_port"]; pok && len(plist.(string)) > 0 {
				args = append(args, &era.Actionarguments{
					Name:  "listener_port",
					Value: plist,
				})
			}
			if dbSize, pok := val["database_size"]; pok && len(dbSize.(string)) > 0 {
				args = append(args, &era.Actionarguments{
					Name:  "database_size",
					Value: dbSize,
				})
			}
			if dbPass, pok := val["db_password"]; pok && len(dbPass.(string)) > 0 {
				args = append(args, &era.Actionarguments{
					Name:  "db_password",
					Value: dbPass,
				})
			}
			if dbName, pok := val["database_names"]; pok && len(dbName.(string)) > 0 {
				args = append(args, &era.Actionarguments{
					Name:  "database_names",
					Value: dbName,
				})
			}
			if autoTune, pok := val["auto_tune_staging_drive"]; pok && autoTune.(bool) {
				args = append(args, &era.Actionarguments{
					Name:  "auto_tune_staging_drive",
					Value: autoTune,
				})
			}
			if allocatePG, pok := val["allocate_pg_hugepage"]; pok {
				args = append(args, &era.Actionarguments{
					Name:  "allocate_pg_hugepage",
					Value: allocatePG,
				})
			}
			if authMethod, pok := val["auth_method"]; pok && len(authMethod.(string)) > 0 {
				args = append(args, &era.Actionarguments{
					Name:  "auth_method",
					Value: authMethod,
				})
			}
			if clsDB, clok := val["cluster_database"]; clok {
				args = append(args, &era.Actionarguments{
					Name:  "cluster_database",
					Value: clsDB,
				})
			}
			if preScript, clok := val["pre_create_script"]; clok && len(preScript.(string)) > 0 {
				args = append(args, &era.Actionarguments{
					Name:  "pre_create_script",
					Value: preScript,
				})
			}
			if postScript, clok := val["post_create_script"]; clok && len(postScript.(string)) > 0 {
				args = append(args, &era.Actionarguments{
					Name:  "post_create_script",
					Value: postScript,
				})
			}

			if ha, ok := val["ha_instance"]; ok && len(ha.([]interface{})) > 0 {
				haList := ha.([]interface{})

				for _, v := range haList {
					val := v.(map[string]interface{})

					if haProxy, pok := val["proxy_read_port"]; pok && len(haProxy.(string)) > 0 {
						args = append(args, &era.Actionarguments{
							Name:  "proxy_read_port",
							Value: haProxy,
						})
					}

					if proxyWrite, pok := val["proxy_write_port"]; pok && len(proxyWrite.(string)) > 0 {
						args = append(args, &era.Actionarguments{
							Name:  "proxy_write_port",
							Value: proxyWrite,
						})
					}

					if backupPolicy, pok := val["backup_policy"]; pok && len(backupPolicy.(string)) > 0 {
						args = append(args, &era.Actionarguments{
							Name:  "backup_policy",
							Value: backupPolicy,
						})
					}

					if clsName, pok := val["cluster_name"]; pok && len(clsName.(string)) > 0 {
						args = append(args, &era.Actionarguments{
							Name:  "cluster_name",
							Value: clsName,
						})
					}

					if clsDesc, pok := val["cluster_description"]; pok && len(clsDesc.(string)) > 0 {
						args = append(args, &era.Actionarguments{
							Name:  "cluster_description",
							Value: clsDesc,
						})
					}

					if patroniClsName, pok := val["patroni_cluster_name"]; pok && len(patroniClsName.(string)) > 0 {
						args = append(args, &era.Actionarguments{
							Name:  "patroni_cluster_name",
							Value: patroniClsName,
						})
					}

					if nodeType, pok := val["node_type"]; pok && len(nodeType.(string)) > 0 {
						args = append(args, &era.Actionarguments{
							Name:  "node_type",
							Value: nodeType,
						})
					}

					if proVIP, pok := val["provision_virtual_ip"]; pok && proVIP.(bool) {
						args = append(args, &era.Actionarguments{
							Name:  "provision_virtual_ip",
							Value: proVIP,
						})
					}

					if deployHaproxy, pok := val["deploy_haproxy"]; pok && deployHaproxy.(bool) {
						args = append(args, &era.Actionarguments{
							Name:  "deploy_haproxy",
							Value: deployHaproxy,
						})
					}

					if enableSyncMode, pok := val["enable_synchronous_mode"]; pok && (enableSyncMode.(bool)) {
						args = append(args, &era.Actionarguments{
							Name:  "enable_synchronous_mode",
							Value: enableSyncMode,
						})
					}

					if failoverMode, pok := val["failover_mode"]; pok && len(failoverMode.(string)) > 0 {
						args = append(args, &era.Actionarguments{
							Name:  "failover_mode",
							Value: failoverMode,
						})
					}

					if walExp, pok := val["archive_wal_expire_days"]; pok {
						args = append(args, &era.Actionarguments{
							Name:  "archive_wal_expire_days",
							Value: walExp,
						})
					}

					if enablePeerAuth, pok := val["enable_peer_auth"]; pok && enablePeerAuth.(bool) {
						args = append(args, &era.Actionarguments{
							Name:  "enable_peer_auth",
							Value: enablePeerAuth,
						})
					}
				}
			}
		}
	}
	resp := buildActionArgumentsFromResourceData(d.Get("actionarguments").(*schema.Set), args)

	return resp
}

func eraRefresh(ctx context.Context, conn *era.Client, opID era.GetOperationRequest) resource.StateRefreshFunc {
	return func() (interface{}, string, error) {
		opRes, err := conn.Service.GetOperation(opID)
		if err != nil {
			if retryableNDBPollError(err) {
				log.Printf("[WARN] NDB operation %s poll will retry: %s", opID.OperationID, err)
				return nil, "PENDING", nil
			}
			return nil, "FAILED", err
		}
		// Status 5 is success. Status 17 is success with a warning, such as RAC VMs placed on one host.
		if *opRes.Status == "5" || *opRes.Status == "17" {
			if *opRes.Status == "17" {
				log.Printf("[WARN] NDB operation %s completed with warning: %s", opID.OperationID, utils.StringValue(opRes.Message))
			}
			return opRes, "COMPLETED", nil
		}
		if *opRes.Status == "4" {
			return opRes, "FAILED",
				fmt.Errorf("error_detail: %s, percentage_complete: %s", utils.StringValue(opRes.Message), utils.StringValue(opRes.Percentagecomplete))
		}
		return opRes, "PENDING", nil
	}
}

func retryableNDBPollError(err error) bool {
	var netErr net.Error
	if errors.As(err, &netErr) {
		return true
	}
	var urlErr *url.Error
	return errors.As(err, &urlErr)
}

func expandTags(pr []interface{}) []*era.Tags {
	if len(pr) > 0 {
		tags := make([]*era.Tags, 0)

		for _, v := range pr {
			tag := &era.Tags{}
			val := v.(map[string]interface{})

			if tagName, ok := val["tag_name"]; ok {
				tag.TagName = tagName.(string)
			}

			if tagID, ok := val["tag_id"]; ok {
				tag.TagID = tagID.(string)
			}

			if tagVal, ok := val["value"]; ok {
				tag.Value = tagVal.(string)
			}
			tags = append(tags, tag)
		}
		return tags
	}
	return nil
}

func expandMaintenanceTasks(pr []interface{}) *era.MaintenanceTasks {
	if len(pr) > 0 {
		maintenanceTask := &era.MaintenanceTasks{}
		val := pr[0].(map[string]interface{})

		if windowID, ok := val["maintenance_window_id"]; ok {
			maintenanceTask.MaintenanceWindowID = utils.StringPtr(windowID.(string))
		}

		if task, ok := val["tasks"]; ok {
			taskList := make([]*era.Tasks, 0)
			tasks := task.([]interface{})

			for _, v := range tasks {
				out := &era.Tasks{}
				value := v.(map[string]interface{})

				if taskType, ok := value["task_type"]; ok {
					out.TaskType = utils.StringPtr(taskType.(string))
				}

				payload := &era.Payload{}
				prepostCommand := &era.PrePostCommand{}
				if preCommand, ok := value["pre_command"]; ok {
					prepostCommand.PreCommand = utils.StringPtr(preCommand.(string))
				}
				if postCommand, ok := value["post_command"]; ok {
					prepostCommand.PostCommand = utils.StringPtr(postCommand.(string))
				}

				payload.PrePostCommand = prepostCommand
				out.Payload = payload

				taskList = append(taskList, out)
			}
			maintenanceTask.Tasks = taskList
		}
		return maintenanceTask
	}
	return nil
}

func expandClusterInfo(pr []interface{}) *era.ClusterInfo {
	if len(pr) > 0 {
		clsInfos := &era.ClusterInfo{}
		val := pr[0].(map[string]interface{})

		if clsip, ok := val["cluster_ip_infos"]; ok {
			clsInfos.ClusterIPInfos = expandClusterIPInfos(clsip.([]interface{}))
		}
		return clsInfos
	}
	return nil
}

func expandClusterIPInfos(pr []interface{}) []*era.ClusterIPInfos {
	if len(pr) > 0 {
		ipinfos := make([]*era.ClusterIPInfos, 0)

		for _, v := range pr {
			val := v.(map[string]interface{})
			info := &era.ClusterIPInfos{}

			if clsid, ok := val["nx_cluster_id"]; ok {
				info.NxClusterID = utils.StringPtr(clsid.(string))
			}

			if ips, ok := val["ip_infos"]; ok {
				info.IPInfos = expandIPInfos(ips.([]interface{}))
			}
			ipinfos = append(ipinfos, info)
		}
		return ipinfos
	}
	return nil
}
