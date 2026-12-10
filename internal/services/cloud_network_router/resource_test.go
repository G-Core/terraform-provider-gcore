package cloud_network_router_test

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/gcore-go/option"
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

func TestAccCloudNetworkRouter_basic(t *testing.T) {
	rName := acctest.RandomName()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudNetworkRouterDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCloudNetworkRouterConfig(rName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cloud_network_router.test",
						tfjsonpath.New("name"), knownvalue.StringExact(rName)),
					statecheck.ExpectKnownValue("gcore_cloud_network_router.test",
						tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("gcore_cloud_network_router.test",
						tfjsonpath.New("status"), knownvalue.NotNull()),
				},
			},
		},
	})
}

func TestAccCloudNetworkRouter_update(t *testing.T) {
	rName := acctest.RandomName()
	rNameUpdated := acctest.RandomName()

	compareIDSame := statecheck.CompareValue(compare.ValuesSame())

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudNetworkRouterDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCloudNetworkRouterConfig(rName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cloud_network_router.test",
						tfjsonpath.New("name"), knownvalue.StringExact(rName)),
					compareIDSame.AddStateValue("gcore_cloud_network_router.test", tfjsonpath.New("id")),
				},
			},
			{
				Config: testAccCloudNetworkRouterConfig(rNameUpdated),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cloud_network_router.test",
						tfjsonpath.New("name"), knownvalue.StringExact(rNameUpdated)),
					compareIDSame.AddStateValue("gcore_cloud_network_router.test", tfjsonpath.New("id")),
				},
			},
		},
	})
}

func TestAccCloudNetworkRouter_import(t *testing.T) {
	rName := acctest.RandomName()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudNetworkRouterDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCloudNetworkRouterConfig(rName),
			},
			{
				ResourceName:      "gcore_cloud_network_router.test",
				ImportState:       true,
				ImportStateKind:   resource.ImportBlockWithID,
				ImportStateIdFunc: acctest.BuildImportID("gcore_cloud_network_router.test", "project_id", "region_id", "id"),
			},
		},
	})
}

func TestAccCloudNetworkRouter_removeGateway(t *testing.T) {
	const address = "gcore_cloud_network_router.test"
	rName := acctest.RandomName()
	withoutGateway := testAccCloudNetworkRouterConfig(rName)
	withGateway := fmt.Sprintf(`
resource "gcore_cloud_network_router" "test" {
  project_id            = %[1]s
  region_id             = %[2]s
  name                  = %[3]q
  external_gateway_info = { enable_snat = true }
}`, acctest.ProjectID(), acctest.RegionID(), rName)
	withNetworkID := fmt.Sprintf(`
data "gcore_cloud_networks" "external" {
  project_id = %[1]s
  region_id  = %[2]s
  external   = true
  owned_by   = "any"
  order_by   = "priority.desc"
  max_items  = 1
}

resource "gcore_cloud_network_router" "test" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = %[3]q
  external_gateway_info = {
    network_id  = data.gcore_cloud_networks.external.items[0].id
    enable_snat = true
  }
}`, acctest.ProjectID(), acctest.RegionID(), rName)
	compareIDSame := statecheck.CompareValue(compare.ValuesSame())
	compareNetworkSame := statecheck.CompareValue(compare.ValuesSame())
	var routerID string
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudNetworkRouterDestroy),
		Steps: []resource.TestStep{
			{
				Config: withGateway,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(address, tfjsonpath.New("external_gateway_info").AtMapKey("network_id"), knownvalue.NotNull()),
					compareIDSame.AddStateValue(address, tfjsonpath.New("id")),
					compareNetworkSame.AddStateValue(address, tfjsonpath.New("external_gateway_info").AtMapKey("network_id")),
				},
			},
			{
				ResourceName:      address,
				ImportState:       true,
				ImportStateKind:   resource.ImportBlockWithID,
				ImportStateIdFunc: acctest.BuildImportID(address, "project_id", "region_id", "id"),
			},
			{
				Config: strings.Replace(withGateway, "enable_snat = true", "enable_snat = false", 1),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate)},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(address, tfjsonpath.New("external_gateway_info").AtMapKey("enable_snat"), knownvalue.Bool(false)),
					compareIDSame.AddStateValue(address, tfjsonpath.New("id")),
					compareNetworkSame.AddStateValue(address, tfjsonpath.New("external_gateway_info").AtMapKey("network_id")),
				},
			},
			{
				Config: withoutGateway,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate)},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(address, tfjsonpath.New("external_gateway_info"), knownvalue.Null()),
					compareIDSame.AddStateValue(address, tfjsonpath.New("id")),
				},
			},
			{
				// the platform picks the network on update too. It must match
				// the network that the platform picked on create
				Config: withGateway,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate)},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					compareIDSame.AddStateValue(address, tfjsonpath.New("id")),
					compareNetworkSame.AddStateValue(address, tfjsonpath.New("external_gateway_info").AtMapKey("network_id")),
				},
				Check: storeRouterID(address, &routerID),
			},
			{
				// a gateway removed outside Terraform must show up in the plan
				PreConfig: func() { removeRouterGateway(t, routerID) },
				Config:    withGateway,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate)},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					compareIDSame.AddStateValue(address, tfjsonpath.New("id")),
					compareNetworkSame.AddStateValue(address, tfjsonpath.New("external_gateway_info").AtMapKey("network_id")),
				},
			},
			{
				// a configured network_id still adds the gateway. The first
				// external network by priority is the one that the platform picks
				PreConfig: func() { removeRouterGateway(t, routerID) },
				Config:    withNetworkID,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate)},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					compareIDSame.AddStateValue(address, tfjsonpath.New("id")),
					compareNetworkSame.AddStateValue(address, tfjsonpath.New("external_gateway_info").AtMapKey("network_id")),
				},
			},
		},
	})
}

func storeRouterID(address string, id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[address]
		if !ok {
			return fmt.Errorf("resource %s not found in state", address)
		}
		*id = rs.Primary.ID
		return nil
	}
}

// removeRouterGateway removes the router gateway through the API, like a user
// in the portal
func removeRouterGateway(t *testing.T, routerID string) {
	t.Helper()
	client, err := acctest.NewGcoreClient()
	if err != nil {
		t.Fatal(err)
	}
	projectID, _ := strconv.ParseInt(acctest.ProjectID(), 10, 64)
	regionID, _ := strconv.ParseInt(acctest.RegionID(), 10, 64)
	_, err = client.Cloud.Networks.Routers.UpdateAndPoll(
		context.Background(),
		routerID,
		cloud.NetworkRouterUpdateParams{ProjectID: param.NewOpt(projectID), RegionID: param.NewOpt(regionID)},
		option.WithRequestBody("application/json", []byte(`{"external_gateway_info":null}`)),
	)
	if err != nil {
		t.Fatalf("remove router gateway: %v", err)
	}
}

func testAccCheckCloudNetworkRouterDestroy(s *terraform.State) error {
	client, err := acctest.NewGcoreClient()
	if err != nil {
		return err
	}

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "gcore_cloud_network_router" {
			continue
		}

		projectID, err := strconv.ParseInt(rs.Primary.Attributes["project_id"], 10, 64)
		if err != nil {
			return fmt.Errorf("error parsing project_id: %w", err)
		}
		regionID, err := strconv.ParseInt(rs.Primary.Attributes["region_id"], 10, 64)
		if err != nil {
			return fmt.Errorf("error parsing region_id: %w", err)
		}

		_, err = client.Cloud.Networks.Routers.Get(context.Background(), rs.Primary.ID, cloud.NetworkRouterGetParams{
			ProjectID: param.NewOpt(projectID),
			RegionID:  param.NewOpt(regionID),
		})

		if err == nil {
			return fmt.Errorf("router %s still exists", rs.Primary.ID)
		}
		if !acctest.IsNotFoundError(err) {
			return fmt.Errorf("error checking router deletion: %w", err)
		}
	}
	return nil
}

func TestAccCloudNetworkRouter_updateRoutes(t *testing.T) {
	rName := acctest.RandomName()
	compareIDSame := statecheck.CompareValue(compare.ValuesSame())

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudNetworkRouterDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCloudNetworkRouterWithSubnetConfig(rName, ""),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cloud_network_router.test",
						tfjsonpath.New("name"), knownvalue.StringExact(rName)),
					compareIDSame.AddStateValue("gcore_cloud_network_router.test", tfjsonpath.New("id")),
				},
			},
			{
				// The nexthop must be another host on the subnet: 10.0.0.1 is the
				// gateway of the router's own interface, which the API rejects.
				Config: testAccCloudNetworkRouterWithSubnetConfig(rName, `
  routes = [{
    destination = "192.168.100.0/24"
    nexthop     = "10.0.0.10"
  }]`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cloud_network_router.test",
						tfjsonpath.New("name"), knownvalue.StringExact(rName)),
					statecheck.ExpectKnownValue("gcore_cloud_network_router.test",
						tfjsonpath.New("routes"), knownvalue.ListSizeExact(1)),
					compareIDSame.AddStateValue("gcore_cloud_network_router.test", tfjsonpath.New("id")),
				},
			},
		},
	})
}

func testAccCloudNetworkRouterConfig(name string) string {
	return fmt.Sprintf(`
resource "gcore_cloud_network_router" "test" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = %[3]q
}`, acctest.ProjectID(), acctest.RegionID(), name)
}

func testAccCloudNetworkRouterWithSubnetConfig(name string, routes string) string {
	return fmt.Sprintf(`
resource "gcore_cloud_network" "test" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = "%[3]s-net"
  type       = "vxlan"
}

resource "gcore_cloud_network_subnet" "test" {
  project_id  = %[1]s
  region_id   = %[2]s
  name        = "%[3]s-subnet"
  network_id  = gcore_cloud_network.test.id
  cidr        = "10.0.0.0/24"
  enable_dhcp = true
}

resource "gcore_cloud_network_router" "test" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = %[3]q
  interfaces = [{
    subnet_id = gcore_cloud_network_subnet.test.id
  }]
  %[4]s
}`, acctest.ProjectID(), acctest.RegionID(), name, routes)
}
