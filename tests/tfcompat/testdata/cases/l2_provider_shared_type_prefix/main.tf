# The "simple" and "simple-beta" providers both serve the "simple_*" types.
# Each provider has its own prefix, so the outputs show which provider served
# each block.
terraform {
  required_providers {
    simple = {
      source = "hashicorp/simple"
    }
    simple-beta = {
      source = "hashicorp/simple-beta"
    }
  }
}

provider "simple" {
  prefix = "ga"
}

provider "simple-beta" {
  prefix = "beta"
}

resource "simple_resource" "beta" {
  provider  = simple-beta
  input_one = "x"
  input_two = true
}

resource "simple_resource" "ga" {
  input_one = "x"
  input_two = true
}

output "beta" {
  value = simple_resource.beta.prefix_result
}

output "ga" {
  value = simple_resource.ga.prefix_result
}
