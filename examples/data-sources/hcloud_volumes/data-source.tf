data "hcloud_volumes" "by_label" {
  with_selector = "key=value"
}

data "hcloud_volumes" "all" {}
