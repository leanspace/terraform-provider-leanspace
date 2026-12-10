terraform {
  required_providers {
    leanspace = {
      source = "leanspace/leanspace"
    }
  }
}

resource "leanspace_event_criticalities" "test" {
  security_tags = ["terraform_mission"]
  name          = "TERRAFORM_CRITICALITY"
  tags {
    key   = "Mission"
    value = "Terraform"
  }
}
