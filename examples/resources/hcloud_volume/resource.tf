resource "hcloud_server" "main" {
  name        = "server"
  image       = "debian-13"
  server_type = "cpx02"
  location    = "hel1"
}

resource "hcloud_volume" "main" {
  name     = "volume"
  size     = 50
  location = "hel1"

  format = "ext4"

  labels = {
    key = "value"
  }
}

resource "hcloud_volume_attachment" "main" {
  volume_id = hcloud_volume.main.id
  server_id = hcloud_server.main.id
  automount = true
}
