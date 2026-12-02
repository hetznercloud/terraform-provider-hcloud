data "hcloud_inference_token" "by_id" {
  id = 1234
}

data "hcloud_inference_token" "by_name" {
  name = "example"
}

data "hcloud_inference_token" "by_label" {
  with_selector = "key=value"
}
