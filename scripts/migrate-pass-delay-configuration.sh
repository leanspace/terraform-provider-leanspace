#!/bin/bash

# Migrates the pass delay configuration to the pass scheduling configuration,
# which replaced the /passes/delay/configurations endpoint with
# /passes/scheduling-configurations.
#
# In the Terraform configuration files of the current directory, it:
#   - renames the resource and data source type:
#       leanspace_pass_delay_configuration -> leanspace_pass_scheduling_configuration
#   - renames the attributes:
#       aos_delay_in_millisecond -> pre_pass_offset_in_millisecond
#       los_delay_in_millisecond -> post_pass_offset_in_millisecond
#   - removes the `name` attribute from the migrated blocks: the pass
#     scheduling configuration does not have a name anymore. If you reference
#     the name of this resource or data source anywhere else (e.g. in an
#     output or in another resource), remove that reference manually.
#
# It then moves every resource instance of this type in the Terraform state.
# The values stored in the state do not need to be rewritten: the provider
# refreshes this configuration from the remote on the next plan.
#
# Usage: run this script from the root of your Terraform project, after
# upgrading the leanspace provider, then run `terraform plan`: it should show
# no changes.

set -euo pipefail

if ! command -v terraform >/dev/null 2>&1; then
  echo "Error: terraform is not installed." >&2
  exit 1
fi

# 1. Rewrite the Terraform configuration files.
find . -type f -name '*.tf' -not -path './.terraform/*' -print0 |
  xargs -0 perl -pi -e '
    s/\bleanspace_pass_delay_configuration\b/leanspace_pass_scheduling_configuration/g;
    s/\baos_delay_in_millisecond\b/pre_pass_offset_in_millisecond/g;
    s/\blos_delay_in_millisecond\b/post_pass_offset_in_millisecond/g;
  '

# 2. Remove the `name` attribute from the migrated blocks.
find . -type f -name '*.tf' -not -path './.terraform/*' -print0 |
  xargs -0 perl -ni -e '
    if (/^(?:resource|data)\s+"leanspace_pass_scheduling_configuration"/) { $inblock = 1; print; next; }
    if ($inblock && /^\}/) { $inblock = 0; print; next; }
    if ($inblock && /^[ \t]*name[ \t]*=/) { next; }
    print;
  '

# 3. Move the resource instances in the state.
while IFS= read -r address; do
  [ -z "$address" ] && continue
  new_address="${address/leanspace_pass_delay_configuration./leanspace_pass_scheduling_configuration.}"
  terraform state mv "$address" "$new_address"
done < <(terraform state list 2>/dev/null | grep '^leanspace_pass_delay_configuration\.' || true)
