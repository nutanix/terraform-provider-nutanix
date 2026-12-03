package vmmv2_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	acc "github.com/terraform-providers/terraform-provider-nutanix/nutanix/acctest"
)

const resourceNameVMFromTemplate = "nutanix_virtual_machine_v2.from_template"

// deploy a VM from a template, then update it in place
func TestAccV2NutanixVmsResource_CreateFromTemplate(t *testing.T) {
	r := acctest.RandInt()
	sourceName := fmt.Sprintf("tf-test-vm-template-source-%d", r)
	templateName := fmt.Sprintf("tf-test-template-%d", r)
	name := fmt.Sprintf("tf-test-vm-from-template-%d", r)

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckNutanixVmsResourceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testVMFromTemplateV2Config(sourceName, templateName, name, 2),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceNameVMFromTemplate, "ext_id"),
					resource.TestCheckResourceAttrPair(resourceNameVMFromTemplate, "create_from.0.template_reference.0.ext_id", "nutanix_template_v2.test", "id"),
					resource.TestCheckResourceAttr(resourceNameVMFromTemplate, "name", name),
					resource.TestCheckResourceAttr(resourceNameVMFromTemplate, "num_sockets", "2"),
					resource.TestCheckResourceAttr(resourceNameVMFromTemplate, "memory_size_bytes", "4294967296"),
					resource.TestCheckResourceAttr(resourceNameVMFromTemplate, "power_state", "OFF"),
					// disk inherited from the template
					resource.TestCheckResourceAttr(resourceNameVMFromTemplate, "disks.#", "1"),
				),
			},
			{
				// the inherited disk must not be planned for removal
				Config:   testVMFromTemplateV2Config(sourceName, templateName, name, 2),
				PlanOnly: true,
			},
			{
				Config: testVMFromTemplateV2Config(sourceName, templateName, name, 4),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceNameVMFromTemplate, "num_sockets", "4"),
					resource.TestCheckResourceAttr(resourceNameVMFromTemplate, "disks.#", "1"),
				),
			},
		},
	})
}

func testVMFromTemplateV2Config(sourceName, templateName, name string, numSockets int) string {
	return fmt.Sprintf(`
		data "nutanix_clusters_v2" "clusters" {}

		locals {
			cluster0 = [
				for cluster in data.nutanix_clusters_v2.clusters.cluster_entities :
				cluster.ext_id if cluster.config[0].cluster_function[0] != "PRISM_CENTRAL"
			][0]
		}

		resource "nutanix_virtual_machine_v2" "source" {
			name                 = "%[1]s"
			num_cores_per_socket = 1
			num_sockets          = 1
			power_state          = "OFF"
			cluster {
				ext_id = local.cluster0
			}
			disks {
				disk_address {
					bus_type = "SCSI"
					index    = 0
				}
				backing_info {
					vm_disk {
						disk_size_bytes = 1024 * 1024 * 1024
					}
				}
			}
		}

		resource "nutanix_template_v2" "test" {
			template_name        = "%[2]s"
			template_description = "template for the VM from template test"
			template_version_spec {
				version_source {
					template_vm_reference {
						ext_id = nutanix_virtual_machine_v2.source.id
					}
				}
			}
			lifecycle {
				ignore_changes = [
					template_version_spec.0.version_name,
					template_version_spec.0.version_description,
					template_version_spec.0.version_source
				]
			}
		}

		resource "nutanix_virtual_machine_v2" "from_template" {
			name                 = "%[3]s"
			num_cores_per_socket = 1
			num_sockets          = %[4]d
			memory_size_bytes    = 4 * 1024 * 1024 * 1024
			power_state          = "OFF"
			cluster {
				ext_id = local.cluster0
			}
			create_from {
				template_reference {
					ext_id = nutanix_template_v2.test.id
				}
			}
		}
`, sourceName, templateName, name, numSockets)
}

const resourceNameVMFromVM = "nutanix_virtual_machine_v2.clone"

// clone a VM, then update the clone in place
func TestAccV2NutanixVmsResource_CreateFromVM(t *testing.T) {
	r := acctest.RandInt()
	sourceName := fmt.Sprintf("tf-test-vm-clone-source-%d", r)
	name := fmt.Sprintf("tf-test-vm-clone-%d", r)

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acc.TestAccPreCheck(t) },
		Providers:    acc.TestAccProviders,
		CheckDestroy: testAccCheckNutanixVmsResourceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testVMFromVMV2Config(sourceName, name, 2),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceNameVMFromVM, "ext_id"),
					resource.TestCheckResourceAttrPair(resourceNameVMFromVM, "create_from.0.vm_reference.0.ext_id", "nutanix_virtual_machine_v2.source", "id"),
					resource.TestCheckResourceAttrPair(resourceNameVMFromVM, "source.0.ext_id", "nutanix_virtual_machine_v2.source", "id"),
					resource.TestCheckResourceAttr(resourceNameVMFromVM, "name", name),
					resource.TestCheckResourceAttr(resourceNameVMFromVM, "num_sockets", "2"),
					resource.TestCheckResourceAttr(resourceNameVMFromVM, "power_state", "OFF"),
					// disk inherited from the source VM
					resource.TestCheckResourceAttr(resourceNameVMFromVM, "disks.#", "1"),
				),
			},
			{
				// the inherited disk must not be planned for removal
				Config:   testVMFromVMV2Config(sourceName, name, 2),
				PlanOnly: true,
			},
			{
				Config: testVMFromVMV2Config(sourceName, name, 4),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceNameVMFromVM, "num_sockets", "4"),
					resource.TestCheckResourceAttr(resourceNameVMFromVM, "disks.#", "1"),
				),
			},
		},
	})
}

func testVMFromVMV2Config(sourceName, name string, numSockets int) string {
	return fmt.Sprintf(`
		data "nutanix_clusters_v2" "clusters" {}

		locals {
			cluster0 = [
				for cluster in data.nutanix_clusters_v2.clusters.cluster_entities :
				cluster.ext_id if cluster.config[0].cluster_function[0] != "PRISM_CENTRAL"
			][0]
		}

		resource "nutanix_virtual_machine_v2" "source" {
			name                 = "%[1]s"
			num_cores_per_socket = 1
			num_sockets          = 1
			power_state          = "OFF"
			cluster {
				ext_id = local.cluster0
			}
			disks {
				disk_address {
					bus_type = "SCSI"
					index    = 0
				}
				backing_info {
					vm_disk {
						disk_size_bytes = 1024 * 1024 * 1024
					}
				}
			}
		}

		resource "nutanix_virtual_machine_v2" "clone" {
			name                 = "%[2]s"
			num_cores_per_socket = 1
			num_sockets          = %[3]d
			power_state          = "OFF"
			create_from {
				vm_reference {
					ext_id = nutanix_virtual_machine_v2.source.id
				}
			}
		}
`, sourceName, name, numSockets)
}
