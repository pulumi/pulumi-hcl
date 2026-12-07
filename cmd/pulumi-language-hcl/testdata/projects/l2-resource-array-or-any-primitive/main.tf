terraform {
  required_providers {
    array-or-any = {
      source  = "pulumi/array-or-any"
      version = "64.0.0"
    }
  }
}

resource "array-or-any_string_list" "stringList" {
  lifecycle {
    create_before_destroy = true
  }
  values = ["a", "b", "c"]
}
resource "array-or-any_string_list" "stringAny" {
  lifecycle {
    create_before_destroy = true
  }
  values = {
    "any" = true
  }
}
