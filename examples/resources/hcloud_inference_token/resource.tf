data "hcloud_inference_token_type" "usage_based" {
  name = "usgb"
}

resource "hcloud_inference_token" "example" {
  name                 = "example1"
  inference_token_type = data.hcloud_inference_token_type.name

  labels = {
    "key" = "value"
  }

  cost_cap = {
    amount = "20.00"
  }
}
