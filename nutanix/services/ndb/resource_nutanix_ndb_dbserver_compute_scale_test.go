package ndb_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	acc "github.com/terraform-providers/terraform-provider-nutanix/nutanix/acctest"
)

const resourceNameComputeScale = "nutanix_ndb_dbserver_compute_scale.acctest-managed"

func TestAccEra_DBServerComputeScaleBasic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccEraPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccEraDBServerComputeScaleConfig(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceNameComputeScale, "dbserver_id"),
					resource.TestCheckResourceAttrSet(resourceNameComputeScale, "compute_profile_id"),
					resource.TestCheckResourceAttrSet(resourceNameComputeScale, "operation_id"),
				),
			},
		},
	})
}

func testAccEraDBServerComputeScaleConfig() string {
	return `
		data "nutanix_ndb_dbservers" "all" {}

		data "nutanix_ndb_profiles" "compute" {
			profile_type = "Compute"
		}

		locals {
			# Pick the first available DB server
			target_dbserver = data.nutanix_ndb_dbservers.all.dbservers.0.id
			
			# Pick a compute profile that is NOT the current one if possible, 
			# or just pick the first one for a basic test trigger.
			target_profile = data.nutanix_ndb_profiles.compute.profiles.0.id
		}

		resource "nutanix_ndb_dbserver_compute_scale" "acctest-managed" {
			dbserver_id        = local.target_dbserver
			compute_profile_id = local.target_profile
	  	}
	`
}
