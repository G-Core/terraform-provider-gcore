resource "gcore_dns_zone" "example" {
  name = "example.com"
}

resource "gcore_dns_zone_dnssec" "example" {
  name    = gcore_dns_zone.example.name
  enabled = true
}

# pass the DS record to the registrar of example.com
output "ds_record" {
  value = gcore_dns_zone_dnssec.example.ds
}
