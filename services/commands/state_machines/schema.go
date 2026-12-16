package state_machines

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/leanspace/terraform-provider-leanspace/helper"
)

var stateMachineInnerTransitionSchema = map[string]*schema.Schema{
	"id":                  {Type: schema.TypeString, Computed: true},
	"source_state":        {Type: schema.TypeString, Computed: true},
	"destination_state":   {Type: schema.TypeString, Computed: true},
	"event_definition_id": {Type: schema.TypeString, Computed: true},
	"created_at":          {Type: schema.TypeString, Computed: true},
	"created_by":          {Type: schema.TypeString, Computed: true},
	"last_modified_at":    {Type: schema.TypeString, Computed: true},
	"last_modified_by":    {Type: schema.TypeString, Computed: true},
}

var stateMachineSchema = map[string]*schema.Schema{
	"id":                {Type: schema.TypeString, Computed: true},
	"name":              {Type: schema.TypeString, Required: true},
	"release_queue_ids": {Type: schema.TypeList, Optional: true, Elem: &schema.Schema{Type: schema.TypeString, ValidateFunc: validation.IsUUID}},
	"transitions":       {Type: schema.TypeList, Computed: true, Elem: &schema.Resource{Schema: stateMachineInnerTransitionSchema}},
	"created_at":        {Type: schema.TypeString, Computed: true},
	"created_by":        {Type: schema.TypeString, Computed: true},
	"last_modified_at":  {Type: schema.TypeString, Computed: true},
	"last_modified_by":  {Type: schema.TypeString, Computed: true},
}

var stateMachineFilterSchema = map[string]*schema.Schema{
	"ids": {
		Type:        schema.TypeList,
		Optional:    true,
		Elem:        &schema.Schema{Type: schema.TypeString, ValidateFunc: validation.IsUUID},
		Description: "Only returns State Machines whose id matches one of the provided values.",
	},
	"release_queue_ids": {
		Type:        schema.TypeList,
		Optional:    true,
		Elem:        &schema.Schema{Type: schema.TypeString, ValidateFunc: validation.IsUUID},
		Description: "Only returns State Machines whose releaseQueueIds matches one of the provided values.",
	},
	"query": {
		Type:        schema.TypeString,
		Optional:    true,
		Description: "Search by name. Search is not case sensitive and supports partial values or wildcards.",
	},
	"created_bys": {
		Type:        schema.TypeList,
		Optional:    true,
		Elem:        &schema.Schema{Type: schema.TypeString, ValidateFunc: validation.IsUUID},
		Description: "Filter on the user who created the State Machine. Provide the UUID of a Member or Service Account.",
	},
	"last_modified_bys": {
		Type:        schema.TypeList,
		Optional:    true,
		Elem:        &schema.Schema{Type: schema.TypeString, ValidateFunc: validation.IsUUID},
		Description: "Filter on the user who last modified the State Machine. Provide the UUID of a Member or Service Account.",
	},
	"from_created_at": {
		Type:         schema.TypeString,
		Optional:     true,
		ValidateFunc: helper.IsValidTimeDateOrTimestamp,
		Description:  "Only returns State Machines created at or after this ISO-8601 timestamp.",
	},
	"to_created_at": {
		Type:         schema.TypeString,
		Optional:     true,
		ValidateFunc: helper.IsValidTimeDateOrTimestamp,
		Description:  "Only returns State Machines created at or before this ISO-8601 timestamp.",
	},
	"from_last_modified_at": {
		Type:         schema.TypeString,
		Optional:     true,
		ValidateFunc: helper.IsValidTimeDateOrTimestamp,
		Description:  "Only returns State Machines last modified at or after this ISO-8601 timestamp.",
	},
	"to_last_modified_at": {
		Type:         schema.TypeString,
		Optional:     true,
		ValidateFunc: helper.IsValidTimeDateOrTimestamp,
		Description:  "Only returns State Machines last modified at or before this ISO-8601 timestamp.",
	},
}
