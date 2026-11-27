package dns_zone_dnssec_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/G-Core/gcore-go"
	"github.com/G-Core/gcore-go/dns"
	"github.com/G-Core/gcore-go/packages/param"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/G-Core/terraform-provider-gcore/internal/acctest"
)

const dnssecAddr = "gcore_dns_zone_dnssec.test"

var dsFields = []string{"algorithm", "digest", "digest_algorithm", "digest_type", "ds", "flags", "key_tag", "key_type", "public_key"}

func TestAccDNSZoneDnssec_basic(t *testing.T) {
	zone := acctest.RandomName() + ".com"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckZoneDestroy),
		Steps: []resource.TestStep{
			{
				Config:            testAccDNSZoneDnssecConfig(zone, true),
				ConfigStateChecks: stateChecks(true),
			},
			{
				Config: testAccDNSZoneDnssecConfig(zone, true),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				ResourceName:      dnssecAddr,
				ImportState:       true,
				ImportStateIdFunc: acctest.BuildImportID(dnssecAddr, "name"),
				ImportStateVerify: true,
			},
			{
				Config: testAccDNSZoneDnssecConfig(zone, false),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(dnssecAddr, plancheck.ResourceActionUpdate)},
				},
				ConfigStateChecks: stateChecks(false),
			},
			// GET /dnssec fails with 400 when DNSSEC is off, so this checks that refresh still works
			{
				Config: testAccDNSZoneDnssecConfig(zone, false),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				ResourceName:      dnssecAddr,
				ImportState:       true,
				ImportStateIdFunc: acctest.BuildImportID(dnssecAddr, "name"),
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccDNSZoneDnssec_destroyTurnsOff(t *testing.T) {
	zone := acctest.RandomName() + ".com"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckZoneDestroy),
		Steps: []resource.TestStep{
			{
				Config:            testAccDNSZoneDnssecConfig(zone, true),
				ConfigStateChecks: stateChecks(true),
			},
			// remove only the DNSSEC resource and keep the zone
			{
				Config: testAccDNSZoneConfig(zone),
				Check:  testAccCheckZoneDnssec(zone, false),
			},
		},
	})
}

// one apply destroys the DNSSEC resource and updates the zone, so the zone's
// dnssec_enabled must come from the API, not from the previous state
func TestAccDNSZoneDnssec_destroyWithZoneUpdate(t *testing.T) {
	zone := acctest.RandomName() + ".com"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckZoneDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccDNSZoneDnssecConfig(zone, true),
			},
			// the zone is created before DNSSEC is turned on, so only a refresh shows true
			{
				RefreshState: true,
				Check:        resource.TestCheckResourceAttr("gcore_dns_zone.test", "dnssec_enabled", "true"),
			},
			{
				Config: fmt.Sprintf(`
resource "gcore_dns_zone" "test" {
  name    = %[1]q
  contact = "hostmaster@example.com"
}`, zone),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_dns_zone.test", tfjsonpath.New("dnssec_enabled"), knownvalue.Bool(false)),
				},
				Check: testAccCheckZoneDnssec(zone, false),
			},
		},
	})
}

// the API rejects turning DNSSEC on twice, so creating the resource on a zone
// that already has DNSSEC on must keep the existing keys
func TestAccDNSZoneDnssec_alreadyEnabled(t *testing.T) {
	zone := acctest.RandomName() + ".com"
	var ds string

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckZoneDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccDNSZoneConfig(zone),
			},
			{
				PreConfig: func() { ds = setZoneDnssec(t, zone, true) },
				Config:    testAccDNSZoneDnssecConfig(zone, true),
				ConfigStateChecks: append(stateChecks(true),
					statecheck.ExpectKnownValue(dnssecAddr, tfjsonpath.New("ds"), knownvalue.StringFunc(func(v string) error {
						if v != ds {
							return fmt.Errorf("ds is %q, want the existing %q", v, ds)
						}
						return nil
					})),
				),
			},
			{
				Config: testAccDNSZoneDnssecConfig(zone, true),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

func TestAccDNSZoneDnssec_drift(t *testing.T) {
	zone := acctest.RandomName() + ".com"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckZoneDestroy),
		Steps: []resource.TestStep{
			{
				Config:            testAccDNSZoneDnssecConfig(zone, true),
				ConfigStateChecks: stateChecks(true),
			},
			{
				PreConfig: func() { setZoneDnssec(t, zone, false) },
				Config:    testAccDNSZoneDnssecConfig(zone, true),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(dnssecAddr, plancheck.ResourceActionUpdate)},
				},
				ConfigStateChecks: stateChecks(true),
			},
		},
	})
}

func TestAccDNSZoneDnssec_zoneDeletedOutside(t *testing.T) {
	zone := acctest.RandomName() + ".com"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckZoneDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccDNSZoneDnssecConfig(zone, true),
			},
			{
				PreConfig: func() { deleteZone(t, zone) },
				Config:    testAccDNSZoneDnssecConfig(zone, true),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("gcore_dns_zone.test", plancheck.ResourceActionCreate),
						plancheck.ExpectResourceAction(dnssecAddr, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: stateChecks(true),
			},
		},
	})
}

func stateChecks(enabled bool) []statecheck.StateCheck {
	checks := []statecheck.StateCheck{
		statecheck.ExpectKnownValue(dnssecAddr, tfjsonpath.New("enabled"), knownvalue.Bool(enabled)),
	}
	for _, f := range dsFields {
		var v knownvalue.Check = knownvalue.Null()
		if enabled {
			v = knownvalue.NotNull()
		}
		checks = append(checks, statecheck.ExpectKnownValue(dnssecAddr, tfjsonpath.New(f), v))
	}
	return checks
}

func testAccCheckZoneDnssec(zone string, enabled bool) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		client, err := acctest.NewGcoreClient()
		if err != nil {
			return err
		}
		res, err := client.DNS.Zones.Get(context.Background(), zone)
		if err != nil {
			return err
		}
		if res.DnssecEnabled != enabled {
			return fmt.Errorf("zone %s: dnssec_enabled is %t, want %t", zone, res.DnssecEnabled, enabled)
		}
		return nil
	}
}

// setZoneDnssec turns DNSSEC on or off through the API and returns the DS
// record, which is empty when DNSSEC is off
func setZoneDnssec(t *testing.T, zone string, enabled bool) string {
	t.Helper()
	client, err := acctest.NewGcoreClient()
	if err != nil {
		t.Fatal(err)
	}
	res, err := client.DNS.Zones.Dnssec.Update(context.Background(), zone, dns.ZoneDnssecUpdateParams{Enabled: param.NewOpt(enabled)})
	if err != nil {
		t.Fatal(err)
	}
	return res.Ds
}

func deleteZone(t *testing.T, zone string) {
	t.Helper()
	client, err := acctest.NewGcoreClient()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.DNS.Zones.Delete(context.Background(), zone); err != nil {
		t.Fatal(err)
	}
}

func testAccCheckZoneDestroy(s *terraform.State) error {
	return acctest.CheckResourceDestroyed(s, "gcore_dns_zone", func(client *gcore.Client, id string) error {
		_, err := client.DNS.Zones.Get(context.Background(), id)
		return err
	})
}

func testAccDNSZoneConfig(zone string) string {
	return fmt.Sprintf(`
resource "gcore_dns_zone" "test" {
  name = %[1]q
}`, zone)
}

func testAccDNSZoneDnssecConfig(zone string, enabled bool) string {
	return testAccDNSZoneConfig(zone) + fmt.Sprintf(`

resource "gcore_dns_zone_dnssec" "test" {
  name    = gcore_dns_zone.test.name
  enabled = %[1]t
}`, enabled)
}
