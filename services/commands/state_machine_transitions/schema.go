package state_machine_transitions

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/leanspace/terraform-provider-leanspace/helper"
)

var stateMachineTransitionTypes = []string{"STREAM_DECODED", "COMMAND_EXECUTION_TIME"}

var stateMachineTransitionSchema = map[string]*schema.Schema{
	"id":                  {Type: schema.TypeString, Computed: true},
	"state_machine_id":    {Type: schema.TypeString, Required: true, ForceNew: true, ValidateFunc: validation.IsUUID},
	"source_state":        {Type: schema.TypeString, Required: true, ValidateFunc: helper.IsValidStateName},
	"destination_state":   {Type: schema.TypeString, Required: true, ValidateFunc: helper.IsValidStateName},
	"event_definition_id": {Type: schema.TypeString, Required: true, ValidateFunc: validation.IsUUID},
	"type":                {Type: schema.TypeString, Required: true, ValidateFunc: validation.StringInSlice(stateMachineTransitionTypes, false)},
	"delay_in_seconds":    {Type: schema.TypeInt, Optional: true},
	"read_only":           {Type: schema.TypeBool, Computed: true},
	"created_at":          {Type: schema.TypeString, Computed: true},
	"created_by":          {Type: schema.TypeString, Computed: true},
	"last_modified_at":    {Type: schema.TypeString, Computed: true},
	"last_modified_by":    {Type: schema.TypeString, Computed: true},
}

var stateMachineTransitionFilterSchema = map[string]*schema.Schema{
	"ids": {Type: schema.TypeList, Optional: true, Elem: &schema.Schema{Type: schema.TypeString, ValidateFunc: validation.IsUUID}},
	"types": {Type: schema.TypeList, Optional: true, Elem: &schema.Schema{Type: schema.TypeString,
		ValidateFunc: validation.StringInSlice(stateMachineTransitionTypes, false),
		Description:  helper.AllowedValuesToDescription(stateMachineTransitionTypes),
	}},
	"state_machine_id":     {Type: schema.TypeString, Required: true, ValidateFunc: validation.IsUUID},
	"source_states":        {Type: schema.TypeList, Optional: true, Elem: &schema.Schema{Type: schema.TypeString, ValidateFunc: helper.IsValidStateName}},
	"destination_states":   {Type: schema.TypeList, Optional: true, Elem: &schema.Schema{Type: schema.TypeString, ValidateFunc: helper.IsValidStateName}},
	"event_definition_ids": {Type: schema.TypeList, Optional: true, Elem: &schema.Schema{Type: schema.TypeString, ValidateFunc: validation.IsUUID}},
	"created_bys": {
		Type:     schema.TypeList,
		Optional: true,
		Elem: &schema.Schema{
			Type:         schema.TypeString,
			ValidateFunc: validation.IsUUID,
		},
		Description: "Filter on the user who created the State Machine Transition. If you have no wish to use this field as a filter, either provide a null value or remove the field.",
	},
	"last_modified_bys": {
		Type:     schema.TypeList,
		Optional: true,
		Elem: &schema.Schema{
			Type:         schema.TypeString,
			ValidateFunc: validation.IsUUID,
		},
		Description: "Filter on the user who last modified the State Machine Transition. If you have no wish to use this field as a filter, either provide a null value or remove the field.",
	},
	"from_created_at": {
		Type:         schema.TypeString,
		Optional:     true,
		ValidateFunc: helper.IsValidTimeDateOrTimestamp,
		Description:  "Filter on the State Machine Transition creation date. State Machine Transitions with a creation date greater or equals than the filter value will be selected (if they are not excluded by other filters). If you have no wish to use this field as a filter, either provide a null value or remove the field.",
	},
	"to_created_at": {
		Type:         schema.TypeString,
		Optional:     true,
		ValidateFunc: helper.IsValidTimeDateOrTimestamp,
		Description:  "Filter on the State Machine Transition creation date. State Machine Transitions with a creation date lower or equals than the filter value will be selected (if they are not excluded by other filters). If you have no wish to use this field as a filter, either provide a null value or remove the field.",
	},
	"from_last_modified_at": {
		Type:         schema.TypeString,
		Optional:     true,
		ValidateFunc: helper.IsValidTimeDateOrTimestamp,
		Description:  "Filter on the State Machine Transition last modification date. State Machine Transitions with a last modification date greater or equals than the filter value will be selected (if they are not excluded by other filters). If you have no wish to use this field as a filter, either provide a null value or remove the field.",
	},
	"to_last_modified_at": {
		Type:         schema.TypeString,
		Optional:     true,
		ValidateFunc: helper.IsValidTimeDateOrTimestamp,
		Description:  "Filter on the State Machine Transition last modification date. State Machine Transitions with a last modification date lower or equals than the filter value will be selected (if they are not excluded by other filters). If you have no wish to use this field as a filter, either provide a null value or remove the field.",
	},
}
