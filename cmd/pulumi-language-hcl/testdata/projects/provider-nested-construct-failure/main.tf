terraform {
  required_providers {
    nested-failure = {
      source  = "pulumi/nested-failure"
      version = "63.0.0"
    }
  }
}

resource "nested-failure_wrapper" "outer" {
  lifecycle {
    create_before_destroy = true
  }
}
