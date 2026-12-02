data "hcloud_inference_model" "by_id" {
  id = 2
}

data "hcloud_inference_model" "by_name" {
  name = "zai-org/GLM-5.3-Flash"
}
