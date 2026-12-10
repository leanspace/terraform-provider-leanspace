resource "leanspace_command_states" "state" {
  name          = "TERRAFORM_STATE"
  security_tags = ["terraform_mission"]
}
