variable "command_state_machine_id" {
  type        = string
  description = "The ID of the state machine whose transitions should be listed."
}

data "leanspace_commands_state_machine_transitions" "all" {
  filters {
    ids                   = []
    types                 = []
    state_machine_id      = var.command_state_machine_id
    source_states         = []
    destination_states    = []
    event_definition_ids  = []
    created_bys           = []
    last_modified_bys     = []
    from_created_at       = null
    to_created_at         = null
    from_last_modified_at = null
    to_last_modified_at   = null
    page                  = 0
    size                  = 10
    sort                  = ["id,asc"]
  }
}
