package cdn_rule_template_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"

	"github.com/G-Core/gcore-go"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/G-Core/terraform-provider-gcore/internal/acctest"
)

const testAccCDNRuleTemplateAddress = "gcore_cdn_rule_template.test"

func testAccCheckCDNRuleTemplateDestroy(s *terraform.State) error {
	return acctest.CheckResourceDestroyed(s, "gcore_cdn_rule_template", func(client *gcore.Client, id string) error {
		templateID, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			return fmt.Errorf("failed to parse rule template ID: %w", err)
		}
		_, err = client.CDN.RuleTemplates.Get(context.Background(), templateID)
		return err
	})
}

func TestAccCDNRuleTemplate_basic(t *testing.T) {
	rName := acctest.RandomName()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCDNRuleTemplateDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCDNRuleTemplateConfig(rName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(testAccCDNRuleTemplateAddress,
						tfjsonpath.New("name"), knownvalue.StringExact(rName)),
					statecheck.ExpectKnownValue(testAccCDNRuleTemplateAddress,
						tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(testAccCDNRuleTemplateAddress,
						tfjsonpath.New("rule"), knownvalue.StringExact("/images/*")),
					statecheck.ExpectKnownValue(testAccCDNRuleTemplateAddress,
						tfjsonpath.New("weight"), knownvalue.Int64Exact(1)),
				},
			},
			{
				ResourceName:    testAccCDNRuleTemplateAddress,
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithID,
			},
		},
	})
}

// TestAccCDNRuleTemplate_updateAfterImport updates a template right after an
// import. The import must read every computed attribute, or the update fails
// with an inconsistent result.
func TestAccCDNRuleTemplate_updateAfterImport(t *testing.T) {
	rName := acctest.RandomName()
	var id string

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCDNRuleTemplateDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCDNRuleTemplateConfig(rName),
				// The import step runs on an empty state, so it needs the ID.
				Check: func(s *terraform.State) error {
					id = s.RootModule().Resources[testAccCDNRuleTemplateAddress].Primary.ID
					return nil
				},
			},
			{
				// Forget the template, so the next step can import it.
				Config: `
removed {
  from = gcore_cdn_rule_template.test
  lifecycle {
    destroy = false
  }
}`,
			},
			{
				// An import block cannot keep its state for the next step,
				// so this step uses the import command.
				Config:             testAccCDNRuleTemplateConfig(rName),
				ResourceName:       testAccCDNRuleTemplateAddress,
				ImportState:        true,
				ImportStatePersist: true,
				ImportStateIdFunc:  func(*terraform.State) (string, error) { return id, nil },
			},
			{
				Config: testAccCDNRuleTemplateConfig(rName + "-b"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(testAccCDNRuleTemplateAddress, plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(testAccCDNRuleTemplateAddress,
						tfjsonpath.New("deleted"), knownvalue.Bool(false)),
				},
			},
		},
	})
}

// testAccCDNRuleTemplateLegacyVersion is a release that left deleted empty
// after an import.
const testAccCDNRuleTemplateLegacyVersion = "2.0.0-rc.3"

const testAccCDNRuleTemplateRequireGcoreProvider = `
terraform {
  required_providers {
    gcore = {
      source = "G-Core/gcore"
    }
  }
}
`

// keep the prerelease constraint during import so it matches the dependency lock file
const testAccCDNRuleTemplateRequireLegacyProvider = `
terraform {
  required_providers {
    gcore = {
      source  = "G-Core/gcore"
      version = "` + testAccCDNRuleTemplateLegacyVersion + `"
    }
  }
}
`

// TestAccCDNRuleTemplate_updateLegacyImportWithoutRefresh updates a template
// that an older release imported, and plans without a refresh. The state still
// has an empty deleted, so the plan must leave it unknown.
func TestAccCDNRuleTemplate_updateLegacyImportWithoutRefresh(t *testing.T) {
	rName := acctest.RandomName()
	var id string

	// Serve the provider under test as G-Core/gcore so it replaces the legacy
	// release in the same state. t.Setenv rules out a parallel test.
	t.Setenv("TF_ACC_PROVIDER_NAMESPACE", "G-Core")

	// ignore development overrides so the legacy steps use the published release
	cliConfig := filepath.Join(t.TempDir(), "terraform.tfrc")
	if err := os.WriteFile(cliConfig, []byte("provider_installation {\n  direct {}\n}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TF_CLI_CONFIG_FILE", cliConfig)

	legacy := map[string]resource.ExternalProvider{
		"gcore": {Source: "G-Core/gcore", VersionConstraint: testAccCDNRuleTemplateLegacyVersion},
	}

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acctest.PreCheck(t) },
		CheckDestroy: acctest.RetryDestroy(testAccCheckCDNRuleTemplateDestroy),
		// A refresh would fill deleted before the plan.
		AdditionalCLIOptions: &resource.AdditionalCLIOptions{
			Plan: resource.PlanOptions{NoRefresh: true},
		},
		Steps: []resource.TestStep{
			{
				ExternalProviders: legacy,
				Config:            testAccCDNRuleTemplateConfig(rName),
				// The import step runs on an empty state, so it needs the ID.
				Check: func(s *terraform.State) error {
					id = s.RootModule().Resources[testAccCDNRuleTemplateAddress].Primary.ID
					return nil
				},
			},
			{
				// Forget the template, so the next step can import it.
				ExternalProviders: legacy,
				Config: `
removed {
  from = gcore_cdn_rule_template.test
  lifecycle {
    destroy = false
  }
}`,
			},
			{
				ExternalProviders:  legacy,
				Config:             testAccCDNRuleTemplateRequireLegacyProvider + testAccCDNRuleTemplateConfig(rName),
				ResourceName:       testAccCDNRuleTemplateAddress,
				ImportState:        true,
				ImportStatePersist: true,
				ImportStateIdFunc:  func(*terraform.State) (string, error) { return id, nil },
			},
			{
				ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
				Config:                   testAccCDNRuleTemplateRequireGcoreProvider + testAccCDNRuleTemplateConfig(rName+"-b"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(testAccCDNRuleTemplateAddress, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(testAccCDNRuleTemplateAddress,
						tfjsonpath.New("deleted"), knownvalue.Bool(false)),
				},
			},
		},
	})
}

func TestAccCDNRuleTemplate_update(t *testing.T) {
	rName := acctest.RandomName()
	rNameUpdated := acctest.RandomName()

	idCheck := statecheck.CompareValue(compare.ValuesSame())

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCDNRuleTemplateDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCDNRuleTemplateConfig(rName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(testAccCDNRuleTemplateAddress,
						tfjsonpath.New("name"), knownvalue.StringExact(rName)),
					idCheck.AddStateValue(testAccCDNRuleTemplateAddress, tfjsonpath.New("id")),
				},
			},
			{
				Config: testAccCDNRuleTemplateConfig(rNameUpdated),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(testAccCDNRuleTemplateAddress,
						tfjsonpath.New("name"), knownvalue.StringExact(rNameUpdated)),
					idCheck.AddStateValue(testAccCDNRuleTemplateAddress, tfjsonpath.New("id")),
				},
			},
		},
	})
}

// TestAccCDNRuleTemplate_options sets a few options and leaves the rest out.
// An option the config does not set keeps its state value, also after it is
// removed from the config, so the plan after each apply is empty.
func TestAccCDNRuleTemplate_options(t *testing.T) {
	rName := acctest.RandomName()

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
	cacheValue := statecheck.ExpectKnownValue(testAccCDNRuleTemplateAddress,
		tfjsonpath.New("options").AtMapKey("edge_cache_settings").AtMapKey("value"), knownvalue.StringExact("1d"))
	emptyAfterApply := resource.ConfigPlanChecks{
		PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCDNRuleTemplateDestroy),
		Steps: []resource.TestStep{
			{
				Config:            testAccCDNRuleTemplateConfigOptions(rName, true, cache),
				ConfigPlanChecks:  emptyAfterApply,
				ConfigStateChecks: []statecheck.StateCheck{cacheValue},
			},
			{
				Config:           testAccCDNRuleTemplateConfigOptions(rName, false, cache),
				ConfigPlanChecks: emptyAfterApply,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(testAccCDNRuleTemplateAddress,
						tfjsonpath.New("options").AtMapKey("gzip_on").AtMapKey("value"), knownvalue.Bool(false)),
					cacheValue,
				},
			},
			{
				Config: testAccCDNRuleTemplateConfigOptions(rName, false, ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: []statecheck.StateCheck{cacheValue},
			},
			{
				// Turning an option off needs enabled = false in the config.
				Config:           testAccCDNRuleTemplateConfigOptions(rName, false, cacheOff),
				ConfigPlanChecks: emptyAfterApply,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(testAccCDNRuleTemplateAddress,
						tfjsonpath.New("options").AtMapKey("edge_cache_settings").AtMapKey("enabled"), knownvalue.Bool(false)),
				},
			},
		},
	})
}

// TestAccCDNRuleTemplate_serverExtendedSet sets an option whose set the API
// changes: in hide mode it adds the headers that cannot be hidden, and it
// lowercases every name. Neither must show as drift, after the apply or after
// a later update. Removing a header must still plan an update, and so must
// a change of mode. The API requires the set, so leaving it out is an error
// at plan time.
func TestAccCDNRuleTemplate_serverExtendedSet(t *testing.T) {
	rName := acctest.RandomName()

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
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCDNRuleTemplateDestroy),
		Steps: []resource.TestStep{
			{
				Config:      testAccCDNRuleTemplateConfigOptions(rName, true, noExcepted),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`excepted"\s+must\s+be\s+specified`),
			},
			{
				Config:           testAccCDNRuleTemplateConfigOptions(rName, true, hiding),
				ConfigPlanChecks: emptyAfterApply,
			},
			{
				Config:           testAccCDNRuleTemplateConfigOptions(rName, false, hiding),
				ConfigPlanChecks: emptyAfterApply,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cdn_rule_template.test",
						tfjsonpath.New("options").AtMapKey("gzip_on").AtMapKey("value"), knownvalue.Bool(false)),
				},
			},
			{
				// The plan after the apply is only empty if the API dropped
				// the removed header.
				Config: testAccCDNRuleTemplateConfigOptions(rName, false, oneRemoved),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("gcore_cdn_rule_template.test", plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// In show mode the API rejects the headers it added in hide
				// mode, so the plan must not keep them.
				Config: testAccCDNRuleTemplateConfigOptions(rName, false, showing),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("gcore_cdn_rule_template.test", plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// Back in hide mode the API adds its headers again.
				Config: testAccCDNRuleTemplateConfigOptions(rName, false, oneRemoved),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("gcore_cdn_rule_template.test", plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// TestAccCDNRuleTemplate_apiDefaults leaves out weight, which the API fills
// in. Its value must be kept from state, so the plan after the apply is empty.
func TestAccCDNRuleTemplate_apiDefaults(t *testing.T) {
	rName := acctest.RandomName()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCDNRuleTemplateDestroy),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
resource "gcore_cdn_rule_template" "test" {
  name      = %[1]q
  rule      = "/images/*"
  rule_type = 0
  options = {
    gzip_on = {
      enabled = true
      value   = true
    }
  }
}`, rName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(testAccCDNRuleTemplateAddress,
						tfjsonpath.New("weight"), knownvalue.NotNull()),
				},
			},
		},
	})
}

// TestAccCDNRuleTemplate_importLiveOptions imports a rule template whose options are
// missing from the config, as when a template was changed outside Terraform. The
// import must plan no update and keep the live options.
func TestAccCDNRuleTemplate_importLiveOptions(t *testing.T) {
	rName := acctest.RandomName()

	const cache = `
    edge_cache_settings = {
      enabled = true
      value   = "1d"
    }`
	options := tfjsonpath.New("options")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCDNRuleTemplateDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCDNRuleTemplateConfigOptions(rName, true, cache),
			},
			{
				// A plannable import fails the step if it plans an update.
				Config:          testAccCDNRuleTemplateConfig(rName),
				ResourceName:    testAccCDNRuleTemplateAddress,
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithID,
				ImportPlanChecks: resource.ImportPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectKnownValue(testAccCDNRuleTemplateAddress,
							options.AtMapKey("edge_cache_settings").AtMapKey("value"), knownvalue.StringExact("1d")),
						plancheck.ExpectKnownValue(testAccCDNRuleTemplateAddress,
							options.AtMapKey("gzip_on").AtMapKey("value"), knownvalue.Bool(true)),
					},
				},
			},
		},
	})
}

// TestAccCDNRuleTemplate_importEmptyCacheValue imports a rule template whose
// edge_cache_settings holds an empty value, as the legacy provider stored it.
// A config that leaves value out must plan no update, and must still be able
// to switch from default to value.
func TestAccCDNRuleTemplate_importEmptyCacheValue(t *testing.T) {
	rName := acctest.RandomName()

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
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCDNRuleTemplateDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCDNRuleTemplateConfigOptions(rName, true, legacy),
			},
			{
				// A plannable import fails the step if it plans an update.
				Config:          testAccCDNRuleTemplateConfigOptions(rName, true, defaultOnly),
				ResourceName:    testAccCDNRuleTemplateAddress,
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithID,
			},
			{
				Config: testAccCDNRuleTemplateConfigOptions(rName, true, defaultOnly),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// The first update after the import changes another option.
				// It sends the empty value kept from state, and the API
				// accepts it next to default.
				Config: testAccCDNRuleTemplateConfigOptions(rName, false, defaultOnly),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(testAccCDNRuleTemplateAddress, plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(testAccCDNRuleTemplateAddress, cache.AtMapKey("default"), knownvalue.StringExact("0s")),
					statecheck.ExpectKnownValue(testAccCDNRuleTemplateAddress, cache.AtMapKey("value"), knownvalue.StringExact("")),
				},
			},
			{
				Config: testAccCDNRuleTemplateConfigOptions(rName, true, valueOnly),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(testAccCDNRuleTemplateAddress, cache.AtMapKey("value"), knownvalue.StringExact("1d")),
					statecheck.ExpectKnownValue(testAccCDNRuleTemplateAddress, cache.AtMapKey("default"), knownvalue.Null()),
				},
			},
			{
				// The API needs one of the two, so the only way to remove
				// value is to set default.
				Config: testAccCDNRuleTemplateConfigOptions(rName, true, defaultOnly),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(testAccCDNRuleTemplateAddress, cache.AtMapKey("default"), knownvalue.StringExact("0s")),
					statecheck.ExpectKnownValue(testAccCDNRuleTemplateAddress, cache.AtMapKey("value"), knownvalue.Null()),
				},
			},
		},
	})
}

func testAccCDNRuleTemplateConfig(name string) string {
	return fmt.Sprintf(`
resource "gcore_cdn_rule_template" "test" {
  name      = %[1]q
  rule      = "/images/*"
  rule_type = 0
  weight    = 1
}`, name)
}

// TestAccCDNRuleTemplate_sni sets the sni option. custom_hostname only has
// meaning for the custom type, but the API rejects the option without the
// field. So leaving it out must send an empty string, and a hostname with
// the dynamic type must fail at plan time, because the API drops it and
// reports no error.
func TestAccCDNRuleTemplate_sni(t *testing.T) {
	rName := acctest.RandomName()
	config := func(sni string) string {
		return testAccCDNRuleTemplateConfigOptions(rName, true, fmt.Sprintf(`
    sni = {
      enabled = true
      %s
    }`, sni))
	}

	hostname := func(want string) []statecheck.StateCheck {
		return []statecheck.StateCheck{
			statecheck.ExpectKnownValue("gcore_cdn_rule_template.test",
				tfjsonpath.New("options").AtMapKey("sni").AtMapKey("custom_hostname"), knownvalue.StringExact(want)),
		}
	}
	update := resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{
			plancheck.ExpectResourceAction("gcore_cdn_rule_template.test", plancheck.ResourceActionUpdate),
		},
		PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCDNRuleTemplateDestroy),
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

func testAccCDNRuleTemplateConfigOptions(name string, gzip bool, extraOptions string) string {
	return fmt.Sprintf(`
resource "gcore_cdn_rule_template" "test" {
  name      = %[1]q
  rule      = "/images/*"
  rule_type = 0
  weight    = 1
  options = {
    gzip_on = {
      enabled = true
      value   = %[2]t
    }%[3]s
  }
}`, name, gzip, extraOptions)
}
