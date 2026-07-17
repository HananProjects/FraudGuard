resource "azurerm_log_analytics_workspace" "this" {
  name                = "${var.name_prefix}-logs"
  location            = var.location
  resource_group_name = var.resource_group_name
  sku                 = "PerGB2018"
  retention_in_days   = 30
}

resource "azurerm_container_app_environment" "this" {
  name                       = "${var.name_prefix}-env"
  location                   = var.location
  resource_group_name        = var.resource_group_name
  log_analytics_workspace_id = azurerm_log_analytics_workspace.this.id
}

resource "azurerm_container_app" "scoring_service" {
  name                         = "${var.name_prefix}-scoring-service"
  container_app_environment_id = azurerm_container_app_environment.this.id
  resource_group_name          = var.resource_group_name
  revision_mode                = "Single"

  secret {
    name  = "eventhub-listen-connection-string"
    value = var.eventhub_listen_connection_string
  }
  secret {
    name  = "cosmos-key"
    value = var.cosmos_key
  }

  template {
    min_replicas = 0
    max_replicas = 3

    container {
      name   = "scoring-service"
      image  = var.container_image
      cpu    = 0.25
      memory = "0.5Gi"

      env {
        name        = "EVENTHUB_CONNECTION_STRING"
        secret_name = "eventhub-listen-connection-string"
      }
      env {
        name  = "EVENTHUB_NAME"
        value = var.eventhub_name
      }
      env {
        name  = "COSMOS_ENDPOINT"
        value = var.cosmos_endpoint
      }
      env {
        name        = "COSMOS_KEY"
        secret_name = "cosmos-key"
      }
      env {
        name  = "COSMOS_DATABASE"
        value = var.cosmos_database_name
      }
      env {
        name  = "COSMOS_CONTAINER"
        value = var.cosmos_container_name
      }
    }

    # Scales out on Event Hub consumer lag (KEDA), and to zero when idle -
    # this plus the spin-up/tear-down GitHub Actions workflow is how the
    # project stays near-$0 outside active demo windows (Event Hubs itself
    # is the one piece with a real always-on cost - see CLAUDE.md).
    custom_scale_rule {
      name             = "eventhub-consumer-lag"
      custom_rule_type = "azure-eventhub"
      metadata = {
        consumerGroup             = "scoring-service"
        eventHubNamespace         = var.eventhub_namespace
        eventHubName              = var.eventhub_name
        unprocessedEventThreshold = "64"
      }
      authentication {
        secret_name       = "eventhub-listen-connection-string"
        trigger_parameter = "connection"
      }
    }
  }
}
