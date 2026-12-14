package state_machine_transitions

import (
	"encoding/json"
	"io"
	"strings"
)

func (transition *StateMachineTransition) CustomEncoding(_ []byte, _ bool) (io.Reader, string, error) {
	request := map[string]any{
		"type":              transition.Type,
		"sourceState":       transition.SourceState,
		"destinationState":  transition.DestinationState,
		"eventDefinitionId": transition.EventDefinitionID,
	}
	if transition.Type == "COMMAND_EXECUTION_TIME" {
		request["delayInSeconds"] = transition.DelayInSeconds
	}
	body, err := json.Marshal(request)
	if err != nil {
		return nil, "", err
	}
	return strings.NewReader(string(body)), "application/json", nil
}

func (transition *StateMachineTransition) ToMap() map[string]any {
	return map[string]any{
		"id":                  transition.ID,
		"state_machine_id":    transition.StateMachineID,
		"source_state":        transition.SourceState,
		"destination_state":   transition.DestinationState,
		"event_definition_id": transition.EventDefinitionID,
		"type":                transition.Type,
		"delay_in_seconds":    transition.DelayInSeconds,
		"read_only":           transition.ReadOnly,
		"created_at":          transition.CreatedAt,
		"created_by":          transition.CreatedBy,
		"last_modified_at":    transition.LastModifiedAt,
		"last_modified_by":    transition.LastModifiedBy,
	}
}

func (transition *StateMachineTransition) FromMap(values map[string]any) error {
	transition.ID = values["id"].(string)
	transition.StateMachineID = values["state_machine_id"].(string)
	transition.SourceState = values["source_state"].(string)
	transition.DestinationState = values["destination_state"].(string)
	transition.EventDefinitionID = values["event_definition_id"].(string)
	transition.Type = values["type"].(string)
	transition.DelayInSeconds = values["delay_in_seconds"].(int)
	transition.ReadOnly = values["read_only"].(bool)
	transition.CreatedAt = values["created_at"].(string)
	transition.CreatedBy = values["created_by"].(string)
	transition.LastModifiedAt = values["last_modified_at"].(string)
	transition.LastModifiedBy = values["last_modified_by"].(string)
	return nil
}
