variable "destination_asset_id" {
  type = string
}

variable "gateway_asset_id" {
  type = string
}

variable "processor_ids" {
  type        = list(string)
  default     = []
  description = "The list of processors to attach to the route."
}

resource "leanspace_routes" "test_create_route" {
  name        = "Terraform Route"
  description = "This is a Route created through terraform!"
  pass_mappings {
    destination_asset_id = var.destination_asset_id
    gateway_asset_id     = var.gateway_asset_id
  }
  definition {
    configuration = trimspace(<<EOT
- route:
    from:
      uri: 'timer:yaml?period=3s'
      steps:
        - set-body:
            simple: 'Timer fired $${header.CamelTimerCounter} times'
        - to:
            uri: 'log:yaml'
EOT
    )
    log_level = "INFO"
  }
  processor_ids = var.processor_ids
  tags {
    key   = "CreatedBy"
    value = "Terraform"
  }
}
