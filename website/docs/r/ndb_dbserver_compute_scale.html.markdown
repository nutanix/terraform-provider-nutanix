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

The target is an existing NDB compute profile, given by name or by ID. Changing `compute_profile_name` or `compute_profile_id` scales that same VM again. `terraform destroy` removes this resource from state only. It does not return the VM to the previous size.

~> **Important:** The scale operation does not stop the database instance. It is recommended to shut down the database cleanly before applying this resource, and to start it again after the operation completes. Plan a maintenance window.

### When the Database Server VM is powered off

NDB compares the VM's current size with the target compute profile and decides whether a power off is needed.

On AHV, the VM stays powered on (hot add) only when cores per CPU stay the same and either:

* only the vCPU count increases, with memory unchanged, or
* only memory increases, with the vCPU count unchanged.

In every other case the VM is powered off, resized and powered on again. This includes increasing both vCPUs and memory, any decrease, and any change to cores per CPU. If NDB cannot read the VM's current size, it powers the VM off.

How the VM is powered off depends on the operating system:

* **Linux DB servers** (for example PostgreSQL, MySQL, MariaDB, MongoDB) are powered off from the hypervisor. This is not a clean guest shutdown, so a running database stops without a clean shutdown and runs crash recovery on the next start.
* **Windows DB servers** (SQL Server) are shut down from inside the guest with `Stop-Computer -Force`.

After the resize, NDB powers the VM on and waits until it can reach the operating system over SSH or WinRM. It does not check that the database has started.

~> **Note:** For clustered DB servers, such as SQL Server Always On availability group nodes, scaling a node restarts it without a planned failover. Fail over the primary replica first if needed.

## Example Usage

### Scale to an existing compute profile by name

```hcl
data "nutanix_ndb_dbserver" "target" {
  name = "{{ dbserver_vm_name }}"
}

resource "nutanix_ndb_dbserver_compute_scale" "scale" {
  dbserver_id          = data.nutanix_ndb_dbserver.target.id
  compute_profile_name = "{{ compute_profile_name }}"

  timeouts {
    create = "75m"
    update = "75m"
  }
}
```

### Scale to a compute profile by ID

```hcl
resource "nutanix_ndb_dbserver_compute_scale" "scale" {
  dbserver_id        = "{{ dbserver_id }}"
  compute_profile_id = "{{ compute_profile_id }}"
}
```

## Argument Reference

* `dbserver_id`: (Required) UUID of the Database Server VM to scale. Changing this value replaces the resource. The previous VM is left at its current size.
* `compute_profile_name`: (Optional) Name of an existing compute profile in NDB. Exactly one of `compute_profile_name` or `compute_profile_id` is required. Changing this value scales the same VM again.
* `compute_profile_id`: (Optional) UUID of the compute profile to apply. Exactly one of `compute_profile_name` or `compute_profile_id` is required. Changing this value scales the same VM again.
* `timeouts`: (Optional) How long Terraform waits for the NDB operation. `create` and `update` each default to 75 minutes.

## Attributes Reference

* `id`: UUID of the Database Server VM.
* `compute_profile_id`: UUID of the compute profile applied, also set when `compute_profile_name` is used.
* `operation_id`: ID of the latest scale operation. Use this to find the task in NDB.
