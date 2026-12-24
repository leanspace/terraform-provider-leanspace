package pass_scheduling_configuration

import (
	"github.com/leanspace/terraform-provider-leanspace/provider"
)

// The scheduling-configurations endpoint does not expose a create (POST) endpoint:
// the configuration is a singleton that already exists remotely. Creating it from
// Terraform means pushing the desired values with the update (PUT) endpoint.
func CreatePassSchedulingConfiguration(client *provider.Client, passSchedulingConfiguration *PassSchedulingConfiguration) (*PassSchedulingConfiguration, error) {
	genericClient := provider.GenericClient[PassSchedulingConfiguration, *PassSchedulingConfiguration]{
		Client:     client,
		Path:       path,
		UpdatePath: func(_ *PassSchedulingConfiguration) string { return path },
	}
	return genericClient.Update("", passSchedulingConfiguration)
}

// The scheduling-configurations endpoint does not expose a delete (DELETE) endpoint.
// Destroying the resource only removes it from the Terraform state; the remote
// configuration is left untouched.
func DeletePassSchedulingConfiguration(_ *provider.Client, _ string, _ *PassSchedulingConfiguration) error {
	return nil
}
