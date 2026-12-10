
resource "leanspace_event_criticalities" "event" {
  security_tags = ["terraform_mission"]
  name          = "EVENT_CRITICALITY"
  tags {
    key   = "Mission"
    value = "Terraform"
  }

}
