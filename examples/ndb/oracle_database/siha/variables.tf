variable "ndb_username" {
  type = string
}

variable "ndb_password" {
  type      = string
  sensitive = true
}

variable "ndb_endpoint" {
  type = string
}

variable "software_profile_id" {
  type        = string
  description = "Oracle software profile that includes a Grid home."
}

variable "software_profile_version_id" {
  type = string
}

variable "compute_profile_id" {
  type = string
}

variable "network_profile_id" {
  type        = string
  description = "Single-VLAN Oracle network profile. SIHA does not use a RAC cluster network."
}

variable "db_parameter_profile_id" {
  type = string
}

variable "nx_cluster_id" {
  type = string
}

variable "sla_id" {
  type = string
}

variable "sys_password" {
  type      = string
  sensitive = true
}

variable "system_password" {
  type      = string
  sensitive = true
}

variable "sys_asm_password" {
  type      = string
  sensitive = true
}
