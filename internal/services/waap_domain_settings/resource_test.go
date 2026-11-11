package waap_domain_settings_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/G-Core/terraform-provider-gcore/internal/acctest"
)

// The tests share one WAAP domain and its settings are a singleton, so they use
// resource.Test, not ParallelTest.

func apiURLs(urls ...string) knownvalue.Check {
	checks := make([]knownvalue.Check, len(urls))
	for i, u := range urls {
		checks[i] = knownvalue.StringExact(u)
	}
	return knownvalue.ListExact(checks)
}

func TestAccWaapDomainSettings_basic(t *testing.T) {
	domainID := acctest.WaapDomainID(t)
	restoreSettingsOnCleanup(t, domainID)

	ddos := tfjsonpath.New("ddos")
	api := tfjsonpath.New("api")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckWaapDomainSettingsDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccWaapDomainSettingsConfig(domainID, `
  ddos = {
    global_threshold = 600
    burst_threshold  = 40
  }
  api = {
    is_api   = false
    api_urls = ["api/v1/.*", "v2/.*"]
  }`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("id"), knownvalue.Int64Exact(domainID)),
					statecheck.ExpectKnownValue(resourceName, ddos.AtMapKey("global_threshold"), knownvalue.Int64Exact(600)),
					statecheck.ExpectKnownValue(resourceName, ddos.AtMapKey("burst_threshold"), knownvalue.Int64Exact(40)),
					statecheck.ExpectKnownValue(resourceName, api.AtMapKey("is_api"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(resourceName, api.AtMapKey("api_urls"), apiURLs("api/v1/.*", "v2/.*")),
				},
			},
			// The API must keep the URL order, or a list attribute drifts.
			{
				Config: testAccWaapDomainSettingsConfig(domainID, `
  ddos = {
    global_threshold = 800
    burst_threshold  = 60
  }
  api = {
    is_api   = false
    api_urls = ["v2/.*", "api/v1/.*"]
  }`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, ddos.AtMapKey("global_threshold"), knownvalue.Int64Exact(800)),
					statecheck.ExpectKnownValue(resourceName, ddos.AtMapKey("burst_threshold"), knownvalue.Int64Exact(60)),
					statecheck.ExpectKnownValue(resourceName, api.AtMapKey("api_urls"), apiURLs("v2/.*", "api/v1/.*")),
				},
			},
			// is_api makes the API ignore api_urls; the URLs must still read back.
			{
				Config: testAccWaapDomainSettingsConfig(domainID, `
  ddos = {
    global_threshold = 800
    burst_threshold  = 60
  }
  api = {
    is_api   = true
    api_urls = ["v2/.*", "api/v1/.*"]
  }`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, api.AtMapKey("is_api"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(resourceName, api.AtMapKey("api_urls"), apiURLs("v2/.*", "api/v1/.*")),
				},
			},
			// An empty list clears the URLs.
			{
				Config: testAccWaapDomainSettingsConfig(domainID, `
  ddos = {
    global_threshold = 800
    burst_threshold  = 60
  }
  api = {
    is_api   = false
    api_urls = []
  }`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, api.AtMapKey("is_api"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(resourceName, api.AtMapKey("api_urls"), knownvalue.ListSizeExact(0)),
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

// Settings left out of the config keep the values the API holds: they don't
// drift, and removing a block plans no change.
func TestAccWaapDomainSettings_partial(t *testing.T) {
	domainID := acctest.WaapDomainID(t)
	restoreSettingsOnCleanup(t, domainID)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckWaapDomainSettingsDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccWaapDomainSettingsConfig(domainID, `
  ddos = {
    global_threshold = 700
  }`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName,
						tfjsonpath.New("ddos").AtMapKey("global_threshold"), knownvalue.Int64Exact(700)),
					statecheck.ExpectKnownValue(resourceName,
						tfjsonpath.New("ddos").AtMapKey("burst_threshold"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName,
						tfjsonpath.New("api").AtMapKey("is_api"), knownvalue.NotNull()),
				},
			},
			{
				Config: testAccWaapDomainSettingsConfig(domainID, ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName,
						tfjsonpath.New("ddos").AtMapKey("global_threshold"), knownvalue.Int64Exact(700)),
				},
			},
		},
	})
}

// A change made outside Terraform shows up on refresh and the next apply
// reverts it.
func TestAccWaapDomainSettings_drift(t *testing.T) {
	domainID := acctest.WaapDomainID(t)
	restoreSettingsOnCleanup(t, domainID)

	config := testAccWaapDomainSettingsConfig(domainID, `
  ddos = {
    global_threshold = 700
  }`)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckWaapDomainSettingsDestroy),
		Steps: []resource.TestStep{
			{
				Config: config,
			},
			{
				PreConfig: func() { setGlobalThreshold(t, domainID, 900) },
				Config:    config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName,
						tfjsonpath.New("ddos").AtMapKey("global_threshold"), knownvalue.Int64Exact(700)),
				},
			},
		},
	})
}
