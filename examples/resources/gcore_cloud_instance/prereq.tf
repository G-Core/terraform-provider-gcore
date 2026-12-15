# Create the SSH key and the boot volume for the instance examples
resource "gcore_cloud_ssh_key" "my_key" {
  project_id = 1
  name       = "my-keypair"
  public_key = "ssh-ed25519 ...your public key... user@example.com"
}

resource "gcore_cloud_volume" "boot" {
  project_id = 1
  region_id  = 1

  name      = "my-boot-volume"
  source    = "image"
  image_id  = "6dc4e521-0c72-462f-b2d4-306bcf15e227"
  size      = 20
  type_name = "ssd_hiiops"
}
