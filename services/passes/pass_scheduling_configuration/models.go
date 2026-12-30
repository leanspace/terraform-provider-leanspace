package pass_scheduling_configuration

// The scheduling-configurations endpoint manages a singleton and does not
// return an identifier. This stable identifier is used instead, so the
// Terraform state stays consistent.
const passSchedulingConfigurationID = "pass-scheduling-configuration"

type PassSchedulingConfiguration struct {
	ID                          string  `json:"-"`
	PrePassOffsetInMillisecond  float64 `json:"prePassOffsetInMilliseconds"`
	PostPassOffsetInMillisecond float64 `json:"postPassOffsetInMilliseconds"`
}

func (passSchedulingConfiguration *PassSchedulingConfiguration) GetID() string {
	return passSchedulingConfiguration.ID
}

func (passSchedulingConfiguration *PassSchedulingConfiguration) PostUnmarshallProcess() error {
	if passSchedulingConfiguration.ID == "" {
		passSchedulingConfiguration.ID = passSchedulingConfigurationID
	}
	return nil
}
