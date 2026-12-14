data "gcore_cloud_baremetal_flavors" "example_cloud_baremetal_flavors" {
  project_id = 1
  architectures = ["aarch64"]
  compatible_with_image_id = "compatible_with_image_id"
  cpu_threads = {
    gt = 0
    gte = 0
    lt = 0
    lte = 0
  }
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
}
