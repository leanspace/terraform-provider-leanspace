package state_machines

type StateMachine struct {
	ID              string                            `json:"id"`
	Name            string                            `json:"name"`
	ReleaseQueueIDs []string                          `json:"releaseQueueIds,omitempty"`
	TransitionIDs   []string                          `json:"transitionIds,omitempty"`
	Transitions     []StateMachineTransitionReference `json:"transitions,omitempty"`
	CreatedAt       string                            `json:"createdAt"`
	CreatedBy       string                            `json:"createdBy"`
	LastModifiedAt  string                            `json:"lastModifiedAt"`
	LastModifiedBy  string                            `json:"lastModifiedBy"`
}

type StateMachineTransitionReference struct {
	ID string `json:"id"`
}

func (machine *StateMachine) GetID() string { return machine.ID }

func (machine *StateMachine) PostUnmarshallProcess() error {
	if machine.TransitionIDs == nil && machine.Transitions != nil {
		machine.TransitionIDs = make([]string, len(machine.Transitions))
		for index, transition := range machine.Transitions {
			machine.TransitionIDs[index] = transition.ID
		}
	}
	return nil
}
