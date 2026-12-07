terraform {
  required_providers {
    failingcomponent = {
      source  = "pulumi/failingcomponent"
      version = "59.0.0"
    }
  }
}

resource "failingcomponent_component" "component" {
  lifecycle {
    create_before_destroy = true
  }
}
