resource "azurerm_cosmosdb_account" "this" {
  name                = var.account_name
  location            = var.location
  resource_group_name = var.resource_group_name
  offer_type          = "Standard"
  kind                = "GlobalDocumentDB"

  # Perpetual free tier (not a time-limited trial) - only one account per
  # Azure subscription may set this, which is fine for a solo demo project.
  free_tier_enabled = true

  consistency_policy {
    consistency_level = "Session"
  }

  geo_location {
    location          = var.location
    failover_priority = 0
  }

  # Note: free tier only applies to provisioned throughput (not serverless
  # mode), which is why the container below uses a fixed throughput of 400
  # RU/s - comfortably within the free tier's 1000 RU/s allowance.
}

resource "azurerm_cosmosdb_sql_database" "fraudguard" {
  name                = "fraudguard"
  resource_group_name = var.resource_group_name
  account_name        = azurerm_cosmosdb_account.this.name
}

resource "azurerm_cosmosdb_sql_container" "transactions" {
  name                = "transactions"
  resource_group_name = var.resource_group_name
  account_name        = azurerm_cosmosdb_account.this.name
  database_name       = azurerm_cosmosdb_sql_database.fraudguard.name
  partition_key_paths = ["/accountId"]
  throughput          = 400

  # Change feed is enabled by default on SQL API containers - Phase 2 wires
  # an Azure Function trigger off it to push updates to the dashboard via
  # Azure SignalR, without any container config change needed here.
}
