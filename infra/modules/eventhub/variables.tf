variable "namespace_name" {
  type = string
}

variable "location" {
  type = string
}

variable "resource_group_name" {
  type = string
}

variable "partition_count" {
  type    = number
  default = 4
}
