resource "gcore_cloud_load_balancer_pool" "example_cloud_load_balancer_pool" {
  project_id = 1
  region_id = 1
  lb_algorithm = "ROUND_ROBIN"
  name = "pool_name"
  protocol = "HTTP"
  ca_secret_id = "ca_secret_id"
  crl_secret_id = "crl_secret_id"
  listener_id = "listener_id"
  load_balancer_id = "bbb35f84-35cc-4b2f-84c2-a6a29bba68aa"
  secret_id = "secret_id"
  session_persistence = {
    type = "APP_COOKIE"
    cookie_name = "cookie_name"
    persistence_granularity = "persistence_granularity"
    persistence_timeout = 0
  }
  timeout_client_data = 50000
  timeout_member_connect = 50000
  timeout_member_data = 0
}
