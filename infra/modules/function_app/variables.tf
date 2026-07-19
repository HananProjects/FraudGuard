variable "name_prefix" {
  type = string
}

variable "location" {
  type = string
}

variable "resource_group_name" {
  type = string
}

variable "cosmos_connection_string" {
  type      = string
  sensitive = true
}

variable "cosmos_database_name" {
  type = string
}

variable "cosmos_container_name" {
  type = string
}

variable "cosmos_lease_container_name" {
  type = string
}

variable "signalr_connection_string" {
  type      = string
  sensitive = true
}

variable "dashboard_origins" {
  description = "CORS origins allowed to call the negotiate endpoint - the dashboard's deployed URL(s)."
  type        = list(string)
  default     = ["*"]
}
