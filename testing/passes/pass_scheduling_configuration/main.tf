terraform {
  required_providers {
    leanspace = {
      source = "leanspace/leanspace"
    }
  }
}

resource "leanspace_pass_scheduling_configuration" "scheduling" {
  pre_pass_offset_in_millisecond  = 1000
  post_pass_offset_in_millisecond = 2000
}
