terraform {
  required_providers {
    array-or-any = {
      source  = "pulumi/array-or-any"
      version = "64.0.0"
    }
  }
}

resource "array-or-any_object_list" "objectList" {
  lifecycle {
    create_before_destroy = true
  }
  values = [{
    "itemName" = "first"
    }, {
    "itemName" = "second"
  }]
}
resource "array-or-any_object_list" "objectAny" {
  lifecycle {
    create_before_destroy = true
  }
  values = {
    "any" = true
  }
}
