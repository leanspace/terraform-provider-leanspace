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
  name = "TERRAFORM_STATE_SOURCE"
  tags {
    key   = "Leanspace"
    value = "value2"
  }
}

resource "leanspace_command_states" "destination" {
  name = "TERRAFORM_STATE_DESTINATION"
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
