resource "hcloud_server" "main" {
  name        = "server"
  image       = "ubuntu-24.04"
  server_type = "cx23"
}

resource "hcloud_floating_ip" "main" {
  name      = "floating-ip"
  type      = "ipv4"
  server_id = hcloud_server.main.id

  labels = {
    key = "value"
  }
}
