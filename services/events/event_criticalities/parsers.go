package event_criticalities

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/leanspace/terraform-provider-leanspace/helper"
	"github.com/leanspace/terraform-provider-leanspace/helper/general_objects"
)

func (eventCriticality *EventCriticalities) ToMap() map[string]any {
	eventCriticalityMap := make(map[string]any)
	eventCriticalityMap["id"] = eventCriticality.ID
	eventCriticalityMap["name"] = eventCriticality.Name
	eventCriticalityMap["created_at"] = eventCriticality.CreatedAt
	eventCriticalityMap["created_by"] = eventCriticality.CreatedBy
	eventCriticalityMap["last_modified_at"] = eventCriticality.LastModifiedAt
	eventCriticalityMap["last_modified_by"] = eventCriticality.LastModifiedBy
	eventCriticalityMap["read_only"] = eventCriticality.ReadOnly
	eventCriticalityMap["tags"] = helper.ParseToMaps(eventCriticality.Tags)
	if eventCriticality.SecurityTags != nil {
		eventCriticalityMap["security_tags"] = eventCriticality.SecurityTags
	}
	return eventCriticalityMap
}

func (eventCriticality *EventCriticalities) FromMap(eventCriticalityMap map[string]any) error {
	if tagSet, ok := eventCriticalityMap["security_tags"].(*schema.Set); ok {
		eventCriticality.SecurityTags = make([]string, tagSet.Len())
		for index, tag := range tagSet.List() {
			eventCriticality.SecurityTags[index] = tag.(string)
		}
	}
	eventCriticality.ID = eventCriticalityMap["id"].(string)
	eventCriticality.Name = eventCriticalityMap["name"].(string)
	eventCriticality.CreatedAt = eventCriticalityMap["created_at"].(string)
	eventCriticality.CreatedBy = eventCriticalityMap["created_by"].(string)
	eventCriticality.LastModifiedAt = eventCriticalityMap["last_modified_at"].(string)
	eventCriticality.LastModifiedBy = eventCriticalityMap["last_modified_by"].(string)
	eventCriticality.ReadOnly = eventCriticalityMap["read_only"].(bool)
	if tags, err := helper.ParseFromMaps[general_objects.KeyValue](eventCriticalityMap["tags"].(*schema.Set).List()); err != nil {
		return err
	} else {
		eventCriticality.Tags = tags
	}
	return nil
}
