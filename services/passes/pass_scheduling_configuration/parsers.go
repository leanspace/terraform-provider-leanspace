package pass_scheduling_configuration

func (passSchedulingConfiguration *PassSchedulingConfiguration) ToMap() map[string]any {
	passSchedulingConfigurationMap := make(map[string]any)
	passSchedulingConfigurationMap["pre_pass_offset_in_millisecond"] = passSchedulingConfiguration.PrePassOffsetInMillisecond
	passSchedulingConfigurationMap["post_pass_offset_in_millisecond"] = passSchedulingConfiguration.PostPassOffsetInMillisecond

	return passSchedulingConfigurationMap
}

func (passSchedulingConfiguration *PassSchedulingConfiguration) FromMap(passSchedulingConfigurationMap map[string]any) error {
	passSchedulingConfiguration.PrePassOffsetInMillisecond = passSchedulingConfigurationMap["pre_pass_offset_in_millisecond"].(float64)
	passSchedulingConfiguration.PostPassOffsetInMillisecond = passSchedulingConfigurationMap["post_pass_offset_in_millisecond"].(float64)

	return nil
}
