---
layout: "nutanix"
page_title: "NUTANIX: nutanix_ndb_software_version_profile"
sidebar_current: "docs-nutanix-resource-ndb-software-version-profile"
description: |-
  This operation submits a request to create, update and delete software profile versions in Nutanix database service (NDB).
---

# nutanix_ndb_software_version_profile

Provides a resource to create software profile versions based on the input parameters. 

## Example Usage

```hcl
    
    resource "nutanix_ndb_software_version_profile" "name" {
      engine_type = "postgres_database"
      profile_id= resource.nutanix_ndb_profile.name12.id
      name = "test-tf"
      description= "made  by tf"
      postgres_database{
        source_dbserver_id = "{{ DB_Server_ID }}"
      }
      available_cluster_ids =  ["{{ cluster_ids }}"]
      status = "published"
    }

    // SQL Server software profile version
    resource "nutanix_ndb_software_version_profile" "mssql" {
      engine_type = "sqlserver_database"
      profile_id= resource.nutanix_ndb_profile.sqlServerSoftwareProfile.id
      name = "mssql-tf-v2"
      description= "made  by tf"
      sqlserver_database{
        source_dbserver_id = "{{ DB_Server_ID }}"
      }
      available_cluster_ids =  ["{{ cluster_ids }}"]
      status = "published"
    }
```

## Argument Reference

* `profile_id`: (Required) profile id
* `name`: Name of profile
* `description`: description of profile
* `engine_type`: engine type of profile
* `status`: status of profile. Allowed Values are "deprecated", "published", "unpublished"
* `postgres_database`: postgres database info
* `sqlserver_database`: SQL Server database info.
* `available_cluster_ids`: available cluster ids. Conflicts with `available_cluster_names`.
* `available_cluster_names`: available cluster names. The provider looks up their ids. Conflicts with `available_cluster_ids`.
Exactly one of `postgres_database` or `sqlserver_database` must be given.

### postgres_database / sqlserver_database

Both blocks support the same arguments.

* `source_dbserver_id`: (Optional) source dbserver id. Conflicts with `source_dbserver_name`.
* `source_dbserver_name`: (Optional) source dbserver name. The provider looks up its id. Conflicts with `source_dbserver_id`.
* `os_notes`: (Optional) os notes for software profile
* `db_software_notes`: (Optional) db software notes

The following arguments are supported only in the `sqlserver_database` block:

* `installer_file_locations`: (Optional) List of installer files used to create the software profile version. Sent to NDB as one comma separated value, in the given order.
* `patch_location_username`: (Optional) Username to access the location of the installer files. Required together with `patch_location_password`.
* `patch_location_password`: (Optional, Sensitive, Write-only) Password to access the location of the installer files. Required together with `patch_location_username`. It is never stored in the Terraform state (Terraform 1.11 or later is required).

## Attributes Reference

* `status`: status of profile
* `owner`: owner  of profile
* `db_version`: Db version of software profile
* `topology`: topology of software profile
* `system_profile`: system profile or not. 
* `version`: Version of software profile
* `published`: Published or not
* `deprecated`: deprecated or not
* `properties`: properties of profile
* `properties_map`: properties map of profile 
* `version_cluster_association`: version cluster association

### version_cluster_association

* `nx_cluster_id`: nutanix cluster id
* `date_created`: date created of profile
* `date_modified`: date modified of profile
* `owner_id`: owner id
* `status`: status of version
* `profile_version_id`: profile version id
* `properties`: properties of software profile
* `optimized_for_provisioning`: version optimized for provisioning


### properties
* `name`: name of property
* `value`: value of property
* `secure`: secure or not

See detailed information in [NDB Profile version](https://www.nutanix.dev/api_references/ndb/#/351a7caf34bbb-create-profile-version).

