# Oracle Real Application Clusters. topology = "rac".
# clustered, nodecount of at least 2, one nodes block per node, scan_name,
# cluster_name, and the ASM password. enable_ha stays unset.
# Use a cluster network profile on the same Prism cluster as nxclusterid.

terraform {
  required_providers {
    nutanix = {
      source  = "nutanix/nutanix"
      version = ">= 1.8.0"
    }
  }
}

provider "nutanix" {
  ndb_username = var.ndb_username
  ndb_password = var.ndb_password
  ndb_endpoint = var.ndb_endpoint
  insecure     = true
}

resource "nutanix_ndb_database" "oracle_rac" {
  databasetype             = "oracle_database"
  name                     = "oracle-rac"
  description              = "Oracle Real Application Clusters"
  softwareprofileid        = var.software_profile_id
  softwareprofileversionid = var.software_profile_version_id
  computeprofileid         = var.compute_profile_id
  networkprofileid         = var.network_profile_id
  dbparameterprofileid     = var.db_parameter_profile_id
  nxclusterid              = var.nx_cluster_id

  createdbserver       = true
  clustered            = true
  nodecount            = 2
  autotunestagingdrive = true

  oracle_info {
    topology             = "rac"
    listener_port        = "1521"
    database_size        = "200"
    database_fra_size    = "200"
    dbserver_name        = "oracle-rac-dbserver"
    cluster_name         = "RACCL01"
    scan_name            = "racscan01"
    global_database_name = "ORCLRAC"
    db_unique_name       = "ORCLRAC"
    oracle_sid           = "ORCLRAC"
    sys_password         = var.sys_password
    system_password      = var.system_password
    sys_asm_password     = var.sys_asm_password
  }

  nodes {
    vmname = "oracle-rac-vm1"
    properties {
      name  = "node_type"
      value = "database"
    }
  }

  nodes {
    vmname = "oracle-rac-vm2"
    properties {
      name  = "node_type"
      value = "database"
    }
  }

  timemachineinfo {
    name             = "oracle-rac-tm"
    slaid            = var.sla_id
    autotunelogdrive = true
    schedule {
      snapshottimeofday {
        hours   = 22
        minutes = 0
        seconds = 0
      }
      continuousschedule {
        enabled           = true
        logbackupinterval = 30
        snapshotsperday   = 1
      }
      weeklyschedule {
        enabled   = true
        dayofweek = "FRIDAY"
      }
      monthlyschedule {
        enabled    = true
        dayofmonth = 18
      }
      quartelyschedule {
        enabled    = true
        startmonth = "JANUARY"
        dayofmonth = 18
      }
      yearlyschedule {
        enabled    = false
        dayofmonth = 31
        month      = "DECEMBER"
      }
    }
  }
}
