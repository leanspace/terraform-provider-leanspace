package state_machine_transitions

import (
	"fmt"
	"strings"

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

const compositeIDSeparator = ":"

// CompositeID generates a composite ID for a state machine transition using the format <stateMachineID>:<transitionID>.
// The composite ID is necessary to pass both the state machine ID and transition ID as a single string identifier for ReadPath/UpdatePath/DeletePath operations.
func CompositeID(stateMachineID, transitionID string) string {
	return stateMachineID + compositeIDSeparator + transitionID
}

func ParseCompositeID(id string) (string, string, error) {
	stateMachineID, transitionID, found := strings.Cut(id, compositeIDSeparator)
	if !found || stateMachineID == "" || transitionID == "" || strings.Contains(transitionID, compositeIDSeparator) {
		return "", "", fmt.Errorf("invalid state machine transition ID %q: expected <stateMachineId>%s<transitionId>", id, compositeIDSeparator)
	}
	return stateMachineID, transitionID, nil
}

func createTransitionPath(transition *StateMachineTransition) string {
	return fmt.Sprintf("commands-repository/state-machines/%s/transitions", transition.StateMachineID)
}

func readTransitionPath(id string) string {
	stateMachineID, transitionID, err := ParseCompositeID(id)
	if err != nil {
		return "commands-repository/state-machines/" + id + "/transitions"
	}
	return transitionPath(stateMachineID, transitionID)
}

func transitionPath(stateMachineID, transitionID string) string {
	return fmt.Sprintf("commands-repository/state-machines/%s/transitions/%s", stateMachineID, transitionID)
}
