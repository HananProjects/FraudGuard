variable "project_name" {
  description = "Short name used as a prefix for all resource names."
  type        = string
  default     = "fraudguard"
}

variable "environment" {
  description = "Deployment environment name, e.g. demo."
  type        = string
  default     = "demo"
}

variable "location" {
  description = "Azure region for all resources."
  type        = string
  default     = "canadacentral"
}

variable "eventhub_partition_count" {
  description = "Partition count for the transactions Event Hub."
  type        = number
  default     = 4
}

variable "scoring_service_image" {
  description = "Container image reference for the scoring-service, e.g. ghcr.io/hananprojects/fraudguard-scoring-service:latest."
  type        = string
}

variable "dashboard_origins" {
  description = "CORS origins allowed to call SignalR's negotiate endpoint - the dashboard's deployed URL(s). \"*\" is fine for a demo project with no sensitive data."
  type        = list(string)
  default     = ["*"]
}
