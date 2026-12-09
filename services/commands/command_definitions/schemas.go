package command_definitions

import (
	"github.com/leanspace/terraform-provider-leanspace/helper"
	"github.com/leanspace/terraform-provider-leanspace/helper/general_objects"
	"github.com/leanspace/terraform-provider-leanspace/provider"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

var commandDefinitionSchema = provider.WithSecurityTagsSchema(map[string]*schema.Schema{
	"id": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"node_id": {
		Type:         schema.TypeString,
		Required:     true,
		ForceNew:     true,
		ValidateFunc: validation.IsUUID,
	},
	"name": {
		Type:     schema.TypeString,
		Required: true,
	},
	"description": {
		Type:     schema.TypeString,
		Optional: true,
	},
	"identifier": {
		Type:     schema.TypeString,
		Optional: true,
	},
	"encoding": singleBlock(false, map[string]*schema.Schema{
		"endianness": requiredEnum("BE", "LE"),
	}),
	"argument_tree": argumentTreeSchema(4),
	"metadata": {
		Type:     schema.TypeSet,
		Optional: true,
		Elem: &schema.Resource{
			Schema: metadataSchema,
		},
	},
	"arguments": {
		Type:     schema.TypeSet,
		Optional: true,
		Elem: &schema.Resource{
			Schema: argumentSchema,
		},
	},
	"created_at": {
		Type:        schema.TypeString,
		Computed:    true,
		Description: "When it was created",
	},
	"created_by": {
		Type:        schema.TypeString,
		Computed:    true,
		Description: "Who created it",
	},
	"last_modified_at": {
		Type:        schema.TypeString,
		Computed:    true,
		Description: "When it was last modified",
	},
	"last_modified_by": {
		Type:        schema.TypeString,
		Computed:    true,
		Description: "Who modified it the last",
	},
})

func requiredEnum(values ...string) *schema.Schema {
	return &schema.Schema{Type: schema.TypeString, Required: true, ValidateFunc: validation.StringInSlice(values, false), Description: helper.AllowedValuesToDescription(values)}
}

func singleBlock(required bool, fields map[string]*schema.Schema) *schema.Schema {
	return &schema.Schema{Type: schema.TypeList, Required: required, Optional: !required, MaxItems: 1, Elem: &schema.Resource{Schema: fields}}
}

func argumentTreeSchema(remainingLevels int) *schema.Schema {
	fields := map[string]*schema.Schema{
		"id":                 {Type: schema.TypeString, Computed: true},
		"name":               {Type: schema.TypeString, Required: true},
		"description":        {Type: schema.TypeString, Optional: true, Description: "Description of this argument tree entry."},
		"identifier":         {Type: schema.TypeString, Optional: true},
		"argument_tree_type": requiredEnum("LEAF", "EMBEDDED"),
		"attributes":         singleBlock(false, general_objects.DefinitionAttributeSchema([]string{"STRUCTURE", "GEOPOINT", "TLE"}, nil, false)),
		"applicable_when": singleBlock(false, map[string]*schema.Schema{
			"argument_identifier": {Type: schema.TypeString, Required: true},
			"values":              {Type: schema.TypeList, Required: true, MinItems: 1, Elem: &schema.Schema{Type: schema.TypeString}, Description: "Values are interpreted using the referenced leaf's attribute type."},
		}),
		"encoding": singleBlock(false, map[string]*schema.Schema{
			"data_type": requiredEnum("INT", "UINT", "DECIMAL", "TEXT", "BOOLEAN", "BINARY"),
			"length": singleBlock(true, map[string]*schema.Schema{
				"type":                requiredEnum("PLAIN", "REFERENCE"),
				"unit":                requiredEnum("BITS", "BYTES"),
				"value":               {Type: schema.TypeInt, Optional: true, ValidateFunc: validation.IntBetween(1, 2147483647), Description: "Positive length for PLAIN encoding."},
				"argument_identifier": {Type: schema.TypeString, Optional: true, Description: "Identifier of the numeric leaf supplying a REFERENCE length."},
			}),
		}),
	}
	if remainingLevels > 1 {
		fields["argument_tree_type"] = requiredEnum("NODE", "LEAF", "EMBEDDED")
		fields["leafs"] = argumentTreeSchema(remainingLevels - 1)
	}
	return &schema.Schema{Type: schema.TypeSet, Optional: true, Elem: &schema.Resource{Schema: fields}, Description: "Command argument tree entries. NODE entries contain children and LEAF entries contain attributes."}
}

var metadataSchema = map[string]*schema.Schema{
	"id": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"name": {
		Type:     schema.TypeString,
		Required: true,
	},
	"description": {
		Type:     schema.TypeString,
		Optional: true,
	},
	"attributes": {
		Type:     schema.TypeList,
		Required: true,
		MinItems: 1,
		MaxItems: 1,
		Elem: &schema.Resource{
			Schema: general_objects.ValueAttributeSchema([]string{"ENUM", "STRUCTURE", "GEOPOINT", "TLE", "BINARY", "ARRAY"}),
		},
	},
}

var argumentSchema = map[string]*schema.Schema{
	"id": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"name": {
		Type:     schema.TypeString,
		Required: true,
	},
	"identifier": {
		Type:     schema.TypeString,
		Optional: true,
	},
	"description": {
		Type:     schema.TypeString,
		Optional: true,
	},
	"attributes": {
		Type:     schema.TypeList,
		Required: true,
		MinItems: 1,
		MaxItems: 1,
		Elem: &schema.Resource{
			Schema: general_objects.DefinitionAttributeSchema(
				[]string{"STRUCTURE", "GEOPOINT", "TLE"}, // attribute types not allowed in command definition attributes
				nil,                                      // All fields are used
				false,                                    // Does not force recreation if the type changes
			),
		},
	},
}

var dataSourceFilterSchema = map[string]*schema.Schema{
	"ids": {
		Type:     schema.TypeList,
		Optional: true,
		Elem: &schema.Schema{
			Type:         schema.TypeString,
			ValidateFunc: validation.IsUUID,
		},
	},
	"node_ids": {
		Type:     schema.TypeList,
		Optional: true,
		Elem: &schema.Schema{
			Type:         schema.TypeString,
			ValidateFunc: validation.IsUUID,
		},
	},
	"node_types": {
		Type:     schema.TypeList,
		Optional: true,
		Elem: &schema.Schema{
			Type: schema.TypeString,
		},
		Description: "Filter on the Node type. Allowed values : GROUP, ASSET, COMPONENT",
	},
	"node_kinds": {
		Type:     schema.TypeList,
		Optional: true,
		Elem: &schema.Schema{
			Type: schema.TypeString,
		},
		Description: "Filter on the Node kind. Allowed values : GENERIC, SATELLITE, GROUND_STATION",
	},
	"with_arguments_and_metadata": {
		Type:     schema.TypeBool,
		Optional: true,
	},
	"query": {
		Type:        schema.TypeString,
		Optional:    true,
		Description: "Search by name or description",
	},
	"created_bys": {
		Type:     schema.TypeList,
		Optional: true,
		Elem: &schema.Schema{
			Type:         schema.TypeString,
			ValidateFunc: validation.IsUUID,
		},
		Description: "Filter on the user who created the Node. If you have no wish to use this field as a filter, either provide a null value or remove the field.",
	},
}
