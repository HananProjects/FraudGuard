output "resource_group_name" {
  value = module.resource_group.name
}

output "eventhub_namespace" {
  value = module.eventhub.namespace_name
}

output "eventhub_send_connection_string" {
  value     = module.eventhub.send_connection_string
  sensitive = true
}

output "cosmos_endpoint" {
  value = module.cosmos.endpoint
}

output "scoring_service_fqdn" {
  value = module.container_app.scoring_service_fqdn
}

output "signalr_hostname" {
  value = module.signalr.hostname
}

output "function_app_name" {
  value = module.function_app.name
}

output "function_app_default_hostname" {
  value = module.function_app.default_hostname
}

# Feed this to the dashboard as NEXT_PUBLIC_NEGOTIATE_URL.
output "negotiate_url" {
  value = "https://${module.function_app.default_hostname}/api/negotiate"
}
