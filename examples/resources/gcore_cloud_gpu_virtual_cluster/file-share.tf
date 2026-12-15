# Create a GPU virtual cluster with a VAST file share mounted on every server
resource "gcore_cloud_file_share" "vast" {
  project_id = 1
  region_id  = 1
  name       = "my-vast-share"
  size       = 100
  type_name  = "vast"
  protocol   = "NFS"
}

resource "gcore_cloud_gpu_virtual_cluster" "with_file_share" {
  project_id    = 1
  region_id     = 1
  name          = "my-gpu-cluster"
  flavor        = "g3-ai-192-1536-12000-l40s-48-8"
  servers_count = 2

  servers_settings = {
    interfaces = [
      {
        type      = "external"
        ip_family = "ipv4"
      },
      {
        # Connects the servers to the file share network.
        type       = "subnet"
        network_id = gcore_cloud_file_share.vast.network.network_id
        subnet_id  = gcore_cloud_file_share.vast.network.subnet_id
      },
    ]
    volumes = [{
      name       = "root-volume"
      size       = 120
      type       = "ssd_hiiops"
      source     = "image"
      image_id   = "4536337d-17c7-48f4-8ac5-01a41dc06f58"
      boot_index = 0
    }]
    credentials = {
      ssh_key_name = "my-ssh-key"
    }
    file_shares = [{
      id         = gcore_cloud_file_share.vast.id
      mount_path = "/mnt/vast"
    }]
    # The API does not mount the share: mount it at boot.
    user_data = <<-EOT
      #cloud-config
      packages:
        - nfs-common
      runcmd:
        - mkdir -p /mnt/vast
        - mount -t nfs ${gcore_cloud_file_share.vast.connection_point} /mnt/vast
    EOT
  }
}
