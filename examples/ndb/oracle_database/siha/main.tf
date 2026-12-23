# Oracle Single Instance High Availability. topology = "siha".
# One VM, enable_ha, cluster_name, and the ASM password. No nodes block.
# The software profile must include a Grid home.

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

resource "nutanix_ndb_database" "oracle_siha" {
  databasetype             = "oracle_database"
  name                     = "oracle-siha"
  description              = "Oracle single instance high availability"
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
    topology             = "siha"
    enable_ha            = true
    listener_port        = "1521"
    database_size        = "200"
    database_fra_size    = "200"
    dbserver_name        = "oracle-siha-vm"
    cluster_name         = "SIHACL01"
    global_database_name = "ORCLSIHA"
    db_unique_name       = "ORCLSIHA"
    oracle_sid           = "ORCLSIHA"
    sys_password         = var.sys_password
    system_password      = var.system_password
    sys_asm_password     = var.sys_asm_password
  }

  timemachineinfo {
    name             = "oracle-siha-tm"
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
