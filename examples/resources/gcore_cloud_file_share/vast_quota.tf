resource "gcore_cloud_file_share" "file_share_vast_quota" {
  project_id = 1
  region_id  = 1

  name      = "tf-file-share-vast-quota"
  size      = 10
  type_name = "vast"
  protocol  = "NFS"

  share_settings = {
    quota = {
      # Each user can store 2 GiB. Above 1 GiB, a 7-day grace period starts.
      default_user_quota = {
        hard_limit   = 2147483648
        soft_limit   = 1073741824
        grace_period = "7 00:00:00"
      }
      # Each group can store 5 GiB
      default_group_quota = {
        hard_limit = 5368709120
      }
    }
  }
}
