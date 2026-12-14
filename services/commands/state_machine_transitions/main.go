package state_machine_transitions

import (
	"fmt"
	"strings"

	"github.com/leanspace/terraform-provider-leanspace/provider"
)

var StateMachineTransitionDataType = provider.DataSourceType[StateMachineTransition, *StateMachineTransition]{
	ResourceIdentifier: "leanspace_state_machine_transitions",
	Path:               "commands-repository/state-machines",
	CreatePath:         createTransitionPath,
	ReadPath:           readTransitionPath,
	UpdatePath:         updateTransitionPath,
	DeletePath:         deleteTransitionPath,
	Schema:             stateMachineTransitionSchema,
	FilterSchema:       stateMachineTransitionFilterSchema,
}

const compositeIDSeparator = ":"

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

func updateTransitionPath(id string) string { return readTransitionPath(id) }
func deleteTransitionPath(id string) string { return readTransitionPath(id) }

func transitionPath(stateMachineID, transitionID string) string {
	return fmt.Sprintf("commands-repository/state-machines/%s/transitions/%s", stateMachineID, transitionID)
}
