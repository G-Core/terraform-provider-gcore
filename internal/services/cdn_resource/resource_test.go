package cdn_resource_test

import (
	"context"
	"fmt"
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

func TestAccCDNResource_basic(t *testing.T) {
	rName := acctest.RandomName()
	cname := rName + ".example.com"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCDNResourceDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCDNResourceConfigBasic(rName, cname),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cdn_resource.test",
						tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("gcore_cdn_resource.test",
						tfjsonpath.New("cname"), knownvalue.StringExact(cname)),
					statecheck.ExpectKnownValue("gcore_cdn_resource.test",
						tfjsonpath.New("active"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("gcore_cdn_resource.test",
						tfjsonpath.New("origin_protocol"), knownvalue.StringExact("HTTP")),
				},
			},
		},
	})
}

func TestAccCDNResource_update(t *testing.T) {
	rName := acctest.RandomName()
	cname := rName + ".example.com"

	compareIDSame := statecheck.CompareValue(compare.ValuesSame())

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCDNResourceDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCDNResourceConfigWithDescription(rName, cname, "initial description"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cdn_resource.test",
						tfjsonpath.New("cname"), knownvalue.StringExact(cname)),
					statecheck.ExpectKnownValue("gcore_cdn_resource.test",
						tfjsonpath.New("description"), knownvalue.StringExact("initial description")),
					compareIDSame.AddStateValue(
						"gcore_cdn_resource.test",
						tfjsonpath.New("id"),
					),
				},
			},
			{
				Config: testAccCDNResourceConfigWithDescription(rName, cname, "updated description"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cdn_resource.test",
						tfjsonpath.New("description"), knownvalue.StringExact("updated description")),
					// ID should not change — in-place update
					compareIDSame.AddStateValue(
						"gcore_cdn_resource.test",
						tfjsonpath.New("id"),
					),
				},
			},
		},
	})
}

// TestAccCDNResource_switchOriginGroup moves a CDN resource to another origin
// group in place. origin_group_name follows the group, so the plan must not
// carry the old name over.
func TestAccCDNResource_switchOriginGroup(t *testing.T) {
	rName := acctest.RandomName()
	cname := rName + ".example.com"

	compareIDSame := statecheck.CompareValue(compare.ValuesSame())

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCDNResourceDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCDNResourceConfigTwoGroups(rName, cname, "a"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cdn_resource.test",
						tfjsonpath.New("origin_group_name"), knownvalue.StringExact(rName+"-a")),
					compareIDSame.AddStateValue("gcore_cdn_resource.test", tfjsonpath.New("id")),
				},
			},
			{
				Config: testAccCDNResourceConfigTwoGroups(rName, cname, "b"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("gcore_cdn_resource.test", plancheck.ResourceActionUpdate),
						plancheck.ExpectUnknownValue("gcore_cdn_resource.test", tfjsonpath.New("origin_group_name")),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cdn_resource.test",
						tfjsonpath.New("origin_group_name"), knownvalue.StringExact(rName+"-b")),
					compareIDSame.AddStateValue("gcore_cdn_resource.test", tfjsonpath.New("id")),
				},
			},
		},
	})
}

// TestAccCDNResource_options sets a few options and leaves the rest to the API.
// The options the config does not set must keep their state values, so the
// plan after each apply is empty.
func TestAccCDNResource_options(t *testing.T) {
	rName := acctest.RandomName()
	cname := rName + ".example.com"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCDNResourceDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCDNResourceConfigOptions(rName, cname, true, `value = "1d"`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cdn_resource.test",
						tfjsonpath.New("options").AtMapKey("gzip_on").AtMapKey("value"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("gcore_cdn_resource.test",
						tfjsonpath.New("options").AtMapKey("edge_cache_settings").AtMapKey("value"), knownvalue.StringExact("1d")),
				},
			},
			{
				Config: testAccCDNResourceConfigOptions(rName, cname, false, `value = "1d"`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("gcore_cdn_resource.test", plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cdn_resource.test",
						tfjsonpath.New("options").AtMapKey("gzip_on").AtMapKey("value"), knownvalue.Bool(false)),
				},
			},
		},
	})
}

// TestAccCDNResource_serverExtendedSet sets an option whose set the API
// changes: in hide mode it adds the headers that cannot be hidden, and it
// lowercases and trims every name. None of this must show as drift. Removing a header must
// still plan an update, and so must a change of mode. The API requires the
// set, so leaving it out is an error at plan time.
func TestAccCDNResource_serverExtendedSet(t *testing.T) {
	rName := acctest.RandomName()
	cname := rName + ".example.com"

	config := func(mode, excepted string) string {
		return fmt.Sprintf(`
resource "gcore_cdn_origin_group" "test" {
  name = %[1]q
  sources = [
    {
      source = "example.com"
    }
  ]
}

resource "gcore_cdn_resource" "test" {
  cname        = %[2]q
  origin_group = gcore_cdn_origin_group.test.id
  options = {
    response_headers_hiding_policy = {
      enabled = true
      mode    = %[3]q
      %[4]s
    }
  }
}`, rName, cname, mode, excepted)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCDNResourceDestroy),
		Steps: []resource.TestStep{
			{
				Config:      config("hide", ""),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`excepted"\s+must\s+be\s+specified`),
			},
			{
				Config: config("hide", `excepted = ["My-Header", " Other-Header "]`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// The plan after the apply is only empty if the API dropped
				// the removed header.
				Config: config("hide", `excepted = ["My-Header"]`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("gcore_cdn_resource.test", plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// In show mode the API rejects the headers it added in hide
				// mode, so the plan must not keep them.
				Config: config("show", `excepted = ["My-Header"]`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("gcore_cdn_resource.test", plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// Back in hide mode the API adds its headers again.
				Config: config("hide", `excepted = ["My-Header"]`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("gcore_cdn_resource.test", plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// An import reads the lowercase name and the added headers
				// from the API. The plan must not change them.
				ResourceName:      "gcore_cdn_resource.test",
				ImportState:       true,
				ImportStateKind:   resource.ImportBlockWithID,
				ImportStateIdFunc: acctest.BuildImportID("gcore_cdn_resource.test", "id"),
			},
		},
	})
}

func TestAccCDNResource_import(t *testing.T) {
	rName := acctest.RandomName()
	cname := rName + ".example.com"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCDNResourceDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCDNResourceConfigBasic(rName, cname),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cdn_resource.test",
						tfjsonpath.New("cname"), knownvalue.StringExact(cname)),
				},
			},
			{
				ResourceName:      "gcore_cdn_resource.test",
				ImportState:       true,
				ImportStateKind:   resource.ImportBlockWithID,
				ImportStateIdFunc: acctest.BuildImportID("gcore_cdn_resource.test", "id"),
			},
		},
	})
}

// TestAccCDNResource_importEmptyCacheValue imports a CDN resource whose
// edge_cache_settings holds an empty value, as the legacy provider stored it.
// A config that leaves value out must plan no update, and must still be able
// to switch from default to value.
func TestAccCDNResource_importEmptyCacheValue(t *testing.T) {
	rName := acctest.RandomName()
	cname := rName + ".example.com"

	const legacy = "default = \"0s\"\n      value   = \"\""
	const defaultOnly = `default = "0s"`
	const valueOnly = `value = "1d"`
	cache := tfjsonpath.New("options").AtMapKey("edge_cache_settings")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCDNResourceDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCDNResourceConfigOptions(rName, cname, true, legacy),
			},
			{
				// A plannable import fails the step if it plans an update.
				Config:            testAccCDNResourceConfigOptions(rName, cname, true, defaultOnly),
				ResourceName:      "gcore_cdn_resource.test",
				ImportState:       true,
				ImportStateKind:   resource.ImportBlockWithID,
				ImportStateIdFunc: acctest.BuildImportID("gcore_cdn_resource.test", "id"),
			},
			{
				Config: testAccCDNResourceConfigOptions(rName, cname, true, defaultOnly),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// The first update after the import changes another option.
				// It sends the empty value kept from state, and the API
				// accepts it next to default.
				Config: testAccCDNResourceConfigOptions(rName, cname, false, defaultOnly),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("gcore_cdn_resource.test", plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cdn_resource.test", cache.AtMapKey("default"), knownvalue.StringExact("0s")),
					statecheck.ExpectKnownValue("gcore_cdn_resource.test", cache.AtMapKey("value"), knownvalue.StringExact("")),
				},
			},
			{
				Config: testAccCDNResourceConfigOptions(rName, cname, true, valueOnly),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cdn_resource.test", cache.AtMapKey("value"), knownvalue.StringExact("1d")),
					statecheck.ExpectKnownValue("gcore_cdn_resource.test", cache.AtMapKey("default"), knownvalue.Null()),
				},
			},
			{
				// The API needs one of the two, so the only way to remove
				// value is to set default.
				Config: testAccCDNResourceConfigOptions(rName, cname, true, defaultOnly),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cdn_resource.test", cache.AtMapKey("default"), knownvalue.StringExact("0s")),
					statecheck.ExpectKnownValue("gcore_cdn_resource.test", cache.AtMapKey("value"), knownvalue.Null()),
				},
			},
		},
	})
}

func testAccCheckCDNResourceDestroy(s *terraform.State) error {
	return acctest.CheckResourceDestroyed(s, "gcore_cdn_resource", func(client *gcore.Client, id string) error {
		idInt, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			return fmt.Errorf("error parsing id: %w", err)
		}
		_, err = client.CDN.CDNResources.Get(context.Background(), idInt)
		return err
	})
}

func testAccCDNResourceConfigBasic(name, cname string) string {
	return fmt.Sprintf(`
resource "gcore_cdn_origin_group" "test" {
  name = %[1]q
  sources = [
    {
      source = "example.com"
    }
  ]
}

resource "gcore_cdn_resource" "test" {
  cname        = %[2]q
  origin_group = gcore_cdn_origin_group.test.id
}`, name, cname)
}

func testAccCDNResourceConfigWithDescription(name, cname, description string) string {
	return fmt.Sprintf(`
resource "gcore_cdn_origin_group" "test" {
  name = %[1]q
  sources = [
    {
      source = "example.com"
    }
  ]
}

resource "gcore_cdn_resource" "test" {
  cname        = %[2]q
  origin_group = gcore_cdn_origin_group.test.id
  description  = %[3]q
}`, name, cname, description)
}

func testAccCDNResourceConfigTwoGroups(name, cname, use string) string {
	return fmt.Sprintf(`
resource "gcore_cdn_origin_group" "a" {
  name = "%[1]s-a"
  sources = [
    {
      source = "example.com"
    }
  ]
}

resource "gcore_cdn_origin_group" "b" {
  name = "%[1]s-b"
  sources = [
    {
      source = "example.org"
    }
  ]
}

resource "gcore_cdn_resource" "test" {
  cname        = %[2]q
  origin_group = gcore_cdn_origin_group.%[3]s.id
}`, name, cname, use)
}

// testAccCDNResourceConfigOptions takes the edge_cache_settings attributes
// besides enabled, as HCL.
func testAccCDNResourceConfigOptions(name, cname string, gzip bool, cache string) string {
	return fmt.Sprintf(`
resource "gcore_cdn_origin_group" "test" {
  name = %[1]q
  sources = [
    {
      source = "example.com"
    }
  ]
}

resource "gcore_cdn_resource" "test" {
  cname        = %[2]q
  origin_group = gcore_cdn_origin_group.test.id
  options = {
    gzip_on = {
      enabled = true
      value   = %[3]t
    }
    edge_cache_settings = {
      enabled = true
      %[4]s
    }
  }
}`, name, cname, gzip, cache)
}

// TestAccCDNResource_sni sets the sni option. custom_hostname only has
// meaning for the custom type, but the API rejects the option without the
// field. So leaving it out must send an empty string, and a hostname with
// the dynamic type must fail at plan time, because the API drops it and
// reports no error.
func TestAccCDNResource_sni(t *testing.T) {
	rName := acctest.RandomName()
	cname := rName + ".example.com"
	config := func(sni string) string {
		return fmt.Sprintf(`
resource "gcore_cdn_origin_group" "test" {
  name = %[1]q
  sources = [
    {
      source = "example.com"
    }
  ]
}

resource "gcore_cdn_resource" "test" {
  cname           = %[2]q
  origin_group    = gcore_cdn_origin_group.test.id
  origin_protocol = "HTTPS"
  options = {
    sni = {
      enabled = true
      %[3]s
    }
  }
}`, rName, cname, sni)
	}

	hostname := func(want string) []statecheck.StateCheck {
		return []statecheck.StateCheck{
			statecheck.ExpectKnownValue("gcore_cdn_resource.test",
				tfjsonpath.New("options").AtMapKey("sni").AtMapKey("custom_hostname"), knownvalue.StringExact(want)),
		}
	}
	update := resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{
			plancheck.ExpectResourceAction("gcore_cdn_resource.test", plancheck.ResourceActionUpdate),
		},
		PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCDNResourceDestroy),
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
