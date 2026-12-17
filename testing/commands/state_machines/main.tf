terraform {
  required_providers {
    leanspace = {
      source = "leanspace/leanspace"
    }
  }
}

variable "release_queue_ids" {
  type        = list(string)
  description = "The IDs of existing release queues."
}

data "leanspace_commands_state_machines" "all" {
  filters {
    release_queue_ids = []
    query             = ""
    page              = 0
    size              = 10
    sort              = ["name,asc"]
  }
}

resource "leanspace_commands_state_machines" "state_machine_no_release_queues" {
  name              = "Terraform State Machine without Release Queues"
  release_queue_ids = []
}

resource "leanspace_commands_state_machines" "state_machine_with_release_queues" {
  name              = "Terraform State Machine with Release Queues"
  release_queue_ids = var.release_queue_ids
}

output "test_state_machine" {
  value = leanspace_commands_state_machines.state_machine_with_release_queues
}
