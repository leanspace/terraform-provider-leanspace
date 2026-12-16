package state_machine_transitions

import (
	"fmt"

	"github.com/leanspace/terraform-provider-leanspace/provider"
)

var StateMachineTransitionDataType = provider.DataSourceType[StateMachineTransition, *StateMachineTransition]{
	ResourceIdentifier: "leanspace_commands_state_machine_transitions",
	Path:               "commands-repository/state-machines",
	CreatePath:         createTransitionPath,
	ReadPath:           readTransitionPath,
	UpdatePath:         readTransitionPath,
	DeletePath:         readTransitionPath,
	Schema:             stateMachineTransitionSchema,
	FilterSchema:       stateMachineTransitionFilterSchema,
}

const basePath = "commands-repository/state-machines"

func createTransitionPath(transition *StateMachineTransition) string {
	return fmt.Sprintf("%s/%s/transitions", basePath, transition.StateMachineID)
}

func readTransitionPath(transition *StateMachineTransition) string {
	return transitionPath(transition.StateMachineID, transition.ID)
}

func transitionPath(stateMachineID, transitionID string) string {
	return fmt.Sprintf("%s/%s/transitions/%s", basePath, stateMachineID, transitionID)
}
