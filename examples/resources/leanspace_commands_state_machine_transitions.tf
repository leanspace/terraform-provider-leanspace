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
  description = "The name of an existing command state used as the transition source."
}

variable "destination_state" {
  type        = string
  description = "The name of an existing command state used as the transition destination."
}

resource "leanspace_commands_state_machine_transitions" "stream_decoded" {
  state_machine_id    = leanspace_commands_state_machines.test.id
  source_state        = var.source_state
  destination_state   = var.destination_state
  event_definition_id = var.stream_decoded_event_definition_id
  type                = "STREAM_DECODED"
}

resource "leanspace_commands_state_machine_transitions" "command_execution_time" {
  state_machine_id    = leanspace_commands_state_machines.test.id
  source_state        = var.source_state
  destination_state   = var.destination_state
  event_definition_id = var.command_execution_time_event_definition_id
  delay_in_seconds    = 1
  type                = "COMMAND_EXECUTION_TIME"
}
