output "endpoint" {
  value = azurerm_cosmosdb_account.this.endpoint
}

output "primary_key" {
  value     = azurerm_cosmosdb_account.this.primary_key
  sensitive = true
}

output "database_name" {
  value = azurerm_cosmosdb_sql_database.fraudguard.name
}

output "container_name" {
  value = azurerm_cosmosdb_sql_container.transactions.name
}

output "leases_container_name" {
  value = azurerm_cosmosdb_sql_container.leases.name
}

# Standard Cosmos connection-string format, used by the Functions Cosmos DB
# trigger's connection app setting (it wants a full connection string, not
# separate endpoint/key like the Go SDK's key-credential auth does).
output "connection_string" {
  value     = "AccountEndpoint=${azurerm_cosmosdb_account.this.endpoint};AccountKey=${azurerm_cosmosdb_account.this.primary_key};"
  sensitive = true
}
