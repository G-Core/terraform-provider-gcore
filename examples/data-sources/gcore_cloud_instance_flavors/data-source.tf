data "gcore_cloud_instance_flavors" "example_cloud_instance_flavors" {
  project_id = 1
  architectures = ["aarch64"]
  available = true
  compatible_with_boot_volume_id = "compatible_with_boot_volume_id"
  compatible_with_image_id = "compatible_with_image_id"
  compatible_with_snapshot_id = "compatible_with_snapshot_id"
  name = {
    contains = ["string"]
    exact = ["string"]
    prefix = ["string"]
    suffix = ["string"]
  }
  os_types = ["linux"]
  ram_mib = {
    gt = 0
    gte = 0
    lt = 0
    lte = 0
  }
  region_ids = [0]
  vcpus = {
    gt = 0
    gte = 0
    lt = 0
    lte = 0
  }
}
