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
