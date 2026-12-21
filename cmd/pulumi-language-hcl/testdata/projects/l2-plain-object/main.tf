terraform {
  required_providers {
    plainobject = {
      source  = "pulumi/plainobject"
      version = "66.0.0"
    }
  }
}

resource "plainobject_resource" "res" {
  lifecycle {
    create_before_destroy = true
  }
  non_plain_data = {
    optional = {
      value = "non-plain optional"
    }
    required = {
      value = "non-plain required"
    }
  }
  optional_data = {
    optional = {
      value = "optional optional"
    }
    required = {
      value = "optional required"
    }
  }
  required_data = {
    optional = {
      value = "required optional"
    }
    required = {
      value = "required required"
    }
  }
  data_list {
    optional = {
      value = "list optional"
    }
    required = {
      value = "list required"
    }
  }
  data_map = {
    "key" = {
      optional = {
        value = "map optional"
      }
      required = {
        value = "map required"
      }
    }
  }
}
