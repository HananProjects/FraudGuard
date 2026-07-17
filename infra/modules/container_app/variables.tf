variable "name_prefix" {
  type = string
}

variable "location" {
  type = string
}

variable "resource_group_name" {
  type = string
}

variable "container_image" {
  type = string
}

variable "eventhub_namespace" {
  type = string
}

variable "eventhub_name" {
  type = string
}

variable "eventhub_listen_connection_string" {
  type      = string
  sensitive = true
}

variable "cosmos_endpoint" {
  type = string
}

variable "cosmos_key" {
  type      = string
  sensitive = true
}

variable "cosmos_database_name" {
  type = string
}

variable "cosmos_container_name" {
  type = string
}
