# Create a Windows instance and add a second user with a PowerShell script in user_data.
# The password sets the Admin user. Keep passwords out of the configuration in production.
variable "windows_password" {
  type      = string
  sensitive = true
}

variable "second_user_password" {
  type      = string
  sensitive = true
}

resource "gcore_cloud_volume" "windows_boot" {
  project_id = 1
  region_id  = 1

  name      = "my-windows-boot-volume"
  source    = "image"
  image_id  = "a2c1681c-94e0-4aab-8fa3-09a8e662d4c0"
  size      = 50
  type_name = "ssd_hiiops"
}

resource "gcore_cloud_port" "windows" {
  project_id = 1
  region_id  = 1
}

resource "gcore_cloud_instance" "windows_with_user_data" {
  project_id = 1
  region_id  = 1

  name                = "my-windows-instance"
  flavor_name         = "g1w-standard-4-8"
  boot_volume_id      = gcore_cloud_volume.windows_boot.id
  password_wo         = var.windows_password
  password_wo_version = 1
  interfaces          = [{ port_id = gcore_cloud_port.windows.id }]
  user_data = base64encode(<<-EOT
    <powershell>
    $Password = ConvertTo-SecureString "${var.second_user_password}" -AsPlainText -Force
    New-LocalUser "SecondUser" -Password $Password
    Add-LocalGroupMember -Group "Remote Desktop Users" -Member "SecondUser"
    </powershell>
  EOT
  )
}
