output "namespace_name" {
  value = azurerm_eventhub_namespace.this.name
}

output "eventhub_name" {
  value = azurerm_eventhub.transactions.name
}

output "send_connection_string" {
  value     = azurerm_eventhub_authorization_rule.generator_send.primary_connection_string
  sensitive = true
}

output "listen_connection_string" {
  value     = azurerm_eventhub_authorization_rule.scoring_service_listen.primary_connection_string
  sensitive = true
}
