terraform {
  required_version = ">= 1.17.3, < 2.0.0"

  required_providers {
    azurerm = {
      source  = "hashicorp/azurerm"
      version = "= 5.16.0"
    }
  }

  backend "azurerm" {
    use_oidc         = true
    use_azuread_auth = true
  }
}

provider "azurerm" {
  features {}

  subscription_id                 = var.subscription_id
  resource_provider_registrations = "none"
}

locals {
  specs = merge(
    jsondecode(file("${path.module}/../web-staging/targets.json")),
    jsondecode(file("${path.module}/../backend-staging/services.json"))
  )
}

data "azurerm_container_app_environment" "staging" {
  name                = basename(var.container_environment_id)
  resource_group_name = var.resource_group_name
}

resource "azurerm_container_app" "staging" {
  for_each = var.targets

  name                         = local.specs[each.key].name
  container_app_environment_id = var.container_environment_id
  resource_group_name          = var.resource_group_name
  revision_mode                = "Multiple"

  identity {
    type         = "UserAssigned"
    identity_ids = [var.identity_id]
  }

  registry {
    server               = "ghcr.io"
    username             = var.registry_username
    password_secret_name = "registry-token"
  }

  secret {
    name                = "registry-token"
    key_vault_secret_id = var.registry_secret_id
    identity            = var.identity_id
  }

  dynamic "secret" {
    for_each = var.app_config[each.key].secret_environment
    content {
      name                = "s-${lower(replace(secret.key, "_", "-"))}"
      key_vault_secret_id = secret.value
      identity            = var.identity_id
    }
  }

  ingress {
    external_enabled = var.app_config[each.key].external
    target_port      = local.specs[each.key].port
    transport        = "auto"

    traffic_weight {
      percentage      = 100
      revision_suffix = "bootstrap"
    }
  }

  template {
    revision_suffix = "bootstrap"
    min_replicas    = var.app_config[each.key].min_replicas
    max_replicas    = var.app_config[each.key].max_replicas

    container {
      name   = each.key
      image  = each.value.image
      cpu    = var.app_config[each.key].cpu
      memory = var.app_config[each.key].memory

      dynamic "env" {
        for_each = var.app_config[each.key].environment
        content {
          name  = env.key
          value = env.value
        }
      }

      dynamic "env" {
        for_each = var.app_config[each.key].secret_environment
        content {
          name        = env.key
          secret_name = "s-${lower(replace(env.key, "_", "-"))}"
        }
      }

      readiness_probe {
        transport         = "HTTP"
        port              = local.specs[each.key].port
        path              = local.specs[each.key].readiness_path
        interval_seconds  = 10
        timeout           = 3
        initial_delay     = 5
      }
    }
  }

  tags = {
    environment = "staging"
    managed-by  = "terraform"
  }

  lifecycle {
    precondition {
      condition     = lower(data.azurerm_container_app_environment.staging.id) == lower(var.container_environment_id) && replace(lower(data.azurerm_container_app_environment.staging.location), " ", "") == lower(var.location)
      error_message = "The existing Container Apps environment must match the approved ID and region."
    }

    ignore_changes = [
      template[0].revision_suffix,
      template[0].container[0].image,
      ingress[0].traffic_weight,
      secret
    ]
  }
}

output "ingress_hosts" {
  value = { for name, app in azurerm_container_app.staging : name => app.ingress[0].fqdn }
}
