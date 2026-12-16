package state_machines

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/leanspace/terraform-provider-leanspace/helper"
)

func (machine *StateMachine) ToMap() map[string]any {
	resourceMap := make(map[string]any)
	resourceMap["id"] = machine.ID
	resourceMap["name"] = machine.Name
	resourceMap["release_queue_ids"] = machine.ReleaseQueueIDs
	transitions := make([]map[string]any, len(machine.Transitions))
	for index := range machine.Transitions {
		transitions[index] = machine.Transitions[index].ToMap()
	}
	resourceMap["transitions"] = transitions
	resourceMap["created_at"] = machine.CreatedAt
	resourceMap["created_by"] = machine.CreatedBy
	resourceMap["last_modified_at"] = machine.LastModifiedAt
	resourceMap["last_modified_by"] = machine.LastModifiedBy
	return resourceMap
}

func (transition StateMachineInnerTransition) ToMap() map[string]any {
	return map[string]any{
		"id":                  transition.ID,
		"source_state":        transition.SourceState,
		"destination_state":   transition.DestinationState,
		"event_definition_id": transition.EventDefinitionID,
		"created_at":          transition.CreatedAt,
		"created_by":          transition.CreatedBy,
		"last_modified_at":    transition.LastModifiedAt,
		"last_modified_by":    transition.LastModifiedBy,
	}
}

func (machine *StateMachine) FromMap(resourceMap map[string]any) error {
	machine.ID = resourceMap["id"].(string)
	machine.Name = resourceMap["name"].(string)
	machine.ReleaseQueueIDs = make([]string, resourceMap["release_queue_ids"].(*schema.Set).Len())
	for index, value := range resourceMap["release_queue_ids"].(*schema.Set).List() {
		machine.ReleaseQueueIDs[index] = value.(string)
	}
	if transitions, err := helper.ParseFromMaps[StateMachineInnerTransition](resourceMap["transitions"].(*schema.Set).List()); err != nil {
		return err
	} else {
		machine.Transitions = transitions
	}
	machine.CreatedAt = resourceMap["created_at"].(string)
	machine.CreatedBy = resourceMap["created_by"].(string)
	machine.LastModifiedAt = resourceMap["last_modified_at"].(string)
	machine.LastModifiedBy = resourceMap["last_modified_by"].(string)
	return nil
}

func (transition *StateMachineInnerTransition) FromMap(resourceMap map[string]any) error {
	transition.ID = resourceMap["id"].(string)
	transition.SourceState = resourceMap["source_state"].(string)
	transition.DestinationState = resourceMap["destination_state"].(string)
	transition.EventDefinitionID = resourceMap["event_definition_id"].(string)
	transition.CreatedAt = resourceMap["created_at"].(string)
	transition.CreatedBy = resourceMap["created_by"].(string)
	transition.LastModifiedAt = resourceMap["last_modified_at"].(string)
	transition.LastModifiedBy = resourceMap["last_modified_by"].(string)
	return nil
}
