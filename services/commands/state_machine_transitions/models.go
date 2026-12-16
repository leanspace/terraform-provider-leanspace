package state_machine_transitions

type StateMachineTransition struct {
	ID                string `json:"id"`
	StateMachineID    string `json:"stateMachineId"`
	SourceState       string `json:"sourceState"`
	DestinationState  string `json:"destinationState"`
	EventDefinitionID string `json:"eventDefinitionId"`
	Type              string `json:"type"`
	DelayInSeconds    int    `json:"delayInSeconds,omitempty"`
	ReadOnly          bool   `json:"readOnly"`
	CreatedAt         string `json:"createdAt"`
	CreatedBy         string `json:"createdBy"`
	LastModifiedAt    string `json:"lastModifiedAt"`
	LastModifiedBy    string `json:"lastModifiedBy"`
}

// The composite ID is necessary to pass both the state machine ID and transition ID as a single string identifier for ReadPath/UpdatePath/DeletePath operations.
func (transition *StateMachineTransition) GetID() string {
	if transition.StateMachineID == "" {
		return transition.ID
	}
	return CompositeID(transition.StateMachineID, transition.ID)
}
