terraform {
  required_providers {
    leanspace = {
      source = "leanspace/leanspace"
    }
  }
}

variable "state_machine_id" {
  type        = string
  description = "The ID of the state machine that owns the transition."
}

variable "stream_decoded_event_definition_id" {
  type        = string
  description = "The ID of an existing STREAM_DECODED event definition."
}

variable "command_execution_time_event_definition_id" {
  type        = string
  description = "The ID of an existing COMMAND_EXECUTION_TIME event definition."
}

variable "source_state" {
  type        = string
  description = "The name of an existing command state used as the source transition ."
}

variable "destination_state" {
  type        = string
  description = "The name of an existing command state used as the destination transition ."
}

data "leanspace_state_machine_transitions" "all" {
  filters {
    state_machine_id  = var.state_machine_id
    source_state      = var.source_state
    destination_state = var.destination_state
    page              = 0
    size              = 10
    sort              = ["id,asc"]
  }
}

resource "leanspace_state_machine_transitions" "command_execution_time_transition" {
  state_machine_id    = var.state_machine_id
  source_state        = var.source_state
  destination_state   = var.destination_state
  event_definition_id = var.command_execution_time_event_definition_id
  delay_in_seconds    = 1
  type                = "COMMAND_EXECUTION_TIME"
}

resource "leanspace_state_machine_transitions" "stream_decoded_transition" {
  state_machine_id    = var.state_machine_id
  source_state        = var.source_state
  destination_state   = var.destination_state
  event_definition_id = var.stream_decoded_event_definition_id
  type                = "STREAM_DECODED"
}

output "test_command_execution_time_transition" {
  value = leanspace_state_machine_transitions.command_execution_time_transition
}

output "test_stream_decoded_transition" {
  value = leanspace_state_machine_transitions.stream_decoded_transition
}
