package cdn_resource_rule_test

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/G-Core/gcore-go/cdn"

	"github.com/G-Core/terraform-provider-gcore/internal/acctest"
)

func testAccCheckCDNCDNResourceRuleDestroy(s *terraform.State) error {
	client, err := acctest.NewGcoreClient()
	if err != nil {
		return err
	}
	ctx := context.Background()
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "gcore_cdn_resource_rule" {
			continue
		}
		ruleIDStr := rs.Primary.ID
		resourceIDStr := rs.Primary.Attributes["resource_id"]

		ruleID, err := strconv.ParseInt(ruleIDStr, 10, 64)
		if err != nil {
			return fmt.Errorf("failed to parse rule ID: %w", err)
		}
		resourceID, err := strconv.ParseInt(resourceIDStr, 10, 64)
		if err != nil {
			return fmt.Errorf("failed to parse resource_id: %w", err)
		}

		_, err = client.CDN.CDNResources.Rules.Get(ctx, ruleID, cdn.CDNResourceRuleGetParams{
			ResourceID: resourceID,
		})
		if err == nil {
			return fmt.Errorf("CDN rule %d still exists", ruleID)
		}
		if !acctest.IsNotFoundError(err) {
			return fmt.Errorf("error checking CDN rule deletion: %w", err)
		}
	}
	return nil
}

func TestAccCDNCDNResourceRule_basic(t *testing.T) {
	rName := acctest.RandomName()
	fixture := setupCDNResource(t)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCDNCDNResourceRuleDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCDNCDNResourceRuleConfig(fixture.ResourceID, rName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cdn_resource_rule.test",
						tfjsonpath.New("name"), knownvalue.StringExact(rName)),
					statecheck.ExpectKnownValue("gcore_cdn_resource_rule.test",
						tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("gcore_cdn_resource_rule.test",
						tfjsonpath.New("rule"), knownvalue.StringExact("/images/*")),
				},
			},
			{
				ResourceName:            "gcore_cdn_resource_rule.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateIdFunc:       acctest.BuildImportID("gcore_cdn_resource_rule.test", "resource_id", "id"),
				ImportStateVerifyIgnore: []string{"deleted"},
			},
		},
	})
}

func TestAccCDNCDNResourceRule_update(t *testing.T) {
	rName := acctest.RandomName()
	rNameUpdated := acctest.RandomName()
	fixture := setupCDNResource(t)

	idCheck := statecheck.CompareValue(compare.ValuesSame())

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCDNCDNResourceRuleDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCDNCDNResourceRuleConfig(fixture.ResourceID, rName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cdn_resource_rule.test",
						tfjsonpath.New("name"), knownvalue.StringExact(rName)),
					idCheck.AddStateValue("gcore_cdn_resource_rule.test", tfjsonpath.New("id")),
				},
			},
			{
				Config: testAccCDNCDNResourceRuleConfig(fixture.ResourceID, rNameUpdated),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cdn_resource_rule.test",
						tfjsonpath.New("name"), knownvalue.StringExact(rNameUpdated)),
					idCheck.AddStateValue("gcore_cdn_resource_rule.test", tfjsonpath.New("id")),
				},
			},
		},
	})
}

// TestAccCDNCDNResourceRule_options sets a few options and leaves the rest
// out. An option the config does not set keeps its state value, also after it
// is removed from the config, so the plan after each apply is empty.
func TestAccCDNCDNResourceRule_options(t *testing.T) {
	rName := acctest.RandomName()
	fixture := setupCDNResource(t)

	const cache = `
    edge_cache_settings = {
      enabled = true
      value   = "1d"
    }`
	const cacheOff = `
    edge_cache_settings = {
      enabled = false
      value   = "1d"
    }`
	cacheValue := statecheck.ExpectKnownValue("gcore_cdn_resource_rule.test",
		tfjsonpath.New("options").AtMapKey("edge_cache_settings").AtMapKey("value"), knownvalue.StringExact("1d"))
	emptyAfterApply := resource.ConfigPlanChecks{
		PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCDNCDNResourceRuleDestroy),
		Steps: []resource.TestStep{
			{
				Config:            testAccCDNCDNResourceRuleConfigOptions(fixture.ResourceID, rName, true, cache, ""),
				ConfigPlanChecks:  emptyAfterApply,
				ConfigStateChecks: []statecheck.StateCheck{cacheValue},
			},
			{
				Config:           testAccCDNCDNResourceRuleConfigOptions(fixture.ResourceID, rName, false, cache, ""),
				ConfigPlanChecks: emptyAfterApply,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cdn_resource_rule.test",
						tfjsonpath.New("options").AtMapKey("gzip_on").AtMapKey("value"), knownvalue.Bool(false)),
					cacheValue,
				},
			},
			{
				Config: testAccCDNCDNResourceRuleConfigOptions(fixture.ResourceID, rName, false, "", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: []statecheck.StateCheck{cacheValue},
			},
			{
				// Turning an option off needs enabled = false in the config.
				Config:           testAccCDNCDNResourceRuleConfigOptions(fixture.ResourceID, rName, false, cacheOff, ""),
				ConfigPlanChecks: emptyAfterApply,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cdn_resource_rule.test",
						tfjsonpath.New("options").AtMapKey("edge_cache_settings").AtMapKey("enabled"), knownvalue.Bool(false)),
				},
			},
			{
				// origin_protocol follows override_origin_protocol, so it
				// must not be planned from state here.
				Config:           testAccCDNCDNResourceRuleConfigOptions(fixture.ResourceID, rName, false, "", `override_origin_protocol = "HTTPS"`),
				ConfigPlanChecks: emptyAfterApply,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cdn_resource_rule.test",
						tfjsonpath.New("origin_protocol"), knownvalue.StringExact("HTTPS")),
					cacheValue,
				},
			},
		},
	})
}

// TestAccCDNCDNResourceRule_serverExtendedSet sets an option whose set the API
// changes: in hide mode it adds the headers that cannot be hidden, and it
// lowercases every name. Neither must show as drift, after the apply or after
// a later update. Removing a header must still plan an update, and so must
// a change of mode. The API requires the set, so leaving it out is an error
// at plan time.
func TestAccCDNCDNResourceRule_serverExtendedSet(t *testing.T) {
	rName := acctest.RandomName()
	fixture := setupCDNResource(t)

	const hiding = `
    response_headers_hiding_policy = {
      enabled  = true
      mode     = "hide"
      excepted = ["My-Header", "Other-Header"]
    }`
	const oneRemoved = `
    response_headers_hiding_policy = {
      enabled  = true
      mode     = "hide"
      excepted = ["My-Header"]
    }`
	const showing = `
    response_headers_hiding_policy = {
      enabled  = true
      mode     = "show"
      excepted = ["My-Header"]
    }`
	const noExcepted = `
    response_headers_hiding_policy = {
      enabled = true
      mode    = "hide"
    }`
	emptyAfterApply := resource.ConfigPlanChecks{
		PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCDNCDNResourceRuleDestroy),
		Steps: []resource.TestStep{
			{
				Config:      testAccCDNCDNResourceRuleConfigOptions(fixture.ResourceID, rName, true, noExcepted, ""),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`excepted"\s+must\s+be\s+specified`),
			},
			{
				Config:           testAccCDNCDNResourceRuleConfigOptions(fixture.ResourceID, rName, true, hiding, ""),
				ConfigPlanChecks: emptyAfterApply,
			},
			{
				Config:           testAccCDNCDNResourceRuleConfigOptions(fixture.ResourceID, rName, false, hiding, ""),
				ConfigPlanChecks: emptyAfterApply,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cdn_resource_rule.test",
						tfjsonpath.New("options").AtMapKey("gzip_on").AtMapKey("value"), knownvalue.Bool(false)),
				},
			},
			{
				// The plan after the apply is only empty if the API dropped
				// the removed header.
				Config: testAccCDNCDNResourceRuleConfigOptions(fixture.ResourceID, rName, false, oneRemoved, ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("gcore_cdn_resource_rule.test", plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// In show mode the API rejects the headers it added in hide
				// mode, so the plan must not keep them.
				Config: testAccCDNCDNResourceRuleConfigOptions(fixture.ResourceID, rName, false, showing, ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("gcore_cdn_resource_rule.test", plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// Back in hide mode the API adds its headers again.
				Config: testAccCDNCDNResourceRuleConfigOptions(fixture.ResourceID, rName, false, oneRemoved, ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("gcore_cdn_resource_rule.test", plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// TestAccCDNCDNResourceRule_apiDefaults leaves out active and weight, which
// the API fills in. Their values must be kept from state, so the plan after
// the apply is empty.
func TestAccCDNCDNResourceRule_apiDefaults(t *testing.T) {
	rName := acctest.RandomName()
	fixture := setupCDNResource(t)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCDNCDNResourceRuleDestroy),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
resource "gcore_cdn_resource_rule" "test" {
  resource_id = %d
  name        = %q
  rule        = "/images/*"
  rule_type   = 0
  options = {
    gzip_on = {
      enabled = true
      value   = true
    }
  }
}`, fixture.ResourceID, rName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cdn_resource_rule.test",
						tfjsonpath.New("active"), knownvalue.Bool(true)),
				},
			},
		},
	})
}

// TestAccCDNCDNResourceRule_importLiveOptions imports a rule whose options are
// missing from the config, as when a rule was changed outside Terraform. The
// import must plan no update and keep the live options.
func TestAccCDNCDNResourceRule_importLiveOptions(t *testing.T) {
	rName := acctest.RandomName()
	fixture := setupCDNResource(t)

	const cache = `
    edge_cache_settings = {
      enabled = true
      value   = "1d"
    }`
	options := tfjsonpath.New("options")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCDNCDNResourceRuleDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCDNCDNResourceRuleConfigOptions(fixture.ResourceID, rName, true, cache, ""),
			},
			{
				// A plannable import fails the step if it plans an update.
				Config:            testAccCDNCDNResourceRuleConfig(fixture.ResourceID, rName),
				ResourceName:      "gcore_cdn_resource_rule.test",
				ImportState:       true,
				ImportStateKind:   resource.ImportBlockWithID,
				ImportStateIdFunc: acctest.BuildImportID("gcore_cdn_resource_rule.test", "resource_id", "id"),
				ImportPlanChecks: resource.ImportPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectKnownValue("gcore_cdn_resource_rule.test",
							options.AtMapKey("edge_cache_settings").AtMapKey("value"), knownvalue.StringExact("1d")),
						plancheck.ExpectKnownValue("gcore_cdn_resource_rule.test",
							options.AtMapKey("gzip_on").AtMapKey("value"), knownvalue.Bool(true)),
					},
				},
			},
		},
	})
}

// TestAccCDNCDNResourceRule_importEmptyCacheValue imports a rule whose
// edge_cache_settings holds an empty value, as the legacy provider stored it.
// A config that leaves value out must plan no update, and must still be able
// to switch from default to value.
func TestAccCDNCDNResourceRule_importEmptyCacheValue(t *testing.T) {
	rName := acctest.RandomName()
	fixture := setupCDNResource(t)

	const legacy = `
    edge_cache_settings = {
      enabled = true
      default = "0s"
      value   = ""
    }`
	const defaultOnly = `
    edge_cache_settings = {
      enabled = true
      default = "0s"
    }`
	const valueOnly = `
    edge_cache_settings = {
      enabled = true
      value   = "1d"
    }`
	cache := tfjsonpath.New("options").AtMapKey("edge_cache_settings")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCDNCDNResourceRuleDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCDNCDNResourceRuleConfigOptions(fixture.ResourceID, rName, true, legacy, ""),
			},
			{
				// A plannable import fails the step if it plans an update.
				Config:            testAccCDNCDNResourceRuleConfigOptions(fixture.ResourceID, rName, true, defaultOnly, ""),
				ResourceName:      "gcore_cdn_resource_rule.test",
				ImportState:       true,
				ImportStateKind:   resource.ImportBlockWithID,
				ImportStateIdFunc: acctest.BuildImportID("gcore_cdn_resource_rule.test", "resource_id", "id"),
			},
			{
				Config: testAccCDNCDNResourceRuleConfigOptions(fixture.ResourceID, rName, true, defaultOnly, ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// The first update after the import changes another option.
				// It sends the empty value kept from state, and the API
				// accepts it next to default.
				Config: testAccCDNCDNResourceRuleConfigOptions(fixture.ResourceID, rName, false, defaultOnly, ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("gcore_cdn_resource_rule.test", plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cdn_resource_rule.test", cache.AtMapKey("default"), knownvalue.StringExact("0s")),
					statecheck.ExpectKnownValue("gcore_cdn_resource_rule.test", cache.AtMapKey("value"), knownvalue.StringExact("")),
				},
			},
			{
				Config: testAccCDNCDNResourceRuleConfigOptions(fixture.ResourceID, rName, true, valueOnly, ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cdn_resource_rule.test", cache.AtMapKey("value"), knownvalue.StringExact("1d")),
					statecheck.ExpectKnownValue("gcore_cdn_resource_rule.test", cache.AtMapKey("default"), knownvalue.Null()),
				},
			},
			{
				// The API needs one of the two, so the only way to remove
				// value is to set default.
				Config: testAccCDNCDNResourceRuleConfigOptions(fixture.ResourceID, rName, true, defaultOnly, ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cdn_resource_rule.test", cache.AtMapKey("default"), knownvalue.StringExact("0s")),
					statecheck.ExpectKnownValue("gcore_cdn_resource_rule.test", cache.AtMapKey("value"), knownvalue.Null()),
				},
			},
		},
	})
}

// TestAccCDNCDNResourceRule_sni sets the sni option. custom_hostname only has
// meaning for the custom type, but the API rejects the option without the
// field. So leaving it out must send an empty string, and a hostname with
// the dynamic type must fail at plan time, because the API drops it and
// reports no error.
func TestAccCDNCDNResourceRule_sni(t *testing.T) {
	rName := acctest.RandomName()
	fixture := setupCDNResource(t)
	config := func(sni string) string {
		return testAccCDNCDNResourceRuleConfigOptions(fixture.ResourceID, rName, true, fmt.Sprintf(`
    sni = {
      enabled = true
      %s
    }`, sni), "")
	}

	hostname := func(want string) []statecheck.StateCheck {
		return []statecheck.StateCheck{
			statecheck.ExpectKnownValue("gcore_cdn_resource_rule.test",
				tfjsonpath.New("options").AtMapKey("sni").AtMapKey("custom_hostname"), knownvalue.StringExact(want)),
		}
	}
	update := resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{
			plancheck.ExpectResourceAction("gcore_cdn_resource_rule.test", plancheck.ResourceActionUpdate),
		},
		PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCDNCDNResourceRuleDestroy),
		Steps: []resource.TestStep{
			{
				Config: config(`sni_type = "dynamic"`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: hostname(""),
			},
			{
				// An explicit empty hostname is the same configuration.
				Config: config(`sni_type = "dynamic"
      custom_hostname = ""`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: config(`sni_type = "dynamic"
      custom_hostname = "origin.example.com"`),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`can\s+only\s+be\s+set`),
			},
			{
				Config: config(`sni_type = "custom"
      custom_hostname = "origin.example.com"`),
				ConfigPlanChecks:  update,
				ConfigStateChecks: hostname("origin.example.com"),
			},
			{
				// The API reports this one itself.
				Config:      config(`sni_type = "custom"`),
				ExpectError: regexp.MustCompile(`may\s+not\s+be\s+empty`),
			},
			{
				Config:            config(`sni_type = "dynamic"`),
				ConfigPlanChecks:  update,
				ConfigStateChecks: hostname(""),
			},
		},
	})
}

func testAccCDNCDNResourceRuleConfig(resourceID int64, name string) string {
	return fmt.Sprintf(`
resource "gcore_cdn_resource_rule" "test" {
  resource_id = %d
  name        = %q
  rule        = "/images/*"
  rule_type   = 0
  active      = false
  weight      = 1
}`, resourceID, name)
}

func testAccCDNCDNResourceRuleConfigOptions(resourceID int64, name string, gzip bool, extraOptions, extraAttributes string) string {
	return fmt.Sprintf(`
resource "gcore_cdn_resource_rule" "test" {
  resource_id = %d
  name        = %q
  rule        = "/images/*"
  rule_type   = 0
  active      = false
  weight      = 1
  %s
  options = {
    gzip_on = {
      enabled = true
      value   = %t
    }%s
  }
}`, resourceID, name, extraAttributes, gzip, extraOptions)
}
