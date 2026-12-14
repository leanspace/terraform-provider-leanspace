package state_machine_transitions

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

var stateMachineTransitionTypes = []string{"STREAM_DECODED", "COMMAND_EXECUTION_TIME"}

var stateMachineTransitionSchema = map[string]*schema.Schema{
	"id":                  {Type: schema.TypeString, Computed: true},
	"state_machine_id":    {Type: schema.TypeString, Required: true, ForceNew: true, ValidateFunc: validation.IsUUID},
	"source_state":        {Type: schema.TypeString, Required: true},
	"destination_state":   {Type: schema.TypeString, Required: true},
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
	"state_machine_id":  {Type: schema.TypeString, Required: true, ValidateFunc: validation.IsUUID},
	"source_state":      {Type: schema.TypeString, Optional: true},
	"destination_state": {Type: schema.TypeString, Optional: true},
}
