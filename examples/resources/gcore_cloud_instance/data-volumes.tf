# Create an instance with two data volumes in an anti-affinity placement group.
# A change of data_volume_ids attaches and detaches volumes in place.
resource "gcore_cloud_volume" "data" {
  count = 2

  project_id = 1
  region_id  = 1

  name      = "my-data-volume-${count.index}"
  source    = "new-volume"
  size      = 50
  type_name = "standard"
}

resource "gcore_cloud_placement_group" "spread" {
  project_id = 1
  region_id  = 1

  name   = "my-placement-group"
  policy = "anti-affinity"
}

resource "gcore_cloud_port" "public" {
  project_id = 1
  region_id  = 1
}

resource "gcore_cloud_instance" "with_data" {
  project_id = 1
  region_id  = 1

  name               = "my-instance"
  flavor_name        = "g1-standard-2-4"
  boot_volume_id     = gcore_cloud_volume.boot.id
  ssh_key_id         = gcore_cloud_ssh_key.my_key.id
  interfaces         = [{ port_id = gcore_cloud_port.public.id }]
  data_volume_ids    = gcore_cloud_volume.data[*].id
  placement_group_id = gcore_cloud_placement_group.spread.id
}
