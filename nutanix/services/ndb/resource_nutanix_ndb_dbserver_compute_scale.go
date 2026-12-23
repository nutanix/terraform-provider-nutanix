package ndb

import (
	"context"
	"fmt"
	"log"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	conns "github.com/terraform-providers/terraform-provider-nutanix/nutanix"
	era "github.com/terraform-providers/terraform-provider-nutanix/nutanix/sdks/v3/era"
)

// ResourceNutanixNDBDBServerComputeScale defines the Terraform resource for vertical compute scaling of NDB DB server VMs.
// The resource ID is the DB server UUID, so the same VM can be scaled again by changing the compute profile.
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
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ExactlyOneOf: []string{"compute_profile_id", "compute_profile_name"},
				Description:  "The ID of the target compute profile for scaling. Changing this scales the same VM again.",
			},
			"compute_profile_name": {
				Type:         schema.TypeString,
				Optional:     true,
				ExactlyOneOf: []string{"compute_profile_id", "compute_profile_name"},
				Description:  "The name of an existing compute profile in NDB. Changing this scales the same VM again.",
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

	computeProfileID, err := resolveComputeProfileID(ctx, d, meta)
	if err != nil {
		return diag.FromErr(err)
	}
	return scaleDBServerCompute(ctx, d, meta, computeProfileID, schema.TimeoutCreate)
}

func resourceNutanixNDBDBServerComputeScaleUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	if !d.HasChanges("compute_profile_id", "compute_profile_name") {
		return resourceNutanixNDBDBServerComputeScaleRead(ctx, d, meta)
	}

	computeProfileID, err := resolveComputeProfileID(ctx, d, meta)
	if err != nil {
		return diag.FromErr(err)
	}

	// Switching between compute_profile_id and compute_profile_name for the profile
	// already applied must not submit another scale operation.
	if oldID, _ := d.GetChange("compute_profile_id"); oldID.(string) == computeProfileID {
		if err := d.Set("compute_profile_id", computeProfileID); err != nil {
			return diag.FromErr(err)
		}
		return resourceNutanixNDBDBServerComputeScaleRead(ctx, d, meta)
	}
	return scaleDBServerCompute(ctx, d, meta, computeProfileID, schema.TimeoutUpdate)
}

// resolveComputeProfileID returns compute_profile_id, or the ID of the profile named by compute_profile_name.
func resolveComputeProfileID(ctx context.Context, d *schema.ResourceData, meta interface{}) (string, error) {
	name, ok := d.GetOk("compute_profile_name")
	if !ok {
		return d.Get("compute_profile_id").(string), nil
	}
	return getComputeProfileIDByName(ctx, meta.(*conns.Client).Era, name.(string))
}

// scaleDBServerCompute submits the scale request and waits until the NDB operation completes or fails.
func scaleDBServerCompute(ctx context.Context, d *schema.ResourceData, meta interface{}, computeProfileID string, timeout string) diag.Diagnostics {
	conn := meta.(*conns.Client).Era

	dbServerID := d.Id()
	if err := d.Set("compute_profile_id", computeProfileID); err != nil {
		return diag.FromErr(err)
	}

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

func getComputeProfileIDByName(ctx context.Context, conn *era.Client, name string) (string, error) {
	profiles, err := conn.Service.ListProfiles(ctx, "", "Compute")
	if err != nil {
		return "", err
	}
	if profiles != nil {
		for _, p := range *profiles {
			if p.Name != nil && *p.Name == name && p.ID != nil {
				return *p.ID, nil
			}
		}
	}
	return "", fmt.Errorf("compute profile %q not found in NDB", name)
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
