output "container_app_environment_id" {
  value = azurerm_container_app_environment.this.id
}

output "scoring_service_fqdn" {
  value = azurerm_container_app.scoring_service.latest_revision_fqdn
}
