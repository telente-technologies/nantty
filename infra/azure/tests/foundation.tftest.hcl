mock_provider "azurerm" {}

variables {
  subscription_id        = "00000000-0000-0000-0000-000000000001"
  location               = "example-region"
  resource_group_name    = "nantty-test"
  workload_identity_name = "nantty-test-workload"
}

run "foundation_inputs" {
  command = plan

  assert {
    condition     = azurerm_resource_group.foundation.name == "nantty-test"
    error_message = "Resource group name must use the supplied input."
  }

  assert {
    condition     = azurerm_user_assigned_identity.workload.resource_group_name == azurerm_resource_group.foundation.name
    error_message = "The workload identity must belong to the foundation resource group."
  }
}

run "reject_invalid_subscription" {
  command = plan
  variables {
    subscription_id = "invalid"
  }
  expect_failures = [var.subscription_id]
}

run "reject_blank_location" {
  command = plan
  variables {
    location = "  "
  }
  expect_failures = [var.location]
}

run "reject_blank_group" {
  command = plan
  variables {
    resource_group_name = ""
  }
  expect_failures = [var.resource_group_name]
}

run "reject_blank_identity" {
  command = plan
  variables {
    workload_identity_name = ""
  }
  expect_failures = [var.workload_identity_name]
}
