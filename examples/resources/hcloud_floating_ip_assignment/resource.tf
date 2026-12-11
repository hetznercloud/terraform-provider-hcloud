resource "hcloud_floating_ip_assignment" "main" {
  floating_ip_id = hcloud_floating_ip.main.id
  server_id      = hcloud_server.main.id
}

resource "hcloud_server" "main" {
  name        = "server"
  image       = "ubuntu-24.04"
  server_type = "cx23"
  location    = "hel1"
}

resource "hcloud_floating_ip" "main" {
  name          = "floating-ip"
  type          = "ipv4"
  home_location = "hel1"

  labels = {
    key = "value"
  }
}
