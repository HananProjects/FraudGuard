terraform {
  required_version = ">= 1.9"

  required_providers {
    azurerm = {
      source  = "hashicorp/azurerm"
      version = "~> 4.0"
    }
  }

  # Remote state (Phase 2) - GitHub Actions runners are ephemeral, so
  # `terraform apply` in the spin-up workflow and `terraform destroy` in the
  # spin-down workflow (see CLAUDE.md cost-control strategy) need to share
  # state across separate CI runs rather than each starting from blank
  # local state. Storage account/container are provisioned once by
  # infra/bootstrap/ (not by this config - see that file for why) and
  # supplied here via `terraform init -backend-config=...` in CI, since the
  # account/container names aren't committed as literals.
  backend "azurerm" {}
}

provider "azurerm" {
  features {}
}
