variable "destination_asset_ids" {
  type = list(string)
}

variable "gateway_asset_ids" {
  type = list(string)
}

data "leanspace_routes" "all" {
  filters {
    destination_asset_ids = var.destination_asset_ids
    gateway_asset_ids     = var.gateway_asset_ids
    ids                   = []
    tags                  = []
    query                 = ""
    page                  = 0
    size                  = 10
    sort                  = ["name,asc"]
  }
}
