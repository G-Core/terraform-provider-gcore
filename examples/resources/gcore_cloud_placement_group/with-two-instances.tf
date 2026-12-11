resource "gcore_cloud_placement_group" "servergroup" {
  project_id = 1
  region_id  = 1

  name   = "default"
  policy = "affinity"
}

resource "gcore_cloud_volume" "boot" {
  count = 2

  project_id = 1
  region_id  = 1

  name      = "my-boot-volume-${count.index}"
  source    = "image"
  type_name = "ssd_hiiops"
  size      = 5
  image_id  = "your-ubuntu-image-id"
}

resource "gcore_cloud_port" "public" {
  count = 2

  project_id = 1
  region_id  = 1
}

# Each instance joins the group through placement_group_id. A change of the group moves the
# instance in place.
resource "gcore_cloud_instance" "instance" {
  count = 2

  project_id = 1
  region_id  = 1

  name               = "my-instance-${count.index}"
  flavor_name        = "g1-standard-2-4"
  boot_volume_id     = gcore_cloud_volume.boot[count.index].id
  interfaces         = [{ port_id = gcore_cloud_port.public[count.index].id }]
  placement_group_id = gcore_cloud_placement_group.servergroup.id
}

output "placement_group_members" {
  value = gcore_cloud_placement_group.servergroup.member_ids
}
