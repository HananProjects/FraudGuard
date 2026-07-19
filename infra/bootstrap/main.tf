# Bootstrap: creates the storage account that holds the *main* Terraform
# config's remote state (infra/versions.tf's `backend "azurerm"` block).
# This has to be a separate config with its own local state, since the main
# config can't depend on a backend that doesn't exist yet - classic
# chicken-and-egg. Run this once per Azure subscription, manually, before
# the GitHub Actions deploy-infra workflow ever runs `terraform init` on the
# main config. It is NOT re-run by CI/CD.
terraform {
  required_version = ">= 1.9"

  required_providers {
    azurerm = {
      source  = "hashicorp/azurerm"
      version = "~> 4.0"
    }
  }
}

provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "state" {
  name     = "fraudguard-tfstate-rg"
  location = "canadacentral"
}

resource "azurerm_storage_account" "state" {
  name                     = "fraudguardtfstate"
  resource_group_name      = azurerm_resource_group.state.name
  location                 = azurerm_resource_group.state.location
  account_tier             = "Standard"
  account_replication_type = "LRS"

  # Blob versioning gives a cheap safety net for state corruption/accidental
  # deletion - state is the one thing in this project you really don't want
  # to lose, unlike everything else which is defined declaratively and can
  # be recreated from the Terraform config itself.
  blob_properties {
    versioning_enabled = true
  }
}

resource "azurerm_storage_container" "tfstate" {
  name                  = "tfstate"
  storage_account_id    = azurerm_storage_account.state.id
  container_access_type = "private"
}

output "resource_group_name" {
  value = azurerm_resource_group.state.name
}

output "storage_account_name" {
  value = azurerm_storage_account.state.name
}

output "container_name" {
  value = azurerm_storage_container.tfstate.name
}
