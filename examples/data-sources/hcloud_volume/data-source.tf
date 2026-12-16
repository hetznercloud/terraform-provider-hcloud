data "hcloud_volume" "by_id" {
  id = 1234
}

data "hcloud_volume" "by_name" {
  name = "my-volume"
}

data "hcloud_volume" "by_label" {
  with_selector = "key=value"
}
