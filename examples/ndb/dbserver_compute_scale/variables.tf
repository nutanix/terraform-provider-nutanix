#define the type of variables to be used in terraform file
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

variable "dbserver_name" {
  type        = string
  description = "DB server VM name as shown in NDB"
}

variable "compute_profile_name" {
  type        = string
  description = "Name of an existing NDB compute profile"
}
