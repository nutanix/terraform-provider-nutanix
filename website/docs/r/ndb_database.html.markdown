---
layout: "nutanix"
page_title: "NUTANIX: nutanix_ndb_database"
sidebar_current: "docs-nutanix-resource-ndb-database"
description: |-
  This operation submits a request to create, update and delete database instance in Nutanix database service (NDB).
  Postgres, Oracle single instance, Oracle SIHA, and Oracle RAC are supported.
---

# nutanix_ndb_database

Provides a resource to create database instance based on the input parameters. Postgres, Oracle single instance, Oracle SIHA, and Oracle RAC are supported.

## Example Usage

### NDB database resource with new database server VM

```hcl
resource "nutanix_ndb_database" "dbp" {

    // name of database type
    databasetype = "postgres_database"

    // required name of db instance
    name = "test-inst"
    description = "add description"

    // adding the profiles details
    softwareprofileid = "{{ software_profile_id }}"
    softwareprofileversionid =  "{{ software_profile_version_id }}"
    computeprofileid =  "{{ compute_profile_id }}"
    networkprofileid = "{{ network_profile_id }}"
    dbparameterprofileid = "{{ db_parameter_profile_id }}"

    // postgreSQL Info
    postgresql_info{
        listener_port = "{{ listner_port }}"

        database_size= "{{ 200 }}"

        db_password =  "password"

        database_names= "testdb1"
    }

    // era cluster id
    nxclusterid= local.clusters.EraCluster.id

    // ssh-key
    sshpublickey= "{{ ssh-public-key }}"

    // node for single instance
    nodes{
        // name of dbserver vm 
        vmname= "test-era-vm1"

        // network profile id
        networkprofileid= "<network-profile-uuid>"
    }

    // time machine info 
    timemachineinfo {
        name= "test-pg-inst"
        description="description of time machine"
        slaid= "{{ sla_id }}"

        // schedule info fields are optional.
        schedule {
            snapshottimeofday{
                hours= 16
                minutes= 0
                seconds= 0
            }
            continuousschedule{
                enabled=true
                logbackupinterval= 30
                snapshotsperday=1
            }
            weeklyschedule{
                enabled=true
                dayofweek= "WEDNESDAY"
            }
            monthlyschedule{
                enabled = true
                dayofmonth= "27"
            }
            quartelyschedule{
                enabled=true
                startmonth="JANUARY"
                dayofmonth= 27
            }
            yearlyschedule{
                enabled= false
                dayofmonth= 31
                month="DECEMBER"
            }
        }
    }
}
```


### NDB database resource to provision an Oracle single instance

```hcl
resource "nutanix_ndb_database" "oracle_sidb" {
    databasetype             = "oracle_database"
    name                     = "oracle-sidb"
    softwareprofileid        = "{{ software_profile_id }}"
    softwareprofileversionid = "{{ software_profile_version_id }}"
    computeprofileid         = "{{ compute_profile_id }}"
    networkprofileid         = "{{ network_profile_id }}"
    dbparameterprofileid     = "{{ db_parameter_profile_id }}"
    nxclusterid              = "{{ nx_cluster_id }}"

    createdbserver       = true
    clustered            = false
    nodecount            = 1
    autotunestagingdrive = true

    oracle_info {
        listener_port        = "1521"
        database_size        = "200"
        database_fra_size    = "200"
        dbserver_name        = "oracle-sidb-vm"
        global_database_name = "SIDB01"
        db_unique_name       = "SIDB01"
        oracle_sid           = "SIDB01"
        sys_password         = var.sys_password
        system_password      = var.system_password
    }

    timemachineinfo {
        name             = "oracle-sidb-tm"
        slaid            = "{{ sla_id }}"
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
```

### NDB database resource to provision an Oracle SIHA database

```hcl
resource "nutanix_ndb_database" "oracle_siha" {
    databasetype             = "oracle_database"
    name                     = "oracle-siha"
    softwareprofileid        = "{{ software_profile_id }}"
    softwareprofileversionid = "{{ software_profile_version_id }}"
    computeprofileid         = "{{ compute_profile_id }}"
    networkprofileid         = "{{ network_profile_id }}"
    dbparameterprofileid     = "{{ db_parameter_profile_id }}"
    nxclusterid              = "{{ nx_cluster_id }}"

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
        cluster_name         = "oracle-siha-cluster"
        global_database_name = "SIHA01"
        db_unique_name       = "SIHA01"
        oracle_sid           = "SIHA01"
        sys_password         = var.sys_password
        system_password      = var.system_password
        sys_asm_password     = var.sys_asm_password
    }

    timemachineinfo {
        name             = "oracle-siha-tm"
        slaid            = "{{ sla_id }}"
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
```

### NDB database resource to provision an Oracle RAC database

```hcl
resource "nutanix_ndb_database" "oracle_rac" {
    databasetype             = "oracle_database"
    name                     = "oracle-rac"
    softwareprofileid        = "{{ software_profile_id }}"
    softwareprofileversionid = "{{ software_profile_version_id }}"
    computeprofileid         = "{{ compute_profile_id }}"
    networkprofileid         = "{{ network_profile_id }}"
    dbparameterprofileid     = "{{ db_parameter_profile_id }}"
    nxclusterid              = "{{ nx_cluster_id }}"

    createdbserver       = true
    clustered            = true
    nodecount            = 3
    autotunestagingdrive = true

    oracle_info {
        topology             = "rac"
        listener_port        = "1521"
        database_size        = "200"
        database_fra_size    = "200"
        dbserver_name        = "oracle-rac-dbserver"
        cluster_name         = "oracle-rac-cluster"
        scan_name            = "oracle-rac-scan"
        global_database_name = "RAC01"
        db_unique_name       = "RAC01"
        oracle_sid           = "RAC01"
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
    nodes {
        vmname = "oracle-rac-vm3"
        properties {
            name  = "node_type"
            value = "database"
        }
    }

    timemachineinfo {
        name             = "oracle-rac-tm"
        slaid            = "{{ sla_id }}"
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
```

### NDB database resource to provision HA instance with new database server VM

```hcl
resource "nutanix_ndb_database" "dbp" {
    databasetype = "postgres_database"
    name = "test-pg-inst-HA-tf"
    description = "adding description"

    // adding the profiles details
    softwareprofileid = "{{ software_profile_id }}"
    softwareprofileversionid =  "{{ software_profile_version_id }}"
    computeprofileid =  "{{ compute_profile_id }}"
    networkprofileid = "{{ network_profile_id }}"
    dbparameterprofileid = "{{ db_parameter_profile_id }}"

    // required for HA instance
    createdbserver = true
    clustered = true

    // node count (with haproxy server node)
    nodecount= 4 

    // min required details for provisioning HA instance
    postgresql_info{
      listener_port = "5432"

      database_size= "200"

      db_password =  "{{ database password}}"

      database_names= "testdb1"

      ha_instance{
      proxy_read_port= "5001"

      proxy_write_port = "5000"

      cluster_name= "{{ cluster_name }}"

      patroni_cluster_name = " {{ patroni_cluster_name }}"
      }
    }
  
  nxclusterid= "1c42ca25-32f4-42d9-a2bd-6a21f925b725"
  sshpublickey= "{{ ssh_public_key }}"
  
  // nodes are required.

  // HA proxy node 
  nodes{
    properties{
      name =  "node_type"
      value = "haproxy"
    }
    vmname =  "{{ vm name }}"
    nx_cluster_id =  "{{ nx_cluster_id }}"
  }

  // Primary node for read/write ops
  nodes{
    properties{
      name= "role"
      value=  "Primary"
    }
    properties{
      name= "failover_mode"
      value=  "Automatic"
    }
    properties{
      name= "node_type"
      value=  "database"
    }

    vmname = "{{ name of vm }}"
    networkprofileid="{{ network_profile_id }}"
    computeprofileid= "{{ compute_profile_id }}"
    nx_cluster_id=  "{{ nx_cluster_id }}"
  }

  // secondary nodes for read ops
  nodes{
    properties{
      name= "role"
      value=  "Secondary"
    }
    properties{
      name= "failover_mode"
      value=  "Automatic"
    }
    properties{
      name= "node_type"
      value=  "database"
    }
    vmname = "{{ name of vm }}"
    networkprofileid="{{ network_profile_id }}"
    computeprofileid= "{{ compute_profile_id }}"
    nx_cluster_id=  "{{ nx_cluster_id }}"
  }
  nodes{
    properties{
      name= "role"
      value=  "Secondary"
    }
    properties{
      name= "failover_mode"
      value=  "Automatic"
    }
    properties{
      name= "node_type"
      value=  "database"
    }
    
    vmname = "{{ name of vm }}"
    networkprofileid="{{ network_profile_id }}"
    computeprofileid= "{{ compute_profile_id }}"
    nx_cluster_id=  "{{ nx_cluster_id }}"
  }

  // time machine required 
  timemachineinfo {
    name= "test-pg-inst-HA"
    description=""
    sla_details{
      primary_sla{
        sla_id= "{{ required SLA}}0"
        nx_cluster_ids=  [
          "{{ nx_cluster_id}}"
        ]
      }
    }
    // schedule fields are optional
    schedule {
      snapshottimeofday{
        hours= 16
        minutes= 0
        seconds= 0
      }
      continuousschedule{
        enabled=true
        logbackupinterval= 30
        snapshotsperday=1
      }
      weeklyschedule{
        enabled=true
        dayofweek= "WEDNESDAY"
      }
      monthlyschedule{
        enabled = true
        dayofmonth= "27"
      }
      quartelyschedule{
        enabled=true
        startmonth="JANUARY"
        dayofmonth= 27
      }
      yearlyschedule{
        enabled= false
        dayofmonth= 31
        month="DECEMBER"
      }
    }
  }
  
  vm_password= "{{ vm_password}}"
  autotunestagingdrive= true
}
```

### NDB database resource with registered database server VM

```hcl
  resource "nutanix_ndb_database" "dbp" {

    // name of database type
    databasetype = "postgres_database"

    // required name of db instance
    name = "test-inst"
    description = "add description"

    // adding the profiles details
    dbparameterprofileid = "{{ db_parameter_profile_id }}"

    // required dbserver id 
    dbserverId = "{{ dbserver_id }}"
    createdbserver = false

    // postgreSQL Info
    postgresql_info{
        listener_port = "{{ listner_port }}"

        database_size= "{{ 200 }}"

        db_password =  "password"

        database_names= "testdb1"
    }
	actionarguments{
		name = "host_ip"
		value = "{{ hostIP }}"
	}

    // node for single instance
    nodes{
        // id of dbserver vm 
        dbserverid = "{{ dbserver_id }}"
    }

    // time machine info 
    timemachineinfo {
        name= "test-pg-inst"
        description="description of time machine"
        slaid= "{{ sla_id }}"

        // schedule info fields are optional.
        schedule {
            snapshottimeofday{
                hours= 16
                minutes= 0
                seconds= 0
            }
            continuousschedule{
                enabled=true
                logbackupinterval= 30
                snapshotsperday=1
            }
            weeklyschedule{
                enabled=true
                dayofweek= "WEDNESDAY"
            }
            monthlyschedule{
                enabled = true
                dayofmonth= "27"
            }
            quartelyschedule{
                enabled=true
                startmonth="JANUARY"
                dayofmonth= 27
            }
            yearlyschedule{
                enabled= false
                dayofmonth= 31
                month="DECEMBER"
            }
        }
    }
}
```

## Argument Reference

The following arguments are supported:

* `name`: - (Required) Name of the instance.
* `description`: - (Optional) The description
* `databasetype`: - (Required) Type of database. Valid values: postgres_database
* `softwareprofileid`: - (Optional) ID of software profile
* `softwareprofileversionid`: - (Optional) ID of version in software profile
* `computeprofileid`: - (Optional) ID of compute profile
* `networkprofileid`: - (Optional) ID of network profile
* `dbparameterprofileid`: - (Optional) DB parameters profile ID
* `newdbservertimezone`: - (Optional) Timezone of new DB server VM
* `nxclusterid`: - (Optional) Cluster ID for DB server VM
* `sshpublickey`: - (Optional) public key for ssh access to DB server VM
* `createdbserver`: - (Optional) Set this to create new DB server VM. Default: true
* `dbserverid`: - (Optional) DB server VM ID for creating instance on registered DB server VM
* `clustered`: - (Optional) If clustered database. Default: false. Changing this value replaces the database.
* `autotunestagingdrive`: - (Optional) Enable auto tuning of staging drive. Default: true
* `nodecount`: - (Optional) No. of nodes/db server vms. Default: 1. Changing this value replaces the database.
* `vm_password`: - (Optional) password for DB server VM and era drive user
* `actionarguments`: - (Optional) action arguments for database. For postgress, you can use postgresql_info
* `timemachineinfo`: - (Optional) time machine config
* `nodes`: - (Optional) nodes info
* `postgresql_info`: - (Optional) action arguments for postgress type database.

* `delete`:- (Optional) Delete the database from the VM. Default value is true
* `remove`:- (Optional) Unregister the database from NDB. Default value is true
* `soft_remove`:- (Optional) Soft remove. Default will be false
* `forced`:- (Optional) Force delete of instance. Default is false
* `delete_time_machine`:- (Optional) Delete the database's Time Machine (snapshots/logs) from the NDB. Default value is true
* `delete_logical_cluster`:- (Optional) Delete the logical cluster. Default is true

### actionarguments

Structure for each action argument in actionarguments list:

* `name`: - (Required) name of argument
* `value`: - (Required) value for argument

### nodes

Each node in nodes supports the following:

* `properties`: - (Optional) list of additional properties
* `vmname`: - (Required) name of vm
* `networkprofileid`: - (Required) network profile ID
* `dbserverid`: - (Optional) Database server ID required for existing VM
* `ip_infos` :- (Optional) IP infos for custom network profile. 
* `computeprofileid` :- (Optional) compute profile id
* `nx_cluster_id` :- (Optional) cluster id. 

### timemachineinfo

The timemachineinfo attribute supports the following:

* `name`: - (Required) name of time machine
* `description`: - (Optional) description of time machine
* `slaid`: - (Optional) SLA ID for single instance 
* `sla_details`:-  (optional) SLA details for HA instance
* `autotunelogdrive`: - (Optional) enable auto tune log drive. Default: true
* `schedule`: - (Optional) schedule for snapshots
* `tags`: - (Optional) tags

### sla_details

* `primary_sla`:- (Required) primary sla details
* `primary_sla.sla_id` :- (Required) sla id
* `primary_sla.nx_cluster_ids` -: (Optioanl) cluster ids


### schedule

The schedule attribute supports the following:

* `snapshottimeofday`: - (Optional) daily snapshot config
* `continuousschedule`: - (Optional) snapshot freq and log config
* `weeklyschedule`: - (Optional) weekly snapshot config
* `monthlyschedule`: - (Optional) monthly snapshot config
* `quartelyschedule`: - (Optional) quaterly snapshot config
* `yearlyschedule`: - (Optional) yearly snapshot config

### snapshottimeofday

The snapshottimeofday attribute supports the following for HH:MM:SS time snapshot needs to be taken:

* `hours`: - (Required) hours
* `minutes`: - (Required) minutes
* `seconds`: - (Required) seconds

### continuousschedule

The continuousschedule attribute supports the following:

* `enabled`: - (Required) to enable
* `logbackupinterval`: - (Required) log catchup interval for database
* `snapshotsperday`: - (Required) num of snapshots per day

### weeklyschedule

The weeklyschedule attribute supports the following:

* `enabled`: - (Required) to enable
* `dayofweek`: - (Required) day of week to take snaphsot. Eg. "WEDNESDAY"

### monthlyschedule

The monthlyschedule attribute supports the following:

* `enabled`: - (Required) to enable
* `dayofmonth`: - (Required) day of month to take snapshot

### quartelyschedule

The quartelyschedule attribute supports the following:

* `enabled`: - (Required) to enable
* `startmonth`: - (Required) quarter start month
* `dayofmonth`: - (Required) month's day for snapshot

### yearlyschedule

The yearlyschedule attribute supports the following:

* `enabled`: - (Required) to enable
* `month`: - (Required) month for snapshot 
* `dayofmonth`: - (Required) day of month to take snapshot

### postgresql_info

The postgresql_info attribute supports the following:

* `listener_port`: - (Required) listener port for database instance
* `database_size`: - (Required) initial database size
* `auto_tune_staging_drive`: - (Optional) enable auto tuning of staging drive. Default: false
* `allocate_pg_hugepage`: - (Optional) allocate huge page. Default: false
* `cluster_database`: - (Optional) if clustered database. Default: false
* `auth_method`: - (Optional) auth methods. Default: md5
* `database_names`: - (Required) name of initial database to be created
* `db_password`: - (Required) database instance password
* `pre_create_script`: - (Optional) pre instance create script
* `post_create_script`: - (Optional) post instance create script
* `ha_instance` :- (Optional) High Availability instance

### ha_instance

* `cluster_name` :- (Required) cluster name
* `patroni_cluster_name` :- (Required) patroni cluster name
* `proxy_read_port` :-  (Required) proxy read port
* `proxy_write_port` :- (Required) proxy write port
* `provision_virtual_ip` :- (Optional) provisional virtual ip. Default is set to true
* `deploy_haproxy` :- (Optional) HA proxy node. Default is set to false
* `enable_synchronous_mode` :- (Optional) enable synchronous mode. Default is set to true
* `failover_mode` :- (Optional) failover mode of nodes. 
* `node_type` :- (Optional) node type of instance. Default is set to database
* `archive_wal_expire_days` :- (Optional) archive wal expire days. Default is set to -1 
* `backup_policy` :- (Optional) backup policy for instance. Default is "primary_only"
* `enable_peer_auth` :- (Optional) enable peer auth . Default is set to false. 

### oracle_info

Oracle provision on a new database server VM. Do not set `sshpublickey`. `single_instance` and `siha` use `dbserver_name` and a single-instance network profile. `siha` and `rac` require `cluster_name` and `sys_asm_password`. `rac` also requires `scan_name`, `clustered = true`, `nodecount` of at least 2, and one `nodes` block per VM. Each RAC node sets `vmname` and `properties { name = "node_type" value = "database" }`. `enable_ha` is true for `siha` and false for `rac`.

* `topology`: - (Optional) `single_instance`, `siha`, or `rac`. Default: `single_instance`.
* `listener_port`: - (Required) Oracle listener port.
* `database_size`: - (Required) Initial database size in GB.
* `database_fra_size`: - (Required) Fast recovery area size in GB.
* `dbserver_name`: - (Required) Database server name sent to NDB. For `rac`, node VM names are set on `nodes.vmname`.
* `cluster_name`: - (Required for `siha` and `rac`) Database server cluster name.
* `sys_asm_password`: - (Required for `siha` and `rac`) ASM SYS password. Sensitive.
* `scan_name`: - (Required for `rac`) SCAN name.
* `asm_driver`: - (Optional) ASM driver sent for `rac`. Default sent value: `None`.
* `global_database_name`: - (Required) Oracle global database name.
* `db_unique_name`: - (Required) Oracle DB_UNIQUE_NAME.
* `oracle_sid`: - (Required) Oracle SID.
* `sys_password`: - (Required) Password for SYS. Sensitive.
* `system_password`: - (Required) Password for SYSTEM. Sensitive.
* `db_character_set`: - (Optional) Database character set. Default: `AL32UTF8`.
* `national_character_set`: - (Optional) National character set. Default: `AL16UTF16`.
* `working_dir`: - (Optional) Working directory used during provision. Default: `/tmp`.
* `delete_logs_older_than`: - (Optional) Days after which logs are deleted. Default: `0`.
* `enable_tde`: - (Optional) Enable Transparent Data Encryption. Default: false.
* `tde_encryption_passphrase`: - (Required when `enable_tde` is true) Encryption passphrase. Sensitive. Omit it when `enable_tde` is false.
* `pre_create_script`: - (Optional) OS command run before the database is created.
* `post_create_script`: - (Optional) OS command run after the database is created.
* `enable_ha`: - (Optional) Forced to true when `topology` is `siha`. Left false for `rac`. Default: false.
* `enable_cdb`: - (Optional) Create a container database. Default: false.
* `pdb_name`: - (Required when `enable_cdb` is true) Pluggable database name. Omit it when `enable_cdb` is false.
* `auto_tune_staging_drive`: - (Optional) Auto-tune the staging drive. Default: true. Set `autotunestagingdrive` to the same value.
* `ensure_vm_host_distribution`: - (Optional) Place VMs on different hosts. Default: false.

## lifecycle

* `Update` : - Currently only update of instance's name and description is supported using this resource

See detailed information in [NDB Database Instance](https://www.nutanix.dev/api_references/ndb/#/9d9eee4304496-provision-a-database).
