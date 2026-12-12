resource "aws_wafv2_web_acl" "this" {
  name  = local.name
  scope = "REGIONAL"

  default_action {
    allow {}
  }

  rule {
    name     = "block-internal-paths"
    priority = 1
    action {
      block {}
    }
    statement {
      regex_match_statement {
        regex_string = "(^|/)internal(/|$)"
        field_to_match {
          uri_path {}
        }
        text_transformation {
          priority = 0
          type     = "URL_DECODE"
        }
        text_transformation {
          priority = 1
          type     = "LOWERCASE"
        }
      }
    }
    visibility_config {
      cloudwatch_metrics_enabled = true
      metric_name                = "block-internal-paths"
      sampled_requests_enabled   = true
    }
  }

  rule {
    name     = "rate-limit-auth"
    priority = 2
    action {
      block {}
    }
    statement {
      rate_based_statement {
        limit              = var.auth_rate_limit_per_five_minutes
        aggregate_key_type = "IP"
        scope_down_statement {
          byte_match_statement {
            search_string         = "/api/v1/auth/"
            positional_constraint = "STARTS_WITH"
            field_to_match {
              uri_path {}
            }
            text_transformation {
              priority = 0
              type     = "LOWERCASE"
            }
          }
        }
      }
    }
    visibility_config {
      cloudwatch_metrics_enabled = true
      metric_name                = "rate-limit-auth"
      sampled_requests_enabled   = true
    }
  }

  rule {
    name     = "rate-limit-all"
    priority = 3
    action {
      block {}
    }
    statement {
      rate_based_statement {
        limit              = var.global_rate_limit_per_five_minutes
        aggregate_key_type = "IP"
      }
    }
    visibility_config {
      cloudwatch_metrics_enabled = true
      metric_name                = "rate-limit-all"
      sampled_requests_enabled   = true
    }
  }

  rule {
    name     = "flutterwave-webhook-requires-hash"
    priority = 4
    action {
      block {}
    }
    statement {
      and_statement {
        statement {
          byte_match_statement {
            search_string         = "/webhooks/flutterwave"
            positional_constraint = "STARTS_WITH"
            field_to_match {
              uri_path {}
            }
            text_transformation {
              priority = 0
              type     = "LOWERCASE"
            }
          }
        }
        statement {
          size_constraint_statement {
            comparison_operator = "LT"
            size                = 16
            field_to_match {
              single_header {
                name = "verif-hash"
              }
            }
            text_transformation {
              priority = 0
              type     = "NONE"
            }
          }
        }
      }
    }
    visibility_config {
      cloudwatch_metrics_enabled = true
      metric_name                = "flutterwave-webhook-requires-hash"
      sampled_requests_enabled   = true
    }
  }

  rule {
    name     = "rate-limit-flutterwave-webhooks"
    priority = 5
    action {
      block {}
    }
    statement {
      rate_based_statement {
        limit              = var.flutterwave_webhook_rate_limit_per_five_minutes
        aggregate_key_type = "IP"
        scope_down_statement {
          byte_match_statement {
            search_string         = "/webhooks/flutterwave"
            positional_constraint = "STARTS_WITH"
            field_to_match {
              uri_path {}
            }
            text_transformation {
              priority = 0
              type     = "LOWERCASE"
            }
          }
        }
      }
    }
    visibility_config {
      cloudwatch_metrics_enabled = true
      metric_name                = "rate-limit-flutterwave-webhooks"
      sampled_requests_enabled   = true
    }
  }

  rule {
    name     = "smile-id-webhook-source-allowlist"
    priority = 6
    action {
      block {}
    }
    statement {
      and_statement {
        statement {
          or_statement {
            statement {
              byte_match_statement {
                search_string         = "/api/v1/webhooks/smile-id"
                positional_constraint = "EXACTLY"
                field_to_match {
                  uri_path {}
                }
                text_transformation {
                  priority = 0
                  type     = "NONE"
                }
              }
            }
            statement {
              byte_match_statement {
                search_string         = "/api/v1/webhooks/smile-id/web-sdk"
                positional_constraint = "EXACTLY"
                field_to_match {
                  uri_path {}
                }
                text_transformation {
                  priority = 0
                  type     = "NONE"
                }
              }
            }
            statement {
              byte_match_statement {
                search_string         = "/api/v1/webhooks/smile-id/hosted-link"
                positional_constraint = "EXACTLY"
                field_to_match {
                  uri_path {}
                }
                text_transformation {
                  priority = 0
                  type     = "NONE"
                }
              }
            }
          }
        }
        statement {
          not_statement {
            statement {
              ip_set_reference_statement {
                arn = aws_wafv2_ip_set.smile_id_callbacks.arn
                ip_set_forwarded_ip_config {
                  header_name       = "CF-Connecting-IP"
                  position          = "FIRST"
                  fallback_behavior = "NO_MATCH"
                }
              }
            }
          }
        }
      }
    }
    visibility_config {
      cloudwatch_metrics_enabled = true
      metric_name                = "smile-id-webhook-source-allowlist"
      sampled_requests_enabled   = true
    }
  }

  rule {
    name     = "bachs-webhook-requires-signature"
    priority = 7
    action {
      block {}
    }
    statement {
      and_statement {
        statement {
          byte_match_statement {
            search_string         = "/webhooks/bachs"
            positional_constraint = "STARTS_WITH"
            field_to_match {
              uri_path {}
            }
            text_transformation {
              priority = 0
              type     = "LOWERCASE"
            }
          }
        }
        statement {
          size_constraint_statement {
            comparison_operator = "LT"
            size                = 10
            field_to_match {
              single_header {
                name = "x-bachs-timestamp"
              }
            }
            text_transformation {
              priority = 0
              type     = "NONE"
            }
          }
        }
      }
    }
    visibility_config {
      cloudwatch_metrics_enabled = true
      metric_name                = "bachs-webhook-requires-signature"
      sampled_requests_enabled   = true
    }
  }

  rule {
    name     = "rate-limit-bachs-webhooks"
    priority = 8
    action {
      block {}
    }
    statement {
      rate_based_statement {
        limit              = var.bachs_webhook_rate_limit_per_five_minutes
        aggregate_key_type = "IP"
        scope_down_statement {
          byte_match_statement {
            search_string         = "/webhooks/bachs"
            positional_constraint = "STARTS_WITH"
            field_to_match {
              uri_path {}
            }
            text_transformation {
              priority = 0
              type     = "LOWERCASE"
            }
          }
        }
      }
    }
    visibility_config {
      cloudwatch_metrics_enabled = true
      metric_name                = "rate-limit-bachs-webhooks"
      sampled_requests_enabled   = true
    }
  }

  dynamic "rule" {
    for_each = {
      ip-reputation    = { priority = 10, name = "AWSManagedRulesAmazonIpReputationList" }
      common           = { priority = 11, name = "AWSManagedRulesCommonRuleSet" }
      known-bad-inputs = { priority = 12, name = "AWSManagedRulesKnownBadInputsRuleSet" }
      sqli             = { priority = 13, name = "AWSManagedRulesSQLiRuleSet" }
    }
    content {
      name     = rule.key
      priority = rule.value.priority
      override_action {
        none {}
      }
      statement {
        managed_rule_group_statement {
          name        = rule.value.name
          vendor_name = "AWS"
          dynamic "rule_action_override" {
            for_each = rule.key == "common" ? ["SizeRestrictions_BODY"] : []
            content {
              name = rule_action_override.value
              action_to_use {
                count {}
              }
            }
          }
        }
      }
      visibility_config {
        cloudwatch_metrics_enabled = true
        metric_name                = rule.key
        sampled_requests_enabled   = true
      }
    }
  }

  visibility_config {
    cloudwatch_metrics_enabled = true
    metric_name                = local.name
    sampled_requests_enabled   = true
  }
}

resource "aws_wafv2_ip_set" "smile_id_callbacks" {
  name               = "${local.name}-smile-id-callbacks"
  description        = "Smile ID callback source addresses from the provider's official webhook setup documentation."
  scope              = "REGIONAL"
  ip_address_version = "IPV4"
  addresses          = var.smile_id_callback_ipv4_cidrs
}

resource "aws_wafv2_web_acl_association" "alb" {
  resource_arn = aws_lb.this.arn
  web_acl_arn  = aws_wafv2_web_acl.this.arn
}

resource "aws_cloudwatch_log_group" "waf" {
  name              = "aws-waf-logs-${local.name}"
  retention_in_days = var.log_retention_days
  kms_key_id        = var.logs_kms_key_arn
}

resource "aws_wafv2_web_acl_logging_configuration" "this" {
  resource_arn            = aws_wafv2_web_acl.this.arn
  log_destination_configs = [aws_cloudwatch_log_group.waf.arn]
  redacted_fields {
    single_header {
      name = "authorization"
    }
  }
  dynamic "redacted_fields" {
    for_each = toset(["verif-hash", "cookie", "x-step-up-token"])
    content {
      single_header {
        name = redacted_fields.value
      }
    }
  }
}
