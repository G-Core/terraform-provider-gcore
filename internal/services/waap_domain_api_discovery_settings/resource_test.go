package waap_domain_api_discovery_settings_test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/G-Core/terraform-provider-gcore/internal/acctest"
)

// The API rejects a description file URL it cannot reach, so the tests use
// Gcore's public specs.
//
// The tests share one WAAP domain and its settings are a singleton, so they use
// resource.Test, not ParallelTest.

func TestAccWaapDomainAPIDiscoverySettings_basic(t *testing.T) {
	domainID := acctest.WaapDomainID(t)
	skipWithoutAPIDiscovery(t)
	restoreSettingsOnCleanup(t, domainID)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(domainID, `
  description_file_location            = "https://api.gcore.com/waap/docs/openapi.yaml"
  description_file_scan_enabled        = true
  description_file_scan_interval_hours = 12
  traffic_scan_enabled                 = true
  traffic_scan_interval_hours          = 6`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("id"), knownvalue.Int64Exact(domainID)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("description_file_location"), knownvalue.StringExact("https://api.gcore.com/waap/docs/openapi.yaml")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("description_file_scan_enabled"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("description_file_scan_interval_hours"), knownvalue.Int64Exact(12)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("traffic_scan_enabled"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("traffic_scan_interval_hours"), knownvalue.Int64Exact(6)),
				},
			},
			{
				Config: testAccConfig(domainID, `
  description_file_location            = "https://api.gcore.com/dns/docs/openapi.yaml"
  description_file_scan_enabled        = false
  description_file_scan_interval_hours = 24
  traffic_scan_enabled                 = false
  traffic_scan_interval_hours          = 1`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("description_file_location"), knownvalue.StringExact("https://api.gcore.com/dns/docs/openapi.yaml")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("description_file_scan_enabled"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("description_file_scan_interval_hours"), knownvalue.Int64Exact(24)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("traffic_scan_enabled"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("traffic_scan_interval_hours"), knownvalue.Int64Exact(1)),
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: acctest.BuildImportID(resourceName, "domain_id"),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateKind:   resource.ImportBlockWithID,
				ImportStateIdFunc: acctest.BuildImportID(resourceName, "domain_id"),
			},
		},
	})
}

// Settings left out of the config keep the values the API holds: create and
// update save them to state, they don't drift, and removing an attribute plans no
// change.
func TestAccWaapDomainAPIDiscoverySettings_partial(t *testing.T) {
	domainID := acctest.WaapDomainID(t)
	skipWithoutAPIDiscovery(t)
	restoreSettingsOnCleanup(t, domainID)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(domainID, `
  traffic_scan_enabled        = true
  traffic_scan_interval_hours = 8`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("traffic_scan_enabled"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("traffic_scan_interval_hours"), knownvalue.Int64Exact(8)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("description_file_scan_enabled"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("description_file_scan_interval_hours"), knownvalue.NotNull()),
				},
			},
			{
				Config: testAccConfig(domainID, `
  traffic_scan_enabled        = true
  traffic_scan_interval_hours = 9`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("traffic_scan_interval_hours"), knownvalue.Int64Exact(9)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("description_file_scan_enabled"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("description_file_scan_interval_hours"), knownvalue.NotNull()),
				},
			},
			{
				Config: testAccConfig(domainID, ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("traffic_scan_interval_hours"), knownvalue.Int64Exact(9)),
				},
			},
		},
	})
}

// A change made outside Terraform shows up on refresh and the next apply
// reverts it.
func TestAccWaapDomainAPIDiscoverySettings_drift(t *testing.T) {
	domainID := acctest.WaapDomainID(t)
	skipWithoutAPIDiscovery(t)
	restoreSettingsOnCleanup(t, domainID)

	config := testAccConfig(domainID, `
  traffic_scan_interval_hours = 4`)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: config,
			},
			{
				PreConfig: func() { setTrafficScanIntervalHours(t, domainID, 10) },
				Config:    config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("traffic_scan_interval_hours"), knownvalue.Int64Exact(4)),
				},
			},
		},
	})
}

// On an account without the API Discovery feature, the apply fails with the
// API's explanation instead of an opaque error.
func TestAccWaapDomainAPIDiscoverySettings_featureUnavailable(t *testing.T) {
	domainID := acctest.WaapDomainID(t)
	if hasAPIDiscovery(t) {
		t.Skipf("The account has the %q WAAP feature", apiDiscoveryFeature)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(domainID, `
  traffic_scan_enabled = true`),
				ExpectError: regexp.MustCompile(`not available under your current\s+plan`),
			},
		},
	})
}
