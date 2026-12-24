variable "subscription_id" {
  type     = string
  nullable = false
}

variable "resource_group_name" {
  type     = string
  nullable = false
}

variable "container_environment_id" {
  type     = string
  nullable = false
}

variable "identity_id" {
  type     = string
  nullable = false
}

variable "registry_username" {
  type     = string
  nullable = false
}

variable "registry_secret_id" {
  type     = string
  nullable = false
}

variable "targets" {
  type = map(object({
    name           = string
    image          = string
    health_url     = string
    publish_run_id = number
    source_sha     = string
  }))
  nullable = false
}

variable "app_config" {
  type = map(object({
    external           = bool
    cpu                = number
    memory             = string
    min_replicas       = number
    max_replicas       = number
    environment        = optional(map(string), {})
    secret_environment = optional(map(string), {})
  }))
  nullable = false
}

variable "location" {
  type     = string
  nullable = false
}
