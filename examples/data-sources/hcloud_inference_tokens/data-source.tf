data "hcloud_inference_tokens" "all" {}

data "hcloud_inference_tokens" "by_label" {
  with_selector = "key=value"
}

locals {
  usage_based_tokens = [
    for o in data.hcloud_inference_tokens.all.inference_tokens :
    o if o.inference_token_type == "usgb"
  ]
}
