resource "azurerm_eventhub_namespace" "this" {
  name                = var.namespace_name
  location            = var.location
  resource_group_name = var.resource_group_name
  sku                 = "Basic"
  capacity            = 1
}

resource "azurerm_eventhub" "transactions" {
  name                = "transactions"
  namespace_name      = azurerm_eventhub_namespace.this.name
  resource_group_name = var.resource_group_name
  partition_count     = var.partition_count
  message_retention   = 1
}

# No dedicated consumer group: Event Hubs Basic tier (the SKU used here for
# cost reasons - see CLAUDE.md) only supports the built-in $Default consumer
# group, not custom ones. The scoring-service reads from $Default instead -
# fine for now since it's the only consumer; isolating a future second
# reader would require upgrading the namespace to Standard tier.

resource "azurerm_eventhub_authorization_rule" "generator_send" {
  name                = "generator-send"
  namespace_name      = azurerm_eventhub_namespace.this.name
  eventhub_name       = azurerm_eventhub.transactions.name
  resource_group_name = var.resource_group_name
  listen              = false
  send                = true
  manage              = false
}

resource "azurerm_eventhub_authorization_rule" "scoring_service_listen" {
  name                = "scoring-service-listen"
  namespace_name      = azurerm_eventhub_namespace.this.name
  eventhub_name       = azurerm_eventhub.transactions.name
  resource_group_name = var.resource_group_name
  listen              = true
  send                = false
  manage              = false
}
