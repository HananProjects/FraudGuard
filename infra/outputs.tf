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
