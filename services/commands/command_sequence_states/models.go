package command_sequence_states

type CommandSequenceState struct {
	SecurityTags   []string `json:"-"`
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	ReadOnly       bool     `json:"readOnly"`
	CreatedAt      string   `json:"createdAt"`
	CreatedBy      string   `json:"createdBy"`
	LastModifiedAt string   `json:"lastModifiedAt"`
	LastModifiedBy string   `json:"lastModifiedBy"`
}

func (state *CommandSequenceState) GetID() string { return state.ID }

func (state *CommandSequenceState) GetSecurityTags() []string { return state.SecurityTags }

func (state *CommandSequenceState) SetSecurityTags(tags []string) { state.SecurityTags = tags }
