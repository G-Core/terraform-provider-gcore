resource "gcore_waap_domain_api_discovery_settings" "example_waap_domain_api_discovery_settings" {
  domain_id = 1
  description_file_location = "descriptionFileLocation"
  description_file_scan_enabled = true
  description_file_scan_interval_hours = 1
  traffic_scan_enabled = true
  traffic_scan_interval_hours = 1
}
