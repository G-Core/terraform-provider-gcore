package cloud_baremetal_server_test

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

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

const server = "gcore_cloud_baremetal_server.test"

func testAccCheckCloudBaremetalServerDestroy(s *terraform.State) error {
	client, err := acctest.NewGcoreClient()
	if err != nil {
		return err
	}
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "gcore_cloud_baremetal_server" {
			continue
		}
		params := cloud.BaremetalServerGetParams{}
		if v := rs.Primary.Attributes["project_id"]; v != "" {
			projectID, err := strconv.ParseInt(v, 10, 64)
			if err != nil {
				return fmt.Errorf("error parsing project_id: %w", err)
			}
			params.ProjectID = param.NewOpt(projectID)
		}
		_, err = client.Cloud.Baremetal.Servers.Get(context.Background(), rs.Primary.ID, params)
		if err == nil {
			return fmt.Errorf("bare metal server %s still exists", rs.Primary.ID)
		}
		if !acctest.IsNotFoundError(err) {
			return fmt.Errorf("error checking bare metal server deletion: %w", err)
		}
	}
	return nil
}

// bareMetalImageAndFlavor returns an Ubuntu image of the test region and a Linux flavor with free
// capacity that can boot it. GCORE_BAREMETAL_FLAVOR selects the flavor.
func bareMetalImageAndFlavor(t *testing.T) (imageID, flavorName string) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	ctx := context.Background()
	client, err := acctest.NewGcoreClient()
	if err != nil {
		t.Fatalf("failed to create the client: %s", err)
	}
	projectID, _ := strconv.ParseInt(acctest.ProjectID(), 10, 64)
	regionID, _ := strconv.ParseInt(acctest.RegionID(), 10, 64)

	images := client.Cloud.Baremetal.Images.ListAutoPaging(ctx, cloud.BaremetalImageListParams{
		ProjectID: param.NewOpt(projectID),
		RegionID:  param.NewOpt(regionID),
		Name:      param.NewOpt("ubuntu"),
	})
	for images.Next() {
		image := images.Current()
		if image.Architecture == "x86_64" && image.ID > imageID {
			imageID = image.ID
		}
	}
	if err := images.Err(); err != nil {
		t.Fatalf("failed to list bare metal images: %s", err)
	}
	if imageID == "" {
		t.Skip("the test region has no Ubuntu x86_64 bare metal image")
	}

	wanted := os.Getenv("GCORE_BAREMETAL_FLAVOR")
	flavors := client.Cloud.Baremetal.Flavors.ListAutoPaging(ctx, cloud.BaremetalFlavorListParams{
		ProjectID:             param.NewOpt(projectID),
		RegionIDs:             []int64{regionID},
		CompatibleWithImageID: param.NewOpt(imageID),
		OrderBy:               cloud.BaremetalFlavorListParamsOrderByRamMibAsc,
	})
	for flavors.Next() {
		flavor := flavors.Current()
		if flavor.Capacity-flavor.ReservedCapacity < 1 || strings.Contains(flavor.Name, "gpu") {
			continue
		}
		if wanted == "" || wanted == flavor.Name {
			return imageID, flavor.Name
		}
	}
	if err := flavors.Err(); err != nil {
		t.Fatalf("failed to list bare metal flavors: %s", err)
	}
	t.Skip("the test region has no bare metal flavor with free capacity")
	return "", ""
}

func testAccCloudBaremetalServerConfig(rName, imageID, flavorName, name, tags, interfaces string) string {
	return fmt.Sprintf(`
resource "gcore_cloud_network" "test" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = %[3]q
  type       = "vlan"
}

resource "gcore_cloud_network_subnet" "test" {
  project_id = %[1]s
  region_id  = %[2]s
  network_id = gcore_cloud_network.test.id
  name       = "%[3]s-subnet"
  cidr       = "192.168.91.0/24"
}

resource "gcore_cloud_port" "public" {
  project_id         = %[1]s
  region_id          = %[2]s
  security_group_ids = []
  tags               = { %[4]s }
}

resource "gcore_cloud_port" "private" {
  project_id         = %[1]s
  region_id          = %[2]s
  network_id         = gcore_cloud_network.test.id
  ip_assignments     = [{ subnet_id = gcore_cloud_network_subnet.test.id }]
  security_group_ids = []
  tags               = { %[4]s }
}

resource "gcore_cloud_baremetal_server" "test" {
  project_id  = %[1]s
  region_id   = %[2]s
  flavor_name = %[6]q
  image_id    = %[5]q
  name        = %[7]q
  user_data   = "#cloud-config\npackage_update: false\n"
  interfaces  = %[9]s
%[8]s
}

data "gcore_cloud_baremetal_server" "test" {
  project_id = %[1]s
  server_id  = gcore_cloud_baremetal_server.test.id
}

data "gcore_cloud_baremetal_servers" "test" {
  project_id = %[1]s
  ids        = [gcore_cloud_baremetal_server.test.id]
}
`, acctest.ProjectID(), acctest.RegionID(), rName, acctest.OwnershipTagHCL(), imageID, flavorName, name, tags, interfaces)
}

// TestAccCloudBaremetalServer_lifecycle creates one server, changes its name, tags and
// interfaces in place and rebuilds it. One server covers all steps, because a bare metal create takes minutes.
func TestAccCloudBaremetalServer_lifecycle(t *testing.T) {
	imageID, flavorName := bareMetalImageAndFlavor(t)
	rName := acctest.RandomName()

	const (
		onePort  = `[{ port_id = gcore_cloud_port.public.id }]`
		twoPorts = `[{ port_id = gcore_cloud_port.public.id }, { port_id = gcore_cloud_port.private.id }]`
	)
	config := func(name, tags, interfaces string) string {
		return testAccCloudBaremetalServerConfig(rName, imageID, flavorName, name, tags, interfaces)
	}
	sameID := statecheck.CompareValue(compare.ValuesSame())
	keepsID := func() statecheck.StateCheck { return sameID.AddStateValue(server, tfjsonpath.New("id")) }
	inPlace := resource.ConfigPlanChecks{
		PreApply:             []plancheck.PlanCheck{plancheck.ExpectResourceAction(server, plancheck.ResourceActionUpdate)},
		PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudBaremetalServerDestroy),
		Steps: []resource.TestStep{
			{
				// Omitted tags and port_group take the API values.
				Config: config(rName, "", onePort),
				ConfigStateChecks: []statecheck.StateCheck{
					keepsID(),
					statecheck.ExpectKnownValue(server, tfjsonpath.New("status"), knownvalue.StringExact("active")),
					statecheck.ExpectKnownValue(server, tfjsonpath.New("tags"), knownvalue.MapSizeExact(0)),
					statecheck.ExpectKnownValue(server, tfjsonpath.New("interfaces"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(server, tfjsonpath.New("interfaces").AtSliceIndex(0).AtMapKey("port_group"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("data.gcore_cloud_baremetal_server.test", tfjsonpath.New("name"), knownvalue.StringExact(rName)),
					statecheck.ExpectKnownValue("data.gcore_cloud_baremetal_servers.test", tfjsonpath.New("items"), knownvalue.ListSizeExact(1)),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config:           config(rName+"-renamed", `tags = { env = "test", team = "dx" }`, onePort),
				ConfigPlanChecks: inPlace,
				ConfigStateChecks: []statecheck.StateCheck{
					keepsID(),
					statecheck.ExpectKnownValue(server, tfjsonpath.New("name"), knownvalue.StringExact(rName+"-renamed")),
					statecheck.ExpectKnownValue(server, tfjsonpath.New("tags"), knownvalue.MapSizeExact(2)),
				},
			},
			{
				// A removed tag key is deleted, and a new port goes to the end of the list.
				Config:           config(rName+"-renamed", `tags = { env = "test" }`, twoPorts),
				ConfigPlanChecks: inPlace,
				ConfigStateChecks: []statecheck.StateCheck{
					keepsID(),
					statecheck.ExpectKnownValue(server, tfjsonpath.New("tags"), knownvalue.MapSizeExact(1)),
					statecheck.ExpectKnownValue(server, tfjsonpath.New("interfaces"), knownvalue.ListSizeExact(2)),
					statecheck.CompareValuePairs(server, tfjsonpath.New("interfaces").AtSliceIndex(1).AtMapKey("port_id"),
						"gcore_cloud_port.private", tfjsonpath.New("id"), compare.ValuesSame()),
				},
			},
			{
				// No response returns user_data, so the import cannot verify it.
				ResourceName:            server,
				ImportState:             true,
				ImportStateIdFunc:       acctest.BuildImportID(server, "project_id", "id"),
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"user_data"},
			},
			{
				// The server keeps the detached port, and an empty map clears the tags.
				Config:           config(rName+"-renamed", `tags = {}`, onePort),
				ConfigPlanChecks: inPlace,
				ConfigStateChecks: []statecheck.StateCheck{
					keepsID(),
					statecheck.ExpectKnownValue(server, tfjsonpath.New("tags"), knownvalue.MapSizeExact(0)),
					statecheck.ExpectKnownValue(server, tfjsonpath.New("interfaces"), knownvalue.ListSizeExact(1)),
				},
			},
			{
				// New user data rebuilds the server in place. The same apply renames it.
				Config:           strings.Replace(config(rName, `tags = {}`, onePort), "package_update: false", "package_update: true", 1),
				ConfigPlanChecks: inPlace,
				ConfigStateChecks: []statecheck.StateCheck{
					keepsID(),
					statecheck.ExpectKnownValue(server, tfjsonpath.New("name"), knownvalue.StringExact(rName)),
					statecheck.ExpectKnownValue(server, tfjsonpath.New("status"), knownvalue.StringExact("active")),
					statecheck.ExpectKnownValue(server, tfjsonpath.New("interfaces"), knownvalue.ListSizeExact(1)),
				},
			},
		},
	})
}
