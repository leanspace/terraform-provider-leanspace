terraform {
  required_providers {
    leanspace = {
      source = "leanspace/leanspace"
    }
  }
}

resource "leanspace_events_definitions" "test_stream_decoded" {
  security_tags = ["terraform_mission"]
  name          = "Terraform Event Definition STREAM_DECODED"
  source        = "STREAM_DECODED"
  state         = "ACTIVE"
  description   = "A complex event definition, entirely created under terraform."
  criticality   = "TERRAFORM_CRITICALITY"
  rules {
    operator = "EQUAL_TO"
    path     = "test"
    comparison_value {
      type  = "NUMERIC"
      value = "3"

    }
  }
  tags {
    key   = "Mission"
    value = "Terraform"
  }
}

resource "leanspace_events_definitions" "test_command_execution_time" {
  security_tags = ["terraform_mission"]
  name          = "Terraform Event Definition COMMAND_EXECUTION_TIME"
  source        = "COMMAND_EXECUTION_TIME"
  state         = "ACTIVE"
  description   = "A complex event definition, entirely created under terraform."
  criticality   = "TERRAFORM_CRITICALITY"
  rules {
    operator = "EQUAL_TO"
    path     = "test"
    comparison_value {
      type  = "NUMERIC"
      value = "3"

    }
  }
  tags {
    key   = "Mission"
    value = "Terraform"
  }
}

output "test_stream_decoded_event_definition" {
  value = leanspace_events_definitions.test_stream_decoded
}

output "test_command_execution_time_event_definition" {
  value = leanspace_events_definitions.test_command_execution_time
}
