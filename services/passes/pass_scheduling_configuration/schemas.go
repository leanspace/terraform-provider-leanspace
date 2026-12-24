package pass_scheduling_configuration

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var passSchedulingConfigurationSchema = map[string]*schema.Schema{
	"pre_pass_offset_in_millisecond": {
		Type:     schema.TypeFloat,
		Required: true,
	},
	"post_pass_offset_in_millisecond": {
		Type:     schema.TypeFloat,
		Required: true,
	},
}

var passSchedulingConfigurationFilterSchema = map[string]*schema.Schema{
	"pre_pass_offset_in_millisecond": {
		Type:     schema.TypeFloat,
		Computed: true,
	},
	"post_pass_offset_in_millisecond": {
		Type:     schema.TypeFloat,
		Computed: true,
	},
}
