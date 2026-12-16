data "leanspace_commands_state_machines" "all" {
  filters {
    release_queue_ids = []
    query             = ""
    page              = 0
    size              = 10
    sort              = ["name,asc"]
  }
}
