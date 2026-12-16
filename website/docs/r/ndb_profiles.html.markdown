---
layout: "nutanix"
page_title: "NUTANIX: nutanix_ndb_profile"
sidebar_current: "docs-nutanix-resource-ndb-profile"
description: |-
  This operation submits a request to create, update and delete profiles in Nutanix database service (NDB).
  Note: For 1.8.0 release, only postgress database type is qualified and officially supported. Software profiles also support Microsoft SQL Server (sqlserver_database).
---

# nutanix_ndb_profile

Provides a resource to create profiles (Software, Network, Database Parameter, Compute) based on the input parameters. 

## Example Usage

```hcl

    // resource to create compute profile

    resource "nutanix_ndb_profile" "computeProfile" {
        name = "compute-tf"
        description = "tf added compute"
        compute_profile{
            cpus = 1
            core_per_cpu = 2
            memory_size = 2
        }
        published= true
    }


    // resource to create database parameter profile

    resource "nutanix_ndb_database_parameter_profile" "dbProfile" {
        name=  "dbParams-tf"
        description = "database description"
        engine_type = "postgres_database"

        // optional args for engine type else will set to default values
        postgres_database {
            max_connections = "100"
            max_replication_slots = "10"
        }
    }


    // resource to create Postgres Database Single Instance  Network profile
    
    resource "nutanix_ndb_profile" "networkProfile" {
    name = "tf-net"
        description = "terraform created"
        engine_type = "postgres_database"
        network_profile{
            topology = "single"
            postgres_database{  
                single_instance{
                    vlan_name = "vlan.154"
                }
            }
        }
        published = true
    }


    // resource to create Postgres Database HA Instance  Network profile

    resource "nutanix_ndb_profile" "networkProfile" {
        name = "tf-net"
        description = "terraform created"
        engine_type = "postgres_database"
        network_profile{
            topology = "cluster"
            postgres_database{  
                ha_instance{
                    num_of_clusters= "1"
                    vlan_name = ["{{ vlanName }}"]
                    cluster_name = ["{{ ClusterName }}"]
                }
            }
        }
        published = true
    }
    

    // resource to create Software Profile

    resource "nutanix_ndb_profile" "softwareProfile" {
        name= "test-software"
        description = "description"
        engine_type = "postgres_database"
        software_profile {
            topology = "single"
            postgres_database{
                source_dbserver_id = "{{ source_dbserver_id }}"
                base_profile_version_name = "test1"
                base_profile_version_description= "test1 desc"
            }
            available_cluster_ids= ["{{ cluster_ids }}"]
        }
        published = true
    }


    // resources to create SQL Server Network Profiles

    resource "nutanix_ndb_profile" "sqlServerNetworkSingle" {
        name = "mssql-network"
        description = "database server VM network profile"
        engine_type = "sqlserver_database"
        network_profile {
            topology = "single"
            sqlserver_database {
                single_instance {
                    vlan_name = "{{ vlan_name }}"
                }
            }
            version_cluster_association {
                nx_cluster_name = "{{ cluster_name }}"
            }
        }
    }

    resource "nutanix_ndb_profile" "sqlServerNetworkCluster" {
        name = "mssql-network-cluster"
        description = "windows cluster network profile"
        engine_type = "sqlserver_database"
        network_profile {
            topology = "cluster"
            sqlserver_database {
                ha_instance {
                    vlan_name    = ["{{ vlan_1 }}", "{{ vlan_2 }}"]
                    cluster_name = ["{{ cluster_1 }}", "{{ cluster_2 }}"]
                }
            }
        }
    }


    // resources to create SQL Server Database Parameter Profiles

    resource "nutanix_ndb_profile" "sqlServerInstanceParams" {
        name = "mssql-instance-params"
        description = "instance level parameters"
        engine_type = "sqlserver_database"
        database_parameter_profile {
            sqlserver_database {
                instance {
                    max_degree_of_parallelism = "2"
                    audit_login               = "Both failed and successful logins"
                }
            }
        }
    }

    resource "nutanix_ndb_profile" "sqlServerDatabaseParams" {
        name = "mssql-database-params"
        description = "database level parameters"
        engine_type = "sqlserver_database"
        database_parameter_profile {
            sqlserver_database {
                database {
                    restrict_access = "SINGLE_USER"
                }
            }
        }
    }


    // resource to create SQL Server Software Profile
    // topology is not applicable for sqlserver_database

    resource "nutanix_ndb_profile" "sqlServerSoftwareProfile" {
        name= "mssql-software"
        description = "description"
        engine_type = "sqlserver_database"
        software_profile {
            sqlserver_database{
                source_dbserver_id = "{{ source_dbserver_id }}"
                base_profile_version_name = "mssql-software (1.0)"
                os_notes = "windows2025"
            }
            available_cluster_ids= ["{{ cluster_ids }}"]
        }
    }


    // resource to create SQL Server Software Profile from installer files

    variable "patch_location_password" {
        type      = string
        sensitive = true
    }

    resource "nutanix_ndb_profile" "sqlServerSoftwareProfileFromInstaller" {
        name= "mssql-software-installer"
        description = "description"
        engine_type = "sqlserver_database"
        software_profile {
            sqlserver_database{
                source_dbserver_id = "{{ source_dbserver_id }}"
                base_profile_version_name = "mssql-software-installer (1.0)"
                installer_file_locations = [
                    "\\\\{{ file_server }}\\Backup\\sql_server_2022_enterprise.iso",
                    "\\\\{{ file_server }}\\temp_patch\\SQLServer2022-KB5104824-x64.exe",
                ]
                patch_location_username = ".\\administrator"
                patch_location_password = var.patch_location_password
            }
            available_cluster_ids= ["{{ cluster_ids }}"]
        }
    }


    // resource to create SQL Server Software Profile using names instead of ids

    resource "nutanix_ndb_profile" "sqlServerSoftwareProfileByName" {
        name= "mssql-software-by-name"
        description = "description"
        engine_type = "sqlserver_database"
        software_profile {
            sqlserver_database{
                source_dbserver_name = "{{ source_dbserver_name }}"
                base_profile_version_name = "mssql-software-by-name (1.0)"
            }
            available_cluster_names= ["{{ cluster_names }}"]
        }
    }
``` 

## Argument Reference
* `name` : (Required) Name of profile
* `description` : (Optional) Description of profile
* `engine_type` : Engine Type of database
* `published` : (Optional) Publish for all users 
* `compute_profile`: (Optional) Compute Profile
* `software_profile` : (Optional) Software Profile
* `network_profile` : (Optional) Network Profile
* `database_parameter_profile`:  (Optional) Database Parameter Profile

### compute_profile
The following arguments are supported to create a compute profile.

* `cpus`: (Optional) number of vCPUs for the database server VM.
* `core_per_cpu`: (Optional) number of cores per vCPU for the database server VM.
* `memory_size`: (Optional) amount of memory for the database server VM. 

### software_profile
Ensure that you have registered an existing PostgreSQL or SQL Server database server VM with NDB. NDB uses a registered database server VM to create a software profile.

* `topology`: (Optional) Topology of software profile. Allowed values are "cluster" and "single". Applicable only for `postgres_database`; it is ignored for `sqlserver_database`.

* `postgres_database`: (Optional) Software profile info for a PostgreSQL database. Exactly one of `postgres_database` or `sqlserver_database` must be provided.
* `sqlserver_database`: (Optional) Software profile info for a Microsoft SQL Server database. Exactly one of `postgres_database` or `sqlserver_database` must be provided.

The `postgres_database` and `sqlserver_database` blocks support the same arguments:

* `<engine>.source_dbserver_id`: source database server id from which the software profile is created. Conflicts with `<engine>.source_dbserver_name`.
* `<engine>.source_dbserver_name`: name of the source database server from which the software profile is created. The provider looks up its id. Conflicts with `<engine>.source_dbserver_id`.
* `<engine>.base_profile_version_name`: name for the software profile version.
* `<engine>.base_profile_version_description`: description for the software profile version.
* `<engine>.os_notes`: a note to provide additional information about the operating system.
* `<engine>.db_software_notes`: a note to provide additional information about the database software.

The following arguments are supported only in the `sqlserver_database` block, to create the software profile from installer files:

* `sqlserver_database.installer_file_locations`: (Optional) List of installer files (for example the SQL Server ISO and patches) used to create the base version of the software profile. The provider sends them to NDB as one comma separated value, in the given order and without removing duplicates.
* `sqlserver_database.patch_location_username`: (Optional) Username to access the location of the installer files. Required together with `patch_location_password`.
* `sqlserver_database.patch_location_password`: (Optional, Sensitive, Write-only) Password to access the location of the installer files. Required together with `patch_location_username`. It is never stored in the Terraform state (Terraform 1.11 or later is required).

* `available_cluster_ids`: specify Nutanix clusters (ids) where this profile is available. Conflicts with `available_cluster_names`.
* `available_cluster_names`: specify Nutanix clusters (names) where this profile is available. The provider looks up their ids. Conflicts with `available_cluster_ids`.


### network_profile
A network profile specifies the VLAN for the new database server VM. You can add one or more NICs to segment the network traffic of the database server VM or server cluster.

* `topology`: (Required) Topology supported for network profile. Allowed values are "cluster" and "single". For `sqlserver_database`, "single" is sent to NDB as `ALL` and must be used with `single_instance`, while "cluster" must be used with `ha_instance`.

Exactly one of `postgres_database` or `sqlserver_database` must be provided. Both blocks support the same arguments:

* `postgres_database`: (Optional) Postgres Info to create network profile
* `sqlserver_database`: (Optional) Microsoft SQL Server Info to create network profile. `single_instance` creates a database server VM network profile and `ha_instance` creates a network profile for Windows clusters.

* `<engine>.single_instance`: (Optional) Info to create single instance network profile.
* `<engine>.single_instance.vlan_name`: (Required) specify the VLAN to provide the IP address used to connect the database from the public network.
* `<engine>.single_instance.enable_ip_address_selection`: (Optional) If Advanced Network Segmentation is enabled, then this vLAN needs to be a static vLAN and needs to be true. It is not sent when it is not set.

* `<engine>.ha_instance`: (Optional) Info for creating Network profile for HA instance
* `<engine>.ha_instance.vlan_name`: (Required) specify the VLANs for network
* `<engine>.ha_instance.cluster_name`: (Optional) specify the cluster names associated with given VLANs. The cluster ids are looked up and sent as well.
* `<engine>.ha_instance.cluster_id`: (Optional) specify the cluster ids associated with given VLANs. The cluster names are looked up and sent as well.
* `<engine>.ha_instance.num_of_clusters`: (Optional) number of cluster attached to network profile. Defaults to the number of `vlan_name` entries.
* `<engine>.ha_instance.enable_ip_address_selection`: (Optional) If Advanced Network Segmentation is enabled, then this vLAN needs to be a static vLAN and needs to be true. It is not sent when it is not set.

* `version_cluster_association`: (Optional) cluster associated with VLAN. this is used with Single instance. It can be repeated.
* `version_cluster_association.nx_cluster_id`: (Optional) cluster id for associated VLAN. Exactly one of `nx_cluster_id` or `nx_cluster_name` must be given.
* `version_cluster_association.nx_cluster_name`: (Optional) cluster name for associated VLAN. The cluster id is looked up by name.

Changing the `topology` of a `sqlserver_database` network profile is not supported, recreate the profile instead.


### database_parameter_profile
A database parameter profile is a template of custom database parameters that you want to apply to your database

Exactly one of `postgres_database` or `sqlserver_database` must be provided.

* `sqlserver_database`: (Optional) Database parameters supported for Microsoft SQL Server. Exactly one of `instance` or `database` must be provided inside it; this decides whether an instance level or a database level parameter profile is created. Changing between `instance` and `database` on an existing profile is not supported, recreate the profile instead.
* `sqlserver_database.instance`: (Optional) Instance level parameters. An empty `instance {}` block creates the profile with the defaults below.
* `sqlserver_database.instance.min_server_memory_in_mb`: (Optional) Minimum memory SQL Server keeps allocated, in MB. Default is `"0"`.
* `sqlserver_database.instance.max_server_memory_in_mb`: (Optional) Maximum memory SQL Server can allocate, in MB. Default is `"2147483647"`.
* `sqlserver_database.instance.max_degree_of_parallelism`: (Optional) Maximum number of processors a parallel plan can use. Default is `"0"`.
* `sqlserver_database.instance.enable_contained_databases`: (Optional) Enables or disables contained databases and authentication. Allowed values are `"True"` and `"False"`. Default is `"False"`.
* `sqlserver_database.instance.optimize_for_ad_hoc_workloads`: (Optional) Enables or disables optimize for ad hoc workloads. Allowed values are `"True"` and `"False"`. Default is `"False"`.
* `sqlserver_database.instance.audit_login`: (Optional) Login auditing for the SQL Server instance. Allowed values are `"None"`, `"Failed Logins only"`, `"Successful logins only"` and `"Both failed and successful logins"`. Default is `"Failed Logins only"`.
* `sqlserver_database.database`: (Optional) Database level parameters. An empty `database {}` block creates the profile with the defaults below.
* `sqlserver_database.database.database_readonly`: (Optional) Whether the database is read only. Allowed values are `"True"` and `"False"`. Default is `"False"`.
* `sqlserver_database.database.restrict_access`: (Optional) Which users can access the database. Allowed values are `"MULTI_USER"`, `"SINGLE_USER"` and `"RESTRICTED_USER"`. Default is `"MULTI_USER"`.

* `postgres_database`: (Optional) Database parameters suuported for postgress.
* `postgres_database.max_connections`: (Optional) Determines the maximum number of concurrent connections to the database server. The default is set to 100
* `postgres_database.max_replication_slots`: (Optional) Specifies the maximum number of replication slots that the server can support. The default is zero. wal_level must be set to archive or higher to allow replication slots to be used. Setting it to a lower value than the number of currently existing replication slots will prevent the server from starting.
* `postgres_database.effective_io_concurrency`: (Optional) Sets the number of concurrent disk I/O operations that PostgreSQL expects can be executed simultaneously. Raising this value will increase the number of I/O operations that any individual PostgreSQL session attempts to initiate in parallel.
* `postgres_database.timezone`: (Optional) Sets the time zone for displaying and interpreting time stamps. Defult is UTC .
* `postgres_database.max_prepared_transactions`: (Optional) Sets the maximum number of transactions that can be in the prepared state simultaneously. Setting this parameter to zero (which is the default) disables the prepared-transaction feature. 
* `postgres_database.max_locks_per_transaction`: (Optional) This parameter controls the average number of object locks allocated for each transaction; individual transactions can lock more objects as long as the locks of all transactions fit in the lock table. Default is 64. 
* `postgres_database.max_wal_senders`: (Optional) Specifies the maximum number of concurrent connections from standby servers or streaming base backup clients (i.e., the maximum number of simultaneously running WAL sender processes). The default is 10. 
* `postgres_database.max_worker_processes`: (Optional) Sets the maximum number of background processes that the system can support. The default is 8. 
* `postgres_database.min_wal_size`: (Optional) As long as WAL disk usage stays below this setting, old WAL files are always recycled for future use at a checkpoint, rather than removed. This can be used to ensure that enough WAL space is reserved to handle spikes in WAL usage, for example when running large batch jobs. The default is 80 MB.
* `postgres_database.max_wal_size`: (Optional) Maximum size to let the WAL grow to between automatic WAL checkpoints. The default is 1 GB
* `postgres_database.checkpoint_timeout`: (Optional) Sets the maximum time between automatic WAL checkpoints . High Value gives Good Performance, but takes More Recovery Time, Reboot time. can reduce the I/O load on your system, especially when using large values for shared_buffers. Default is 5min
* `postgres_database.autovacuum`: (Optional) Controls whether the server should run the autovacuum launcher daemon. This is on by default; however, track_counts must also be enabled for autovacuum to work.
* `postgres_database.checkpoint_completion_target`: (Optional) 	
Specifies the target of checkpoint completion, as a fraction of total time between checkpoints. Time spent flushing dirty buffers during checkpoint, as fraction of checkpoint interval . Formula - (checkpoint_timeout - 2min) / checkpoint_timeout. The default is 0.5.
* `postgres_database.autovacuum_freeze_max_age`: (Optional) Age at which to autovacuum a table to prevent transaction ID wraparound. Default is 200000000
* `postgres_database.autovacuum_vacuum_threshold`: (Optional) Min number of row updates before vacuum. Minimum number of tuple updates or deletes prior to vacuum. Take value in KB. Default is 50 .
* `postgres_database.autovacuum_vacuum_scale_factor`: (Optional) Number of tuple updates or deletes prior to vacuum as a fraction of reltuples. Default is 0.2 
* `postgres_database.autovacuum_work_mem`: (Optional) Sets the maximum memory to be used by each autovacuum worker process. Unit is in KB. Default is -1
* `postgres_database.autovacuum_max_workers`: (Optional) Sets the maximum number of simultaneously running autovacuum worker processes. Default is 3
* `postgres_database.autovacuum_vacuum_cost_delay`: (Optional) Vacuum cost delay in milliseconds, for autovacuum. Specifies the cost delay value that will be used in automatic VACUUM operation. Default is 2ms
* `postgres_database.wal_buffers`: (Optional) 
Sets the number of disk-page buffers in shared memory for WAL. The amount of shared memory used for WAL data that has not yet been written to disk. The default is -1.
* `postgres_database.synchronous_commit`: (Optional) Sets the current transaction's synchronization level. Specifies whether transaction commit will wait for WAL records to be written to disk before the command returns a success indication to the client. Default is on.
* `postgres_database.random_page_cost`: (Optional) Sets the planner's estimate of the cost of a nonsequentially fetched disk page. Sets the planner's estimate of the cost of a non-sequentially-fetched disk page. The default is 4.0. 
* `postgres_database.wal_keep_segments`: (Optional) Sets the number of WAL files held for standby servers, Specifies the minimum number of past log file segments kept in the pg_wal directory. Default is 700 .

## Attributes Reference

* `status`: status of profile
* `owner`: owner  of profile
* `latest_version`: latest version of profile 
* `latest_version_id`: latest version id of profile
* `versions`: versions of associated profiles
* `nx_cluster_id`: cluster on which profile created
* `assoc_databases`: associated databases of profiles
* `assoc_db_servers`: associated database servers for associated profiles
* `cluster_availability`: cluster availability of profile


See detailed information in [NDB Profiles](https://www.nutanix.dev/api_references/ndb/#/467d68a88c0d2-create-a-profile) .
