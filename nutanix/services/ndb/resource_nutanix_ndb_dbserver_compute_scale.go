package ndb

import (
	"context"
	"log"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	conns "github.com/terraform-providers/terraform-provider-nutanix/nutanix"
	era "github.com/terraform-providers/terraform-provider-nutanix/nutanix/sdks/v3/era"
)

// ResourceNutanixNDBDBServerComputeScale defines the Terraform resource for vertical compute scaling of NDB DB server VMs.
// The resource ID is the DB server UUID, so the same VM can be scaled again by changing compute_profile_id.
func ResourceNutanixNDBDBServerComputeScale() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceNutanixNDBDBServerComputeScaleCreate,
		ReadContext:   resourceNutanixNDBDBServerComputeScaleRead,
		UpdateContext: resourceNutanixNDBDBServerComputeScaleUpdate,
		DeleteContext: resourceNutanixNDBDBServerComputeScaleDelete,
		Timeouts: &schema.ResourceTimeout{
			// Same ceiling as database provision. Create and Update poll the NDB
			// operation until it completes or fails; this is only the max wait.
			Create: schema.DefaultTimeout(EraProvisionTimeout),
			Update: schema.DefaultTimeout(EraProvisionTimeout),
		},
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
				Description: "The ID of the target compute profile for scaling. Changing this scales the same VM again.",
			},
			"operation_id": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The ID of the latest scale operation",
			},
		},
	}
}

func resourceNutanixNDBDBServerComputeScaleCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	dbServerID := d.Get("dbserver_id").(string)
	d.SetId(dbServerID)
	return scaleDBServerCompute(ctx, d, meta, schema.TimeoutCreate)
}

func resourceNutanixNDBDBServerComputeScaleUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	if !d.HasChange("compute_profile_id") {
		return resourceNutanixNDBDBServerComputeScaleRead(ctx, d, meta)
	}
	return scaleDBServerCompute(ctx, d, meta, schema.TimeoutUpdate)
}

// scaleDBServerCompute submits the scale request and waits until the NDB operation completes or fails.
func scaleDBServerCompute(ctx context.Context, d *schema.ResourceData, meta interface{}, timeout string) diag.Diagnostics {
	conn := meta.(*conns.Client).Era

	dbServerID := d.Id()
	computeProfileID := d.Get("compute_profile_id").(string)

	req := &era.ScaleDBServerRequest{
		TargetComputeProfileID: computeProfileID,
	}

	resp, err := conn.Service.ScaleDBServer(ctx, dbServerID, req)
	if err != nil {
		return diag.FromErr(err)
	}

	if resp.Operationid == "" {
		return diag.Errorf("error: operation ID is an empty string from scale response")
	}
	if err := d.Set("operation_id", resp.Operationid); err != nil {
		return diag.FromErr(err)
	}

	opReq := era.GetOperationRequest{
		OperationID: resp.Operationid,
	}

	log.Printf("[INFO] Polling for compute scale operation with id: %s\n", resp.Operationid)

	// Same poll as database creation: eraRefresh returns PENDING until NDB reports completed or failed.
	stateConf := &resource.StateChangeConf{
		Pending: []string{"PENDING"},
		Target:  []string{"COMPLETED", "FAILED"},
		Refresh: eraRefresh(ctx, conn, opReq),
		Timeout: d.Timeout(timeout),
		Delay:   eraDelay,
	}

	if _, errWaitTask := stateConf.WaitForStateContext(ctx); errWaitTask != nil {
		return diag.Errorf("error waiting for db server VM (%s) to scale: %s", dbServerID, errWaitTask)
	}

	log.Printf("[INFO] NDB DB server VM with %s id scaled successfully", dbServerID)
	return resourceNutanixNDBDBServerComputeScaleRead(ctx, d, meta)
}

func resourceNutanixNDBDBServerComputeScaleRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	conn := meta.(*conns.Client).Era

	resp, err := conn.Service.ReadDBServerVM(ctx, d.Id())
	if err != nil {
		return diag.FromErr(err)
	}

	if resp.ID != nil {
		if err := d.Set("dbserver_id", *resp.ID); err != nil {
			return diag.FromErr(err)
		}
	}

	for _, prop := range resp.Properties {
		if prop != nil && prop.Name == "compute_profile_id" && prop.Value != "" {
			if err := d.Set("compute_profile_id", prop.Value); err != nil {
				return diag.FromErr(err)
			}
			break
		}
	}

	return nil
}

// Delete removes the resource from state only. It does not change the VM size.
func resourceNutanixNDBDBServerComputeScaleDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	d.SetId("")
	return nil
}
