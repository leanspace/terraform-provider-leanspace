package state_machines

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

var stateMachineSchema = map[string]*schema.Schema{
	"id":                {Type: schema.TypeString, Computed: true},
	"name":              {Type: schema.TypeString, Required: true},
	"release_queue_ids": {Type: schema.TypeList, Optional: true, Elem: &schema.Schema{Type: schema.TypeString, ValidateFunc: validation.IsUUID}},
	"transition_ids":    {Type: schema.TypeList, Computed: true, Elem: &schema.Schema{Type: schema.TypeString}},
	"created_at":        {Type: schema.TypeString, Computed: true},
	"created_by":        {Type: schema.TypeString, Computed: true},
	"last_modified_at":  {Type: schema.TypeString, Computed: true},
	"last_modified_by":  {Type: schema.TypeString, Computed: true},
}

var stateMachineFilterSchema = map[string]*schema.Schema{
	"release_queue_ids": {Type: schema.TypeList, Optional: true, Elem: &schema.Schema{Type: schema.TypeString, ValidateFunc: validation.IsUUID}},
	"query":             {Type: schema.TypeString, Optional: true},
}
