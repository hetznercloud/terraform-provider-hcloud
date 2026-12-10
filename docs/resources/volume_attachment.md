---
page_title: "Hetzner Cloud: hcloud_volume_attachment"
description: |-
  Provides a Hetzner Cloud Volume attachment to attach a Volume to a Hetzner Cloud Server.
---

# hcloud_volume_attachment

Provides a Hetzner Cloud Volume attachment to attach a Volume to a Hetzner Cloud Server. Deleting a Volume Attachment will detach the Volume from the Server.

## Example Usage

```terraform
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
```

## Argument Reference

- `volume_id` - (Required, int) ID of the Volume.
- `server_id` - (Required, int) Server to attach the Volume to.
- `automount` - (Optional, bool) Automount the volume upon attaching it.

## Attributes Reference

- `id` - (int) Unique ID of the Volume Attachment.
- `volume_id` - (int) ID of the Volume.
- `server_id` - (int) Server the Volume was attached to.

## Import

Volume Attachments can be imported using the `volume_id`:

```shell
terraform import hcloud_volume_attachment.example "$VOLUME_ID"
```
