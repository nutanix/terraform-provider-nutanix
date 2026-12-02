package ndb

import (
	"context"
	"log"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	conns "github.com/terraform-providers/terraform-provider-nutanix/nutanix"
	era "github.com/terraform-providers/terraform-provider-nutanix/nutanix/sdks/v3/era"
)

// ResourceNutanixNDBDBServerComputeScale defines the Terraform resource for vertical compute scaling of NDB DB server VMs
func ResourceNutanixNDBDBServerComputeScale() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceNutanixNDBDBServerComputeScaleCreate,
		ReadContext:   resourceNutanixNDBDBServerComputeScaleRead,
		DeleteContext: resourceNutanixNDBDBServerComputeScaleDelete,
		Schema: map[string]*schema.Schema{
			"dbserver_id": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "The UUID of the DB server VM to scale",
			},
			"compute_profile_id": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "The ID of the target compute profile for scaling",
			},
			"operation_id": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The ID of the asynchronous operation triggered by the scale action",
			},
		},
	}
}

// resourceNutanixNDBDBServerComputeScaleCreate triggers the vertical compute scaling operation via the NDB API
func resourceNutanixNDBDBServerComputeScaleCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	conn := meta.(*conns.Client).Era

	dbServerID := d.Get("dbserver_id").(string)
	computeProfileID := d.Get("compute_profile_id").(string)

	// Build the request payload using our new professional struct
	req := &era.ScaleDBServerRequest{
		TargetComputeProfileID: computeProfileID,
	}

	// Call the new ScaleDBServer method in the SDK
	resp, err := conn.Service.ScaleDBServer(ctx, dbServerID, req)
	if err != nil {
		return diag.FromErr(err)
	}

	if resp.Operationid == "" {
		return diag.Errorf("error: operation ID is an empty string from scale response")
	}

	// Poll for operation completion using the standard NDB polling logic
	opReq := era.GetOperationRequest{
		OperationID: resp.Operationid,
	}

	log.Printf("[INFO] Polling for compute scale operation with id: %s\n", resp.Operationid)

	stateConf := &resource.StateChangeConf{
		Pending: []string{"PENDING"},
		Target:  []string{"COMPLETED", "FAILED"},
		Refresh: eraRefresh(ctx, conn, opReq),
		Timeout: d.Timeout(schema.TimeoutCreate),
		Delay:   eraDelay,
	}

	if _, errWaitTask := stateConf.WaitForStateContext(ctx); errWaitTask != nil {
		return diag.Errorf("error waiting for db server VM (%s) to scale: %s", dbServerID, errWaitTask)
	}

	// Set a composite ID: dbserver_id/operation_id to ensure uniqueness and auditability
	d.SetId(dbServerID + "/" + resp.Operationid)
	d.Set("operation_id", resp.Operationid)

	log.Printf("[INFO] NDB DB server VM with %s id scaled successfully", dbServerID)
	return resourceNutanixNDBDBServerComputeScaleRead(ctx, d, meta)
}

// resourceNutanixNDBDBServerComputeScaleRead ensures the local state matches the remote resource
func resourceNutanixNDBDBServerComputeScaleRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	conn := meta.(*conns.Client).Era
	
	// Split the composite ID to get the original dbserver_id
	idParts := strings.Split(d.Id(), "/")
	dbServerID := idParts[0]

	// Fetch current VM details from NDB API
	resp, err := conn.Service.ReadDBServerVM(ctx, dbServerID)
	if err != nil {
		return diag.FromErr(err)
	}

	if resp != nil {
		d.Set("dbserver_id", dbServerID)
		
		// DRIFT DETECTION: Update the state with the ACTUAL profile ID currently on the VM.
		// If NDB returns a different ID, Terraform will detect a "drift" on the next plan.
		if resp.ComputeProfileID != nil {
			d.Set("compute_profile_id", *resp.ComputeProfileID)
		}
	}

	return nil
}

// resourceNutanixNDBDBServerComputeScaleDelete is a no-op as the scaling action is permanent until reversed by another scale
func resourceNutanixNDBDBServerComputeScaleDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	d.SetId("")
	return nil
}
