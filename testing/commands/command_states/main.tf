terraform {
  required_providers {
    leanspace = {
      source = "leanspace/leanspace"
    }
  }
}

data "leanspace_command_states" "all" {

}

resource "leanspace_command_states" "created" {
  security_tags = ["terraform_mission"]
  name          = "TERRAFORM_STATE"
  tags {
    key   = "Team"
    value = "Buzz"
  }
}

output "created" {
  value = leanspace_command_states.created
}