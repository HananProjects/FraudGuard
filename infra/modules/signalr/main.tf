# Free_F1 is a perpetual free tier (20 concurrent connections, 20,000
# messages/day) - plenty for a solo demo/interview audience, and keeps
# SignalR out of the "always billing" cost story alongside Event Hubs.
resource "azurerm_signalr_service" "this" {
  name                = var.name
  location            = var.location
  resource_group_name = var.resource_group_name

  sku {
    name     = "Free_F1"
    capacity = 1
  }

  # Serverless mode: no persistent server-side hub connection to manage -
  # the relay Function calls SignalR's REST-based bindings (negotiate/send)
  # rather than holding a live connection itself, matching the
  # fully-serverless design (see container_app's scale-to-zero and this
  # module's Free tier - nothing in the realtime path runs when idle).
  service_mode = "Serverless"

  cors {
    allowed_origins = var.allowed_origins
  }
}
