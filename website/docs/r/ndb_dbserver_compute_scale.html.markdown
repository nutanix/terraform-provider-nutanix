---
layout: "nutanix"
page_title: "NUTANIX: nutanix_ndb_dbserver_compute_scale"
sidebar_current: "docs-nutanix-resource-ndb-dbserver-compute-scale"
description: |-
  Vertical scaling of compute resources for a DB server VM in Nutanix Database Service (NDB).
  This operation submits a request to scale the CPU and RAM of an existing database server VM.
---

# nutanix_ndb_dbserver_compute_scale

Provides a resource to perform vertical compute scaling of NDB DB server VMs based on the input parameters.

## Example Usage

```hcl
resource "nutanix_ndb_dbserver_compute_scale" "scale" {
  dbserver_id        = "{{ dbserver_id }}"
  compute_profile_id = "{{ compute_profile_id }}"
}
```

## Argument Reference

* `dbserver_id`: (Required) The UUID of the DB server VM to scale.
* `compute_profile_id`: (Required) The ID of the target compute profile for scaling.

## Attributes Reference

* `operation_id`: The ID of the asynchronous operation triggered by the scale action.
* `id`: A composite ID in the format `dbserver_id/operation_id`.
