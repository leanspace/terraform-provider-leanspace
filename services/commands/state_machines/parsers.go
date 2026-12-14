package state_machines

import (
	"encoding/json"
	"io"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func (machine *StateMachine) CustomEncoding(_ []byte, _ bool) (io.Reader, string, error) {
	request := struct {
		Name            string   `json:"name"`
		ReleaseQueueIDs []string `json:"releaseQueueIds,omitempty"`
	}{
		Name:            machine.Name,
		ReleaseQueueIDs: machine.ReleaseQueueIDs,
	}
	body, err := json.Marshal(request)
	if err != nil {
		return nil, "", err
	}
	return strings.NewReader(string(body)), "application/json", nil
}

func (machine *StateMachine) ToMap() map[string]any {
	return map[string]any{
		"id":                machine.ID,
		"name":              machine.Name,
		"release_queue_ids": machine.ReleaseQueueIDs,
		"transition_ids":    machine.TransitionIDs,
		"created_at":        machine.CreatedAt,
		"created_by":        machine.CreatedBy,
		"last_modified_at":  machine.LastModifiedAt,
		"last_modified_by":  machine.LastModifiedBy,
	}
}

func (machine *StateMachine) FromMap(values map[string]any) error {
	machine.ID = values["id"].(string)
	machine.Name = values["name"].(string)
	machine.ReleaseQueueIDs = stringList(values["release_queue_ids"])
	machine.TransitionIDs = stringList(values["transition_ids"])
	machine.CreatedAt = values["created_at"].(string)
	machine.CreatedBy = values["created_by"].(string)
	machine.LastModifiedAt = values["last_modified_at"].(string)
	machine.LastModifiedBy = values["last_modified_by"].(string)
	return nil
}

func stringList(value any) []string {
	var values []string
	switch list := value.(type) {
	case []any:
		for _, item := range list {
			values = append(values, item.(string))
		}
	case *schema.Set:
		for _, item := range list.List() {
			values = append(values, item.(string))
		}
	case []string:
		values = list
	}
	return values
}
