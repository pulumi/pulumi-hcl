terraform {
  component {
    name = "Wrapper"
  }
  package {
    name    = "nested-failure"
    version = "63.0.0"
  }
  required_providers {
    failingcomponent = {
      source  = "pulumi/failingcomponent"
      version = "59.0.0"
    }
  }
}

resource "failingcomponent_component" "inner" {}
