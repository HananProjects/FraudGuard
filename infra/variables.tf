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
  # canadacentral repeatedly hit real-time capacity errors on Cosmos DB
  # account creation ("high demand for zonal redundant accounts") even with
  # zone_redundant explicitly false - switched to a larger, better-
  # provisioned region for reliability. No cost or free-tier difference.
  default = "eastus2"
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

variable "deploy_realtime_path" {
  description = "Whether to deploy the Function App + SignalR realtime relay (Cosmos change feed -> Function -> SignalR -> dashboard). The Function App's App Service Plan requires Microsoft.Web compute quota that Azure Free Trial subscriptions block by default (spending-limit tier) - set to false on those, and the dashboard falls back to its documented polling of /api/transactions every 2s instead."
  type        = bool
  default     = true
}
