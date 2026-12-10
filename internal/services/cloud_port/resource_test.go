package cloud_port_test

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/gcore-go/packages/param"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/G-Core/terraform-provider-gcore/internal/acctest"
)

const port = "gcore_cloud_port.test"

func testAccCheckCloudPortDestroy(s *terraform.State) error {
	client, err := acctest.NewGcoreClient()
	if err != nil {
		return err
	}
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "gcore_cloud_port" {
			continue
		}
		params := cloud.PortGetParams{}
		if v := rs.Primary.Attributes["project_id"]; v != "" {
			projectID, err := strconv.ParseInt(v, 10, 64)
			if err != nil {
				return fmt.Errorf("error parsing project_id: %w", err)
			}
			params.ProjectID = param.NewOpt(projectID)
		}
		_, err = client.Cloud.Ports.Get(context.Background(), rs.Primary.ID, params)
		if err == nil {
			return fmt.Errorf("port %s still exists", rs.Primary.ID)
		}
		if !acctest.IsNotFoundError(err) {
			return fmt.Errorf("error checking port deletion: %w", err)
		}
	}
	return nil
}

// keepsUUID returns a check for each step. Together the checks require one UUID in every step.
func keepsUUID(address string) func() statecheck.StateCheck {
	same := statecheck.CompareValue(compare.ValuesSame())
	return func() statecheck.StateCheck {
		return same.AddStateValue(address, tfjsonpath.New("id"))
	}
}

func updatesInPlace(addresses ...string) resource.ConfigPlanChecks {
	checks := make([]plancheck.PlanCheck, 0, len(addresses))
	for _, address := range addresses {
		checks = append(checks, plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate))
	}
	return resource.ConfigPlanChecks{PreApply: checks}
}

func TestAccCloudPort_public(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudPortDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCloudPortPublicConfig(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(port, tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(port, tfjsonpath.New("network_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(port, tfjsonpath.New("mac_address"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(port, tfjsonpath.New("ip_assignments"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(port, tfjsonpath.New("ip_assignments").AtSliceIndex(0).AtMapKey("ip_address"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(port, tfjsonpath.New("attached_to"), knownvalue.Null()),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// TestAccCloudPort_private allocates a second address in the same subnet, then releases it.
func TestAccCloudPort_private(t *testing.T) {
	rName := acctest.RandomName()
	sameID := keepsUUID(port)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudPortDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCloudPortPrivateConfig(rName, `{ subnet_id = gcore_cloud_network_subnet.v4.id }`),
				ConfigStateChecks: []statecheck.StateCheck{
					sameID(),
					statecheck.ExpectKnownValue(port, tfjsonpath.New("ip_assignments"), knownvalue.ListSizeExact(1)),
					statecheck.CompareValuePairs(port, tfjsonpath.New("network_id"),
						"gcore_cloud_network.test", tfjsonpath.New("id"), compare.ValuesSame()),
				},
			},
			{
				Config: testAccCloudPortPrivateConfig(rName,
					`{ subnet_id = gcore_cloud_network_subnet.v4.id },
    { subnet_id = gcore_cloud_network_subnet.v4.id }`),
				ConfigPlanChecks: updatesInPlace(port),
				ConfigStateChecks: []statecheck.StateCheck{
					sameID(),
					statecheck.ExpectKnownValue(port, tfjsonpath.New("ip_assignments"), knownvalue.ListSizeExact(2)),
					statecheck.ExpectKnownValue(port, tfjsonpath.New("ip_assignments").AtSliceIndex(1).AtMapKey("ip_address"), knownvalue.NotNull()),
				},
			},
			{
				Config:           testAccCloudPortPrivateConfig(rName, `{ subnet_id = gcore_cloud_network_subnet.v4.id }`),
				ConfigPlanChecks: updatesInPlace(port),
				ConfigStateChecks: []statecheck.StateCheck{
					sameID(),
					statecheck.ExpectKnownValue(port, tfjsonpath.New("ip_assignments"), knownvalue.ListSizeExact(1)),
				},
			},
		},
	})
}

// TestAccCloudPort_fixedAddress keeps a chosen address through create, refresh and import.
func TestAccCloudPort_fixedAddress(t *testing.T) {
	rName := acctest.RandomName()
	config := testAccCloudPortPrivateConfig(rName, `{ subnet_id = gcore_cloud_network_subnet.v4.id, ip_address = "10.0.0.20" }`)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudPortDestroy),
		Steps: []resource.TestStep{
			{
				Config: config,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(port, tfjsonpath.New("ip_assignments").AtSliceIndex(0).AtMapKey("ip_address"),
						knownvalue.StringExact("10.0.0.20")),
				},
			},
			{
				ResourceName:      port,
				ImportState:       true,
				ImportStateIdFunc: acctest.BuildImportID(port, "project_id", "id"),
				ImportStateVerify: true,
			},
			{
				ResourceName:      port,
				Config:            config,
				ImportState:       true,
				ImportStateKind:   resource.ImportBlockWithID,
				ImportStateIdFunc: acctest.BuildImportID(port, "project_id", "id"),
				ImportPlanChecks: resource.ImportPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(port, plancheck.ResourceActionNoop)},
				},
			},
		},
	})
}

// TestAccCloudPort_dualStack creates a port with one IPv4 and one IPv6 address of one network.
// The API reports the IPv4 address first. State keeps the configured order on create and
// refresh. Import has no configured order, so it takes the API order, and a configuration in
// that order matches the import.
func TestAccCloudPort_dualStack(t *testing.T) {
	rName := acctest.RandomName()
	sameID := keepsUUID(port)
	const v4 = `{ subnet_id = gcore_cloud_network_subnet.v4.id, ip_address = "10.0.0.21" }`
	const v6 = `{ subnet_id = gcore_cloud_network_subnet.v6.id, ip_address = "fd00::20" }`
	config := testAccCloudPortPrivateConfig(rName, v6+",\n    "+v4)
	reordered := testAccCloudPortPrivateConfig(rName, v4+",\n    "+v6)

	// The API does not promise an order of the assignments. The check of the reorder step reads
	// the order of the API, and sets the configuration of the import step to match it.
	var steps []resource.TestStep
	steps = []resource.TestStep{
		{
			Config: config,
			ConfigStateChecks: []statecheck.StateCheck{
				sameID(),
				statecheck.ExpectKnownValue(port, tfjsonpath.New("ip_assignments"), knownvalue.ListExact([]knownvalue.Check{
					knownvalue.ObjectPartial(map[string]knownvalue.Check{"ip_address": knownvalue.StringExact("fd00::20")}),
					knownvalue.ObjectPartial(map[string]knownvalue.Check{"ip_address": knownvalue.StringExact("10.0.0.21")}),
				})),
			},
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
			},
		},
		{
			// A new order is an in-place update that keeps both addresses.
			Config:           reordered,
			ConfigPlanChecks: updatesInPlace(port),
			ConfigStateChecks: []statecheck.StateCheck{
				sameID(),
				statecheck.ExpectKnownValue(port, tfjsonpath.New("ip_assignments"), knownvalue.ListExact([]knownvalue.Check{
					knownvalue.ObjectPartial(map[string]knownvalue.Check{"ip_address": knownvalue.StringExact("10.0.0.21")}),
					knownvalue.ObjectPartial(map[string]knownvalue.Check{"ip_address": knownvalue.StringExact("fd00::20")}),
				})),
			},
			Check: func(s *terraform.State) error {
				first, err := firstAddressOfAPI(s.RootModule().Resources[port].Primary.ID)
				if err != nil {
					return err
				}
				switch first {
				case "10.0.0.21":
					steps[2].Config = reordered
				case "fd00::20":
					steps[2].Config = config
				default:
					return fmt.Errorf("unexpected first address %q", first)
				}
				return nil
			},
		},
		{
			// An import starts from the order of the API, so a configuration in that order plans nothing.
			ResourceName:      port,
			ImportState:       true,
			ImportStateKind:   resource.ImportBlockWithID,
			ImportStateIdFunc: acctest.BuildImportID(port, "project_id", "id"),
			ImportPlanChecks: resource.ImportPlanChecks{
				PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(port, plancheck.ResourceActionNoop)},
			},
		},
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudPortDestroy),
		Steps:                    steps,
	})
}

// firstAddressOfAPI returns the first assigned address of a port, in the order of the API.
func firstAddressOfAPI(portID string) (string, error) {
	client, err := acctest.NewGcoreClient()
	if err != nil {
		return "", err
	}
	projectID, err := strconv.ParseInt(acctest.ProjectID(), 10, 64)
	if err != nil {
		return "", err
	}
	p, err := client.Cloud.Ports.Get(context.Background(), portID, cloud.PortGetParams{ProjectID: param.NewOpt(projectID)})
	if err != nil {
		return "", err
	}
	if len(p.IPAssignments) == 0 {
		return "", fmt.Errorf("port %s has no IP assignments", portID)
	}
	return p.IPAssignments[0].IPAddress, nil
}

// TestAccCloudPort_explicitProjectAndRegion checks that a port takes its project and region only from
// its configuration and its import ID. The acceptance environment sets GCORE_CLOUD_PROJECT_ID and
// GCORE_CLOUD_REGION_ID, so the steps also show that the provider defaults do not fill them.
func TestAccCloudPort_explicitProjectAndRegion(t *testing.T) {
	// The IDs below are parsed before resource.ParallelTest can skip the test without TF_ACC.
	if os.Getenv(resource.EnvTfAcc) == "" {
		t.Skipf("set %s to run acceptance tests", resource.EnvTfAcc)
	}
	withoutIDs := fmt.Sprintf(`
resource "gcore_cloud_port" "test" {
  tags = { %[1]s }
}`, acctest.OwnershipTagHCL())
	config := testAccCloudPortPublicConfig()
	projectID, err := strconv.ParseInt(acctest.ProjectID(), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	regionID, err := strconv.ParseInt(acctest.RegionID(), 10, 64)
	if err != nil {
		t.Fatal(err)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudPortDestroy),
		Steps: []resource.TestStep{
			{
				Config:      withoutIDs,
				ExpectError: regexp.MustCompile(`The argument "(project_id|region_id)" is required`),
			},
			{
				Config: config,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(port, tfjsonpath.New("project_id"), knownvalue.Int64Exact(projectID)),
					statecheck.ExpectKnownValue(port, tfjsonpath.New("region_id"), knownvalue.Int64Exact(regionID)),
				},
			},
			{
				ResourceName:      port,
				ImportState:       true,
				ImportStateIdFunc: acctest.BuildImportID(port, "id"),
				ExpectError:       regexp.MustCompile(`invalid ID`),
			},
			{
				ResourceName:      port,
				ImportState:       true,
				ImportStateIdFunc: acctest.BuildImportID(port, "project_id", "id"),
				ImportStateVerify: true,
			},
			{
				ResourceName:      port,
				Config:            config,
				ImportState:       true,
				ImportStateKind:   resource.ImportBlockWithID,
				ImportStateIdFunc: acctest.BuildImportID(port, "project_id", "id"),
				ImportPlanChecks: resource.ImportPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(port, plancheck.ResourceActionNoop)},
				},
			},
		},
	})
}

// TestAccCloudPort_tags removes one tag, then clears all user tags with an empty map.
func TestAccCloudPort_tags(t *testing.T) {
	sameID := keepsUUID(port)
	owner := acctest.OwnershipTagHCL()
	withTags := func(tags string) string {
		return fmt.Sprintf(`
resource "gcore_cloud_port" "test" {
  project_id = %[1]s
  region_id  = %[2]s
  tags       = { %[3]s }
}`, acctest.ProjectID(), acctest.RegionID(), tags)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudPortDestroy),
		Steps: []resource.TestStep{
			{
				Config: withTags(owner + `, env = "test", team = "dx"`),
				ConfigStateChecks: []statecheck.StateCheck{
					sameID(),
					statecheck.ExpectKnownValue(port, tfjsonpath.New("tags").AtMapKey("team"), knownvalue.StringExact("dx")),
				},
			},
			{
				Config:           withTags(owner + `, env = "prod"`),
				ConfigPlanChecks: updatesInPlace(port),
				ConfigStateChecks: []statecheck.StateCheck{
					sameID(),
					statecheck.ExpectKnownValue(port, tfjsonpath.New("tags"), knownvalue.MapSizeExact(2)),
					statecheck.ExpectKnownValue(port, tfjsonpath.New("tags").AtMapKey("env"), knownvalue.StringExact("prod")),
				},
			},
			{
				// The sweeper cannot find a port without the ownership tag, so this step keeps
				// the port only as long as the test runs.
				Config:           withTags(""),
				ConfigPlanChecks: updatesInPlace(port),
				ConfigStateChecks: []statecheck.StateCheck{
					sameID(),
					statecheck.ExpectKnownValue(port, tfjsonpath.New("tags"), knownvalue.MapSizeExact(0)),
				},
			},
		},
	})
}

// TestAccCloudPort_securityGroups replaces the groups of a port, then disables port security.
func TestAccCloudPort_securityGroups(t *testing.T) {
	rName := acctest.RandomName()
	sameID := keepsUUID(port)
	config := func(settings string) string {
		return testAccCloudPortNetworkConfig(rName) + fmt.Sprintf(`
resource "gcore_cloud_security_group" "a" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = "%[3]s-a"
}

resource "gcore_cloud_security_group" "b" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = "%[3]s-b"
}

resource "gcore_cloud_port" "test" {
  project_id     = %[1]s
  region_id      = %[2]s
  network_id     = gcore_cloud_network.test.id
  ip_assignments = [{ subnet_id = gcore_cloud_network_subnet.v4.id }]
  tags           = { %[4]s }
%[5]s
}`, acctest.ProjectID(), acctest.RegionID(), rName, acctest.OwnershipTagHCL(), settings)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudPortDestroy),
		Steps: []resource.TestStep{
			{
				Config: config(`  security_group_ids = [gcore_cloud_security_group.a.id]`),
				ConfigStateChecks: []statecheck.StateCheck{
					sameID(),
					statecheck.ExpectKnownValue(port, tfjsonpath.New("security_group_ids"), knownvalue.SetSizeExact(1)),
				},
			},
			{
				Config:           config(`  security_group_ids = [gcore_cloud_security_group.b.id, gcore_cloud_security_group.a.id]`),
				ConfigPlanChecks: updatesInPlace(port),
				ConfigStateChecks: []statecheck.StateCheck{
					sameID(),
					statecheck.ExpectKnownValue(port, tfjsonpath.New("security_group_ids"), knownvalue.SetSizeExact(2)),
				},
			},
			{
				Config: config(`  port_security_enabled = false
  security_group_ids    = []
  allowed_address_pairs = []`),
				ConfigPlanChecks: updatesInPlace(port),
				ConfigStateChecks: []statecheck.StateCheck{
					sameID(),
					statecheck.ExpectKnownValue(port, tfjsonpath.New("port_security_enabled"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(port, tfjsonpath.New("security_group_ids"), knownvalue.SetSizeExact(0)),
				},
			},
		},
	})
}

// TestAccCloudPort_vip shares the address of one port with two target ports through allowed
// address pairs, removes one pair, then clears the pairs. Destroy deletes the targets first,
// because they reference the address of the owner.
func TestAccCloudPort_vip(t *testing.T) {
	rName := acctest.RandomName()
	config := func(first, second string) string {
		return testAccCloudPortNetworkConfig(rName) + fmt.Sprintf(`
resource "gcore_cloud_port" "vip" {
  project_id     = %[1]s
  region_id      = %[2]s
  network_id     = gcore_cloud_network.test.id
  ip_assignments = [{ subnet_id = gcore_cloud_network_subnet.v4.id, ip_address = "10.0.0.100" }]
  tags           = { %[3]s }
}

resource "gcore_cloud_port" "extra" {
  project_id     = %[1]s
  region_id      = %[2]s
  network_id     = gcore_cloud_network.test.id
  ip_assignments = [{ subnet_id = gcore_cloud_network_subnet.v4.id, ip_address = "10.0.0.101" }]
  tags           = { %[3]s }
}

resource "gcore_cloud_port" "first" {
  project_id            = %[1]s
  region_id             = %[2]s
  network_id            = gcore_cloud_network.test.id
  ip_assignments        = [{ subnet_id = gcore_cloud_network_subnet.v4.id }]
  allowed_address_pairs = [%[4]s]
  tags                  = { %[3]s }
}

resource "gcore_cloud_port" "second" {
  project_id            = %[1]s
  region_id             = %[2]s
  network_id            = gcore_cloud_network.test.id
  ip_assignments        = [{ subnet_id = gcore_cloud_network_subnet.v4.id }]
  allowed_address_pairs = [%[5]s]
  tags                  = { %[3]s }
}`, acctest.ProjectID(), acctest.RegionID(), acctest.OwnershipTagHCL(), first, second)
	}
	const vip = `{ ip_address = gcore_cloud_port.vip.ip_assignments[0].ip_address }`
	const extra = `{ ip_address = gcore_cloud_port.extra.ip_assignments[0].ip_address }`
	sameFirst := keepsUUID("gcore_cloud_port.first")
	sameVIP := keepsUUID("gcore_cloud_port.vip")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudPortDestroy),
		Steps: []resource.TestStep{
			{
				Config: config(vip+", "+extra, vip),
				ConfigStateChecks: []statecheck.StateCheck{
					sameFirst(), sameVIP(),
					statecheck.ExpectKnownValue("gcore_cloud_port.first", tfjsonpath.New("allowed_address_pairs"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{"ip_address": knownvalue.StringExact("10.0.0.100")}),
						knownvalue.ObjectExact(map[string]knownvalue.Check{"ip_address": knownvalue.StringExact("10.0.0.101")}),
					})),
					statecheck.ExpectKnownValue("gcore_cloud_port.second", tfjsonpath.New("allowed_address_pairs"), knownvalue.SetSizeExact(1)),
					statecheck.ExpectKnownValue("gcore_cloud_port.vip", tfjsonpath.New("ip_assignments").AtSliceIndex(0).AtMapKey("ip_address"),
						knownvalue.StringExact("10.0.0.100")),
				},
			},
			{
				Config:           config(extra, vip),
				ConfigPlanChecks: updatesInPlace("gcore_cloud_port.first"),
				ConfigStateChecks: []statecheck.StateCheck{
					sameFirst(), sameVIP(),
					statecheck.ExpectKnownValue("gcore_cloud_port.first", tfjsonpath.New("allowed_address_pairs"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{"ip_address": knownvalue.StringExact("10.0.0.101")}),
					})),
					statecheck.ExpectKnownValue("gcore_cloud_port.second", tfjsonpath.New("allowed_address_pairs"), knownvalue.SetSizeExact(1)),
				},
			},
			{
				Config:           config("", ""),
				ConfigPlanChecks: updatesInPlace("gcore_cloud_port.first", "gcore_cloud_port.second"),
				ConfigStateChecks: []statecheck.StateCheck{
					sameFirst(), sameVIP(),
					statecheck.ExpectKnownValue("gcore_cloud_port.first", tfjsonpath.New("allowed_address_pairs"), knownvalue.SetSizeExact(0)),
					statecheck.ExpectKnownValue("gcore_cloud_port.second", tfjsonpath.New("allowed_address_pairs"), knownvalue.SetSizeExact(0)),
				},
			},
		},
	})
}

// TestAccCloudPort_referencedDeleteFails puts the address of a port into the address pairs of
// another port outside Terraform. The API then rejects the delete of the first port. The
// provider reports the error, keeps the port in state, and does not change the other port.
func TestAccCloudPort_referencedDeleteFails(t *testing.T) {
	rName := acctest.RandomName()
	owner := fmt.Sprintf(`
resource "gcore_cloud_port" "owner" {
  project_id     = %[1]s
  region_id      = %[2]s
  network_id     = gcore_cloud_network.test.id
  ip_assignments = [{ subnet_id = gcore_cloud_network_subnet.v4.id, ip_address = "10.0.0.110" }]
  tags           = { %[3]s }
}
`, acctest.ProjectID(), acctest.RegionID(), acctest.OwnershipTagHCL())
	target := func(pairs string) string {
		return fmt.Sprintf(`
resource "gcore_cloud_port" "target" {
  project_id            = %[1]s
  region_id             = %[2]s
  network_id            = gcore_cloud_network.test.id
  ip_assignments        = [{ subnet_id = gcore_cloud_network_subnet.v4.id }]
  allowed_address_pairs = [%[3]s]
  tags                  = { %[4]s }
}
`, acctest.ProjectID(), acctest.RegionID(), pairs, acctest.OwnershipTagHCL())
	}
	network := testAccCloudPortNetworkConfig(rName)
	const pair = `{ ip_address = "10.0.0.110" }`
	// The reference makes destroy delete the target before the owner.
	const ownerPair = `{ ip_address = gcore_cloud_port.owner.ip_assignments[0].ip_address }`
	var targetID string

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudPortDestroy),
		Steps: []resource.TestStep{
			{
				Config: network + owner + target(""),
				Check: func(s *terraform.State) error {
					targetID = s.RootModule().Resources["gcore_cloud_port.target"].Primary.ID
					return addAddressPairOutOfBand(targetID, "10.0.0.110")
				},
				ExpectNonEmptyPlan: true,
			},
			{
				// The owner leaves the configuration. The target keeps the pair of the other client.
				Config:      network + target(pair),
				ExpectError: regexp.MustCompile(`(?i)resource-in-use|other resources use the`),
			},
			{
				// The owner is still in state, and the target still holds the pair.
				Config:           network + owner + target(ownerPair),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cloud_port.target", tfjsonpath.New("allowed_address_pairs"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{"ip_address": knownvalue.StringExact("10.0.0.110")}),
					})),
				},
			},
		},
	})
}

// addAddressPairOutOfBand adds an address pair to a port with the SDK, as another client would.
func addAddressPairOutOfBand(portID, address string) error {
	client, err := acctest.NewGcoreClient()
	if err != nil {
		return err
	}
	projectID, err := strconv.ParseInt(acctest.ProjectID(), 10, 64)
	if err != nil {
		return err
	}
	_, err = client.Cloud.Ports.UpdateAndPoll(context.Background(), portID, cloud.PortUpdateParams{
		ProjectID:           param.NewOpt(projectID),
		AllowedAddressPairs: []cloud.PortUpdateParamsAllowedAddressPair{{IPAddress: address}},
	})
	return err
}

// TestAccCloudPort_platformManaged imports the DHCP port of a test network. The platform manages
// it, so the API rejects a change. The provider reports the rejection, and a removed block then
// takes the port out of state without a delete.
func TestAccCloudPort_platformManaged(t *testing.T) {
	rName := acctest.RandomName()
	base := testAccCloudPortNetworkConfig(rName)
	network := base + fmt.Sprintf(`
data "gcore_cloud_ports" "dhcp" {
  project_id                 = %[1]s
  network_ids                = [gcore_cloud_network.test.id]
  attached_to_resource_types = ["dhcp"]
  depends_on                 = [gcore_cloud_network_subnet.v4]
}
`, acctest.ProjectID())
	managed := network + fmt.Sprintf(`
import {
  to = gcore_cloud_port.managed
  id = "%[1]s/${data.gcore_cloud_ports.dhcp.items[0].id}"
}

resource "gcore_cloud_port" "managed" {
  project_id = %[1]s
  region_id  = %[2]s
  network_id = gcore_cloud_network.test.id
  tags       = { owner = "terraform" }
}
`, acctest.ProjectID(), acctest.RegionID())
	removed := network + `
removed {
  from = gcore_cloud_port.managed
  lifecycle {
    destroy = false
  }
}
`

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// The port list shows a new DHCP port after a delay, so wait for it.
				Config: base,
				Check: func(s *terraform.State) error {
					return waitForDHCPPort(s.RootModule().Resources["gcore_cloud_network.test"].Primary.ID)
				},
			},
			{
				Config: network,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("data.gcore_cloud_ports.dhcp", tfjsonpath.New("items").AtSliceIndex(0).AtMapKey("managed_by"),
						knownvalue.ObjectPartial(map[string]knownvalue.Check{"type": knownvalue.StringExact("network")})),
				},
			},
			{
				Config:      managed,
				ExpectError: regexp.MustCompile(`(?i)platform manages the port`),
			},
			{
				Config: removed,
			},
		},
	})
}

// waitForDHCPPort waits until the port list shows a DHCP port of the network.
func waitForDHCPPort(networkID string) error {
	client, err := acctest.NewGcoreClient()
	if err != nil {
		return err
	}
	projectID, err := strconv.ParseInt(acctest.ProjectID(), 10, 64)
	if err != nil {
		return err
	}
	for range 36 {
		page, err := client.Cloud.Ports.List(context.Background(), cloud.PortListParams{
			ProjectID:               param.NewOpt(projectID),
			NetworkIDs:              []string{networkID},
			AttachedToResourceTypes: []string{"dhcp"},
		})
		if err != nil {
			return err
		}
		if len(page.Results) > 0 {
			return nil
		}
		time.Sleep(5 * time.Second)
	}
	return fmt.Errorf("network %s has no DHCP port in the port list after 3 minutes", networkID)
}

// TestAccCloudPort_attachedDeleteFails attaches a port to an instance outside Terraform. The API
// then rejects the delete of the port. The provider reports the error, keeps the port in state,
// and does not detach it from the instance.
func TestAccCloudPort_attachedDeleteFails(t *testing.T) {
	rName := acctest.RandomName()
	network := testAccCloudPortNetworkConfig(rName) + fmt.Sprintf(`
resource "gcore_cloud_volume" "boot" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = "%[3]s-boot"
  size       = 10
  type_name  = "ssd_hiiops"
  source     = "image"
  image_id   = %[4]q
}
`, acctest.ProjectID(), acctest.RegionID(), rName, acctest.LatestUbuntuImageID(t))
	withPort := network + fmt.Sprintf(`
resource "gcore_cloud_port" "test" {
  project_id     = %[1]s
  region_id      = %[2]s
  network_id     = gcore_cloud_network.test.id
  ip_assignments = [{ subnet_id = gcore_cloud_network_subnet.v4.id }]
  tags           = { %[3]s }
}
`, acctest.ProjectID(), acctest.RegionID(), acctest.OwnershipTagHCL())
	var portID, instanceID string
	// The instance blocks the destroy of the port and the volume. Delete it before the
	// destroy that follows a failed step.
	deleteInstance := func() error {
		if instanceID == "" {
			return nil
		}
		if err := deleteInstanceOutOfBand(instanceID); err != nil {
			return fmt.Errorf("delete instance %s: %w", instanceID, err)
		}
		instanceID = ""
		return nil
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudPortDestroy),
		ErrorCheck: func(err error) error {
			if cleanupErr := deleteInstance(); cleanupErr != nil {
				return fmt.Errorf("%w; %w", err, cleanupErr)
			}
			return err
		},
		Steps: []resource.TestStep{
			{
				Config: withPort,
				Check: func(s *terraform.State) error {
					portID = s.RootModule().Resources[port].Primary.ID
					volumeID := s.RootModule().Resources["gcore_cloud_volume.boot"].Primary.ID
					id, err := createInstanceOutOfBand(rName, volumeID, portID)
					instanceID = id
					return err
				},
			},
			{
				// The port leaves the configuration while the instance uses it.
				Config:      network,
				ExpectError: regexp.MustCompile(`(?i)resource-in-use|other resources use the`),
			},
			{
				// The port is still in state and still attached to the same instance.
				Config:           withPort,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
				Check: func(s *terraform.State) error {
					if id := s.RootModule().Resources[port].Primary.ID; id != portID {
						return fmt.Errorf("port ID changed from %s to %s", portID, id)
					}
					return checkPortAttachedTo(portID, instanceID)
				},
			},
			{
				// Delete the instance and keep its port, so that the destroy can delete the port.
				PreConfig: func() {
					if err := deleteInstance(); err != nil {
						t.Fatal(err)
					}
				},
				Config: withPort,
			},
		},
	})
}

// createInstanceOutOfBand creates an instance with the global instance API, as another client would.
func createInstanceOutOfBand(name, volumeID, portID string) (string, error) {
	client, err := acctest.NewGcoreClient()
	if err != nil {
		return "", err
	}
	projectID, err := strconv.ParseInt(acctest.ProjectID(), 10, 64)
	if err != nil {
		return "", err
	}
	regionID, err := strconv.ParseInt(acctest.RegionID(), 10, 64)
	if err != nil {
		return "", err
	}
	instance, err := client.Cloud.Instances.NewAndPoll(context.Background(), cloud.InstanceNewParams{
		ProjectID:    param.NewOpt(projectID),
		RegionID:     regionID,
		Name:         param.NewOpt(name),
		FlavorName:   "g1-standard-1-2",
		BootVolumeID: volumeID,
		Interfaces:   []cloud.InstanceNewParamsInterface{{PortID: portID}},
	})
	if err != nil {
		return "", err
	}
	return instance.ID, nil
}

// deleteInstanceOutOfBand deletes an instance and keeps its ports and volumes.
func deleteInstanceOutOfBand(instanceID string) error {
	client, err := acctest.NewGcoreClient()
	if err != nil {
		return err
	}
	projectID, err := strconv.ParseInt(acctest.ProjectID(), 10, 64)
	if err != nil {
		return err
	}
	err = client.Cloud.Instances.DeleteAndPoll(context.Background(), instanceID, cloud.InstanceDeleteParams{
		ProjectID: param.NewOpt(projectID),
	})
	if acctest.IsNotFoundError(err) {
		return nil
	}
	return err
}

// checkPortAttachedTo checks with the SDK that the port is attached to the instance.
func checkPortAttachedTo(portID, instanceID string) error {
	client, err := acctest.NewGcoreClient()
	if err != nil {
		return err
	}
	projectID, err := strconv.ParseInt(acctest.ProjectID(), 10, 64)
	if err != nil {
		return err
	}
	p, err := client.Cloud.Ports.Get(context.Background(), portID, cloud.PortGetParams{ProjectID: param.NewOpt(projectID)})
	if err != nil {
		return err
	}
	if p.AttachedTo.ResourceID != instanceID {
		return fmt.Errorf("port %s is attached to %q, want instance %s", portID, p.AttachedTo.ResourceID, instanceID)
	}
	return nil
}

func TestAccCloudPortDataSources(t *testing.T) {
	rName := acctest.RandomName()
	config := testAccCloudPortPrivateConfig(rName, `{ subnet_id = gcore_cloud_network_subnet.v4.id }`) + fmt.Sprintf(`

data "gcore_cloud_port" "test" {
  project_id = %[1]s
  port_id    = gcore_cloud_port.test.id
}

data "gcore_cloud_ports" "by_network" {
  project_id  = %[1]s
  network_ids = [gcore_cloud_port.test.network_id]
}

data "gcore_cloud_ports" "by_region" {
  project_id = %[1]s
  region_ids = [%[2]s]
  ids        = [gcore_cloud_port.test.id]
}`, acctest.ProjectID(), acctest.RegionID())

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudPortDestroy),
		Steps: []resource.TestStep{
			{
				Config: config,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs("data.gcore_cloud_port.test", tfjsonpath.New("region_id"),
						port, tfjsonpath.New("region_id"), compare.ValuesSame()),
					statecheck.CompareValuePairs("data.gcore_cloud_port.test", tfjsonpath.New("ip_assignments"),
						port, tfjsonpath.New("ip_assignments"), compare.ValuesSame()),
					statecheck.ExpectKnownValue("data.gcore_cloud_port.test", tfjsonpath.New("mac_address"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("data.gcore_cloud_ports.by_region", tfjsonpath.New("items"), knownvalue.ListSizeExact(1)),
					statecheck.CompareValuePairs("data.gcore_cloud_ports.by_network", tfjsonpath.New("items").AtSliceIndex(0).AtMapKey("id"),
						port, tfjsonpath.New("id"), compare.ValuesSame()),
				},
			},
		},
	})
}

func testAccCloudPortPublicConfig() string {
	return fmt.Sprintf(`
resource "gcore_cloud_port" "test" {
  project_id = %[1]s
  region_id  = %[2]s
  tags       = { %[3]s }
}`, acctest.ProjectID(), acctest.RegionID(), acctest.OwnershipTagHCL())
}

func testAccCloudPortNetworkConfig(name string) string {
	return fmt.Sprintf(`
resource "gcore_cloud_network" "test" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = "%[3]s-net"
  type       = "vxlan"
}

resource "gcore_cloud_network_subnet" "v4" {
  project_id  = %[1]s
  region_id   = %[2]s
  name        = "%[3]s-v4"
  network_id  = gcore_cloud_network.test.id
  cidr        = "10.0.0.0/24"
  enable_dhcp = true
}

resource "gcore_cloud_network_subnet" "v6" {
  project_id  = %[1]s
  region_id   = %[2]s
  name        = "%[3]s-v6"
  network_id  = gcore_cloud_network.test.id
  cidr        = "fd00::/120"
  enable_dhcp = true
}
`, acctest.ProjectID(), acctest.RegionID(), name)
}

// testAccCloudPortPrivateConfig returns a port in the test network with the given assignments.
func testAccCloudPortPrivateConfig(name, assignments string) string {
	return testAccCloudPortNetworkConfig(name) + fmt.Sprintf(`
resource "gcore_cloud_port" "test" {
  project_id = %[1]s
  region_id  = %[2]s
  network_id = gcore_cloud_network.test.id
  ip_assignments = [
    %[3]s
  ]
  tags = { %[4]s }
}`, acctest.ProjectID(), acctest.RegionID(), strings.TrimSpace(assignments), acctest.OwnershipTagHCL())
}
