---
layout: "nutanix"
page_title: "NUTANIX: nutanix_ndb_dbserver_compute_scale"
sidebar_current: "docs-nutanix-resource-ndb-dbserver-compute-scale"
description: |-
  Vertical scaling of compute resources for a DB server VM in Nutanix Database Service (NDB).
  This operation submits a request to scale the CPU and RAM of an existing database server VM.
---

# nutanix_ndb_dbserver_compute_scale

Provides a resource to scale the CPU and memory of an existing NDB Database Server VM to a compute profile.

`terraform apply` submits the scale request and waits until the NDB operation completes or fails. The wait uses the same polling as database creation. The default wait is **75 minutes** for create and update.

Changing `compute_profile_id` scales that same VM again. `terraform destroy` removes this resource from state only. It does not return the VM to the previous size.

~> **Note:** Vertical scaling restarts the Database Server VM. Plan a maintenance window before applying this resource.

## Example Usage

```hcl
resource "nutanix_ndb_dbserver_compute_scale" "scale" {
  dbserver_id        = "{{ dbserver_id }}"
  compute_profile_id = "{{ compute_profile_id }}"

  timeouts {
    create = "75m"
    update = "75m"
  }
}
```

## Argument Reference

* `dbserver_id`: (Required) UUID of the Database Server VM to scale. Changing this value replaces the resource. The previous VM is left at its current size.
* `compute_profile_id`: (Required) UUID of the compute profile to apply. Changing this value scales the same VM again.
* `timeouts`: (Optional) How long Terraform waits for the NDB operation. `create` and `update` each default to 75 minutes.

## Attributes Reference

* `id`: UUID of the Database Server VM.
* `operation_id`: ID of the latest scale operation. Use this to find the task in NDB.
