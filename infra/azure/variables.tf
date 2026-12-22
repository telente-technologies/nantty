variable "subscription_id" {
  type     = string
  nullable = false

  validation {
    condition     = can(regex("^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$", var.subscription_id))
    error_message = "The subscription ID must be a GUID."
  }
}

variable "location" {
  type     = string
  nullable = false

  validation {
    condition     = length(trimspace(var.location)) > 0
    error_message = "The location must not be blank."
  }
}

variable "resource_group_name" {
  type     = string
  nullable = false

  validation {
    condition     = length(trimspace(var.resource_group_name)) > 0
    error_message = "The resource group name must not be blank."
  }
}

variable "workload_identity_name" {
  type     = string
  nullable = false

  validation {
    condition     = length(trimspace(var.workload_identity_name)) > 0
    error_message = "The workload identity name must not be blank."
  }
}

variable "tags" {
  type     = map(string)
  default  = {}
  nullable = false
}
