package state_machines

import "github.com/leanspace/terraform-provider-leanspace/provider"

var StateMachineDataType = provider.DataSourceType[StateMachine, *StateMachine]{
	ResourceIdentifier: "leanspace_commands_state_machines",
	Path:               "commands-repository/state-machines",
	Schema:             stateMachineSchema,
	FilterSchema:       stateMachineFilterSchema,
}
