variable "state_machine_id" {
  type        = string
  description = "The ID of the state machine whose transitions should be listed."
}

data "leanspace_state_machine_transitions" "all" {
  filters {
    state_machine_id  = var.state_machine_id
    source_state      = ""
    destination_state = ""
    page              = 0
    size              = 10
    sort              = ["id,asc"]
  }
}
