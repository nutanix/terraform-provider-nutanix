terraform {
  required_providers {
    nutanix = {
      source  = "nutanix/nutanix"
      version = ">= 2.5.1"
    }
  }
}

#defining nutanix configuration
provider "nutanix" {
  ndb_username = var.ndb_username
  ndb_password = var.ndb_password
  ndb_endpoint = var.ndb_endpoint
  insecure     = true
}

# IMPORTANT: the scale operation does not stop the database instance.
# It is recommended to shut down the database cleanly before applying,
# and to start it again after the operation completes.
#
# When the DB server VM is powered off (AHV):
#   - Stays powered on (hot add) only when cores per CPU are unchanged and
#     either only vCPUs increase, or only memory increases.
#   - Powered off, resized and powered on for every other change: vCPUs and
#     memory both increase, any decrease, or a change to cores per CPU.
#
# How the VM is powered off:
#   - Linux DB servers: hypervisor power off, not a clean guest shutdown.
#     A running database runs crash recovery on the next start.
#   - Windows (SQL Server): guest shutdown with Stop-Computer -Force.
#
# After power on, NDB only waits for SSH or WinRM. It does not check that the
# database has started. For SQL Server availability group nodes, fail over the
# primary replica first: the node restarts without a planned failover.

# DB server VM name as shown in NDB > Database Server VMs (not the database name).
data "nutanix_ndb_dbserver" "target" {
  name = var.dbserver_name
}

## resource to scale the DB server VM to an existing compute profile
resource "nutanix_ndb_dbserver_compute_scale" "scale" {
  dbserver_id          = data.nutanix_ndb_dbserver.target.id
  compute_profile_name = var.compute_profile_name
  # Alternatively, use the profile UUID instead of the name:
  # compute_profile_id = "{{ compute_profile_id }}"

  timeouts {
    create = "75m"
    update = "75m"
  }
}

output "operation_id" {
  value = nutanix_ndb_dbserver_compute_scale.scale.operation_id
}
