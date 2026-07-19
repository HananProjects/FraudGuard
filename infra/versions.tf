terraform {
  required_version = ">= 1.9"

  required_providers {
    azurerm = {
      source  = "hashicorp/azurerm"
      version = "~> 4.0"
    }
  }

  # Local state for Phase 1 - fine for a solo demo project. A real deployment
  # would use a remote backend (Azure Storage account) so `terraform destroy`
  # in the spin-down workflow and `terraform apply` in the spin-up workflow
  # (see CLAUDE.md cost-control strategy) share state across CI runs instead
  # of each GitHub Actions run starting from a blank slate.
}

provider "azurerm" {
  features {}
}
