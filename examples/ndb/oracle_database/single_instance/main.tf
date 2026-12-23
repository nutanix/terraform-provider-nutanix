# Oracle single instance. topology = "single_instance".
# One VM, no nodes block, no cluster name, and a single-VLAN network profile.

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

resource "nutanix_ndb_database" "oracle_sidb" {
  databasetype             = "oracle_database"
  name                     = "oracle-sidb"
  description              = "Oracle single instance"
  softwareprofileid        = var.software_profile_id
  softwareprofileversionid = var.software_profile_version_id
  computeprofileid         = var.compute_profile_id
  networkprofileid         = var.network_profile_id
  dbparameterprofileid     = var.db_parameter_profile_id
  nxclusterid              = var.nx_cluster_id

  createdbserver       = true
  clustered            = false
  nodecount            = 1
  autotunestagingdrive = true

  oracle_info {
    topology             = "single_instance"
    listener_port        = "1521"
    database_size        = "200"
    database_fra_size    = "200"
    dbserver_name        = "oracle-sidb-vm"
    global_database_name = "ORCLSIDB"
    db_unique_name       = "ORCLSIDB"
    oracle_sid           = "ORCLSIDB"
    sys_password         = var.sys_password
    system_password      = var.system_password
  }

  timemachineinfo {
    name             = "oracle-sidb-tm"
    slaid            = var.sla_id
    autotunelogdrive = true
    schedule {
      snapshottimeofday {
        hours   = 1
        minutes = 0
        seconds = 0
      }
      continuousschedule {
        enabled           = true
        logbackupinterval = 120
        snapshotsperday   = 1
      }
      weeklyschedule {
        enabled   = true
        dayofweek = "THURSDAY"
      }
      monthlyschedule {
        enabled    = true
        dayofmonth = 17
      }
      quartelyschedule {
        enabled    = true
        startmonth = "JANUARY"
        dayofmonth = 17
      }
      yearlyschedule {
        enabled    = false
        dayofmonth = 31
        month      = "DECEMBER"
      }
    }
  }
}
