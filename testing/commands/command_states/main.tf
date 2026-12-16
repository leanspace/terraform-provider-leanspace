terraform {
  required_providers {
    leanspace = {
      source = "leanspace/leanspace"
    }
  }
}

data "leanspace_command_states" "all" {

}

resource "leanspace_command_states" "source" {
  name = "TERRAFORM_SOURCE_STATE"
  tags {
    key   = "Leanspace"
    value = "value2"
  }
}

resource "leanspace_command_states" "destination" {
  name = "TERRAFORM_DESTINATION_STATE"
  tags {
    key   = "Leanspace"
    value = "value1"
  }
}

output "source" {
  value = leanspace_command_states.source
}

output "destination" {
  value = leanspace_command_states.destination
}
