# Functions requires its own storage account for runtime state (triggers,
# bindings metadata) - separate from Cosmos, which is the data store the
# function reads/writes through the Cosmos DB trigger and SignalR bindings.
resource "azurerm_storage_account" "functions" {
  name                     = replace("${var.name_prefix}fnsa", "-", "")
  location                 = var.location
  resource_group_name      = var.resource_group_name
  account_tier             = "Standard"
  account_replication_type = "LRS"
}

# Y1 (Consumption): pay-per-execution, no idle cost - this relay function
# only runs when the change feed has new documents to push.
resource "azurerm_service_plan" "functions" {
  name                = "${var.name_prefix}-fn-plan"
  location            = var.location
  resource_group_name = var.resource_group_name
  os_type             = "Linux"
  sku_name            = "Y1"
}

resource "azurerm_linux_function_app" "change_feed_relay" {
  name                       = "${var.name_prefix}-fn"
  location                   = var.location
  resource_group_name        = var.resource_group_name
  service_plan_id            = azurerm_service_plan.functions.id
  storage_account_name       = azurerm_storage_account.functions.name
  storage_account_access_key = azurerm_storage_account.functions.primary_access_key

  site_config {
    application_stack {
      node_version = "20"
    }

    # The dashboard (a different origin - Vercel, not azurewebsites.net)
    # calls /api/negotiate directly from the browser, so it needs to be
    # allowed here, separately from the SignalR service's own CORS config
    # (which only covers direct calls to SignalR, not to this Function App).
    cors {
      allowed_origins = var.dashboard_origins
    }
  }

  app_settings = {
    FUNCTIONS_WORKER_RUNTIME     = "node"
    CosmosDBConnection           = var.cosmos_connection_string
    COSMOS_DATABASE              = var.cosmos_database_name
    COSMOS_CONTAINER             = var.cosmos_container_name
    COSMOS_LEASE_CONTAINER       = var.cosmos_lease_container_name
    AzureSignalRConnectionString = var.signalr_connection_string
  }
}
