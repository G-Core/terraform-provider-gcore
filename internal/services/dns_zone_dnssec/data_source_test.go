package dns_zone_dnssec_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/G-Core/terraform-provider-gcore/internal/acctest"
)

const dnssecDataAddr = "data.gcore_dns_zone_dnssec.test"

func TestAccDNSZoneDnssecDataSource_basic(t *testing.T) {
	zone := acctest.RandomName() + ".com"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckZoneDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccDNSZoneDnssecDataSourceConfig(zone, true),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dnssecDataAddr, tfjsonpath.New("enabled"), knownvalue.Bool(true)),
					statecheck.CompareValuePairs(dnssecDataAddr, tfjsonpath.New("ds"), dnssecAddr, tfjsonpath.New("ds"), compare.ValuesSame()),
					statecheck.CompareValuePairs(dnssecDataAddr, tfjsonpath.New("key_tag"), dnssecAddr, tfjsonpath.New("key_tag"), compare.ValuesSame()),
				},
			},
			// GET /dnssec fails with 400 when DNSSEC is off, so this checks that the data source still reads
			{
				Config: testAccDNSZoneDnssecDataSourceConfig(zone, false),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dnssecDataAddr, tfjsonpath.New("enabled"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(dnssecDataAddr, tfjsonpath.New("ds"), knownvalue.Null()),
				},
			},
		},
	})
}

func testAccDNSZoneDnssecDataSourceConfig(zone string, enabled bool) string {
	// depends_on makes the data source read after the DNSSEC change is applied
	return testAccDNSZoneDnssecConfig(zone, enabled) + `

data "gcore_dns_zone_dnssec" "test" {
  name       = gcore_dns_zone_dnssec.test.name
  depends_on = [gcore_dns_zone_dnssec.test]
}`
}
