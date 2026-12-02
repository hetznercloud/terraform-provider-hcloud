data "hcloud_inference_token_type" "by_id" {
  id = 1
}

data "hcloud_inference_token_type" "by_name" {
  name = "usgb"
}
