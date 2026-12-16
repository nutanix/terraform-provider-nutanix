terraform{
    required_providers {
        nutanix = {
            source = "nutanix/nutanix"
            version = "1.8.0"
        }
    }
}

#defining nutanix configuration
provider "nutanix"{
  ndb_username = var.ndb_username
  ndb_password = var.ndb_password
  ndb_endpoint = var.ndb_endpoint
  insecure = true
}

## resource to create Compute Profile

resource "nutanix_ndb_profile" "computeProfile" {
  name = "compute-tf"
  description = "compute description"
  compute_profile{
    cpus = 1
    core_per_cpu = 2
    memory_size = 2
  }
  // optional
  published= true
}

## resource to create Database parameters Profile

resource "nutanix_ndb_database_parameter_profile" "dbProfile" {
  name=  "dbParams-tf"
  description = "database description"
  // required engine type
  engine_type = "postgres_database"

  // optional args for engine type else will set to default values
  postgres_database {
    max_connections = "100"
    max_replication_slots = "10"
  }
}

## resource to create Network Profile

### Postgres Database Single Instance profile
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

### Postgres Database HA Instance profile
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

## resource to create Software Profile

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

## resource to create SQL Server Software Profile from installer files
## patch_location_password is write-only (Terraform 1.11 or later), it is not stored in the state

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

## resource to create SQL Server Software Profile using names instead of ids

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

## resource to create SQL Server Software Profile
## topology is not applicable for sqlserver_database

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
## resources to create SQL Server Database Parameter Profiles (exactly one of instance or database)

resource "nutanix_ndb_profile" "mssqlInstanceParams" {
  name        = "mssql-instance-params"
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

resource "nutanix_ndb_profile" "mssqlDatabaseParams" {
  name        = "mssql-database-params"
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

## resources to create SQL Server Network Profiles

resource "nutanix_ndb_profile" "mssqlNetworkSingle" {
  name        = "mssql-network"
  description = "database server VM network profile"
  engine_type = "sqlserver_database"
  network_profile {
    topology = "single"
    sqlserver_database {
      single_instance {
        vlan_name = "vlan-176-alz-test"
      }
    }
    version_cluster_association {
      nx_cluster_name = "Magnesium44-2"
    }
  }
}

resource "nutanix_ndb_profile" "mssqlNetworkCluster" {
  name        = "mssql-network-cluster"
  description = "windows cluster network profile"
  engine_type = "sqlserver_database"
  network_profile {
    topology = "cluster"
    sqlserver_database {
      ha_instance {
        vlan_name    = ["176-dhcp", "176-static"]
        cluster_name = ["Magnesium44-2", "Magnesium44-3"]
      }
    }
  }
}
