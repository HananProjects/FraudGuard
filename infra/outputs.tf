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
  value = var.deploy_realtime_path ? module.signalr[0].hostname : ""
}

output "function_app_name" {
  value = var.deploy_realtime_path ? module.function_app[0].name : ""
}

output "function_app_default_hostname" {
  value = var.deploy_realtime_path ? module.function_app[0].default_hostname : ""
}

# Feed this to the dashboard as NEXT_PUBLIC_NEGOTIATE_URL. Empty when
# deploy_realtime_path=false - the dashboard's own client code already
# falls back to polling /api/transactions when this env var is unset.
output "negotiate_url" {
  value = var.deploy_realtime_path ? "https://${module.function_app[0].default_hostname}/api/negotiate" : ""
}
