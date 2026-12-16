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

func (transition *StateMachineTransition) GetID() string {
	return transition.ID
}

func (transition *StateMachineTransition) SetID(id string) {
	transition.ID = id
}
