package pass_scheduling_configuration

import (
	"github.com/leanspace/terraform-provider-leanspace/provider"
)

var PassSchedulingConfigurationType = provider.DataSourceType[PassSchedulingConfiguration, *PassSchedulingConfiguration]{
	ResourceIdentifier: "leanspace_pass_scheduling_configuration",
	Path:               path,
	Schema:             passSchedulingConfigurationSchema,
	FilterSchema:       passSchedulingConfigurationFilterSchema,
	ReadPath: func(_ *PassSchedulingConfiguration) string {
		return path
	},
	UpdatePath: func(_ *PassSchedulingConfiguration) string {
		return path
	},
	CreateFunction: CreatePassSchedulingConfiguration,
	DeleteFunction: DeletePassSchedulingConfiguration,
	IsUnique:       true,
}

var path = "passes-repository/passes/scheduling-configurations"
