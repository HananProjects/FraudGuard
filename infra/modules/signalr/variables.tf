variable "name" {
  type = string
}

variable "location" {
  type = string
}

variable "resource_group_name" {
  type = string
}

variable "allowed_origins" {
  description = "CORS origins allowed to call SignalR's negotiate endpoint - the dashboard's own URL(s)."
  type        = list(string)
  default     = ["*"]
}
