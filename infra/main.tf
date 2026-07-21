locals {
  name_prefix = "${var.project_name}-${var.environment}"
}

module "resource_group" {
  source   = "./modules/resource_group"
  name     = "${local.name_prefix}-rg"
  location = var.location
}

module "eventhub" {
  source              = "./modules/eventhub"
  namespace_name      = "${local.name_prefix}-eh"
  location            = module.resource_group.location
  resource_group_name = module.resource_group.name
  partition_count     = var.eventhub_partition_count
}

module "cosmos" {
  source              = "./modules/cosmos"
  account_name        = "${local.name_prefix}-cosmos"
  location            = module.resource_group.location
  resource_group_name = module.resource_group.name
}

module "signalr" {
  count               = var.deploy_realtime_path ? 1 : 0
  source              = "./modules/signalr"
  name                = "${local.name_prefix}-signalr"
  location            = module.resource_group.location
  resource_group_name = module.resource_group.name
  allowed_origins     = var.dashboard_origins
}

module "function_app" {
  count               = var.deploy_realtime_path ? 1 : 0
  source              = "./modules/function_app"
  name_prefix         = local.name_prefix
  location            = module.resource_group.location
  resource_group_name = module.resource_group.name

  cosmos_connection_string    = module.cosmos.connection_string
  cosmos_database_name        = module.cosmos.database_name
  cosmos_container_name       = module.cosmos.container_name
  cosmos_lease_container_name = module.cosmos.leases_container_name

  signalr_connection_string = module.signalr[0].primary_connection_string
  dashboard_origins         = var.dashboard_origins
}

module "container_app" {
  source              = "./modules/container_app"
  name_prefix         = local.name_prefix
  location            = module.resource_group.location
  resource_group_name = module.resource_group.name
  container_image     = var.scoring_service_image

  eventhub_namespace                = module.eventhub.namespace_name
  eventhub_name                     = module.eventhub.eventhub_name
  eventhub_listen_connection_string = module.eventhub.listen_connection_string

  cosmos_endpoint       = module.cosmos.endpoint
  cosmos_key            = module.cosmos.primary_key
  cosmos_database_name  = module.cosmos.database_name
  cosmos_container_name = module.cosmos.container_name
}
