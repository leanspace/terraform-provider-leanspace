package state_machines

type StateMachine struct {
	ID              string                        `json:"id"`
	Name            string                        `json:"name"`
	ReleaseQueueIDs []string                      `json:"releaseQueueIds,omitempty"`
	Transitions     []StateMachineInnerTransition `json:"transitions,omitempty"`
	CreatedAt       string                        `json:"createdAt"`
	CreatedBy       string                        `json:"createdBy"`
	LastModifiedAt  string                        `json:"lastModifiedAt"`
	LastModifiedBy  string                        `json:"lastModifiedBy"`
}

type StateMachineInnerTransition struct {
	ID                string `json:"id"`
	SourceState       string `json:"sourceState"`
	DestinationState  string `json:"destinationState"`
	EventDefinitionID string `json:"eventDefinitionId"`
	CreatedAt         string `json:"createdAt"`
	CreatedBy         string `json:"createdBy"`
	LastModifiedAt    string `json:"lastModifiedAt"`
	LastModifiedBy    string `json:"lastModifiedBy"`
}

func (machine *StateMachine) GetID() string { return machine.ID }
