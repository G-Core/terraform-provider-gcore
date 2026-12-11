package cloud_instance_test

import (
	"context"
	"fmt"
	"strconv"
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

const instance = "gcore_cloud_instance.test"

func testAccCheckCloudInstanceDestroy(s *terraform.State) error {
	client, err := acctest.NewGcoreClient()
	if err != nil {
		return err
	}

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "gcore_cloud_instance" {
			continue
		}

		projectID, err := strconv.ParseInt(rs.Primary.Attributes["project_id"], 10, 64)
		if err != nil {
			return fmt.Errorf("error parsing project_id: %w", err)
		}

		_, err = client.Cloud.Instances.Get(context.Background(), rs.Primary.ID, cloud.InstanceGetParams{
			ProjectID: param.NewOpt(projectID),
		})
		if err == nil {
			return fmt.Errorf("cloud instance %s still exists", rs.Primary.ID)
		}
		if !acctest.IsNotFoundError(err) {
			return fmt.Errorf("error checking instance deletion: %w", err)
		}
	}
	return nil
}

// testAccCloudInstancePrereqs declares what an instance needs: a boot volume, two data volumes,
// a public port, a port in a private subnet and a placement group. Volumes and ports outlive the
// instance, so a test can attach and detach them.
func testAccCloudInstancePrereqs(name, imageID string) string {
	return fmt.Sprintf(`
resource "gcore_cloud_volume" "boot" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = "%[3]s-boot"
  source     = "image"
  image_id   = %[4]q
  size       = 10
  type_name  = "ssd_hiiops"
}

resource "gcore_cloud_volume" "data" {
  count = 2

  project_id = %[1]s
  region_id  = %[2]s
  name       = "%[3]s-data-${count.index}"
  source     = "new-volume"
  size       = 1
  type_name  = "standard"
}

resource "gcore_cloud_network" "private" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = "%[3]s-net"
}

resource "gcore_cloud_network_subnet" "private" {
  project_id = %[1]s
  region_id  = %[2]s
  network_id = gcore_cloud_network.private.id
  name       = "%[3]s-subnet"
  cidr       = "192.168.58.0/24"
}

resource "gcore_cloud_port" "public" {
  project_id = %[1]s
  region_id  = %[2]s
  tags       = { %[5]s }
}

resource "gcore_cloud_port" "private" {
  project_id     = %[1]s
  region_id      = %[2]s
  network_id     = gcore_cloud_network.private.id
  ip_assignments = [{ subnet_id = gcore_cloud_network_subnet.private.id }]
  tags           = { %[5]s }
}

resource "gcore_cloud_placement_group" "test" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = "%[3]s-group"
  policy     = "soft-anti-affinity"
}
`, acctest.ProjectID(), acctest.RegionID(), name, imageID, acctest.OwnershipTagHCL())
}

// testAccCloudInstanceLifecycleConfig declares the instance with the given flavor and extra
// arguments, such as tags, interfaces, data volumes and the placement group.
func testAccCloudInstanceLifecycleConfig(name, imageID, flavor, extra string) string {
	return testAccCloudInstancePrereqs(name, imageID) + fmt.Sprintf(`
resource "gcore_cloud_instance" "test" {
  project_id     = %[1]s
  region_id      = %[2]s
  name           = %[3]q
  flavor_name    = %[4]q
  boot_volume_id = gcore_cloud_volume.boot.id
%[5]s
}

data "gcore_cloud_instance" "test" {
  project_id  = %[1]s
  instance_id = gcore_cloud_instance.test.id
}

data "gcore_cloud_instances" "test" {
  project_id = %[1]s
  ids        = [gcore_cloud_instance.test.id]
}
`, acctest.ProjectID(), acctest.RegionID(), name, flavor, extra)
}

// TestAccCloudInstance_basic creates one instance and changes its tags, flavor, ports, data
// volumes and placement group in place. Each change keeps the instance and leaves an empty plan.
func TestAccCloudInstance_basic(t *testing.T) {
	rName := acctest.RandomName()
	imageID := acctest.LatestUbuntuImageID(t)

	const (
		onePort  = `interfaces = [{ port_id = gcore_cloud_port.public.id }]`
		twoPorts = `interfaces = [{ port_id = gcore_cloud_port.public.id }, { port_id = gcore_cloud_port.private.id }]`
	)
	config := func(flavor string, extra ...string) string {
		args := ""
		for _, e := range extra {
			args += "  " + e + "\n"
		}
		return testAccCloudInstanceLifecycleConfig(rName, imageID, flavor, args)
	}
	sameID := statecheck.CompareValue(compare.ValuesSame())
	keepsID := func() statecheck.StateCheck { return sameID.AddStateValue(instance, tfjsonpath.New("id")) }
	inPlace := resource.ConfigPlanChecks{
		PreApply:             []plancheck.PlanCheck{plancheck.ExpectResourceAction(instance, plancheck.ResourceActionUpdate)},
		PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudInstanceDestroy),
		Steps: []resource.TestStep{
			{
				// Omitted tags and data volumes take the API values.
				Config: config("g1-standard-1-2", onePort),
				ConfigStateChecks: []statecheck.StateCheck{
					keepsID(),
					statecheck.ExpectKnownValue(instance, tfjsonpath.New("status"), knownvalue.StringExact("active")),
					statecheck.ExpectKnownValue(instance, tfjsonpath.New("tags"), knownvalue.MapSizeExact(0)),
					statecheck.ExpectKnownValue(instance, tfjsonpath.New("data_volume_ids"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(instance, tfjsonpath.New("placement_group_id"), knownvalue.Null()),
					statecheck.ExpectKnownValue("data.gcore_cloud_instance.test", tfjsonpath.New("name"), knownvalue.StringExact(rName)),
					statecheck.ExpectKnownValue("data.gcore_cloud_instances.test", tfjsonpath.New("items"), knownvalue.ListSizeExact(1)),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config:           config("g1-standard-2-4", onePort, `tags = { env = "test", team = "dx" }`),
				ConfigPlanChecks: inPlace,
				ConfigStateChecks: []statecheck.StateCheck{
					keepsID(),
					statecheck.ExpectKnownValue(instance, tfjsonpath.New("flavor_name"), knownvalue.StringExact("g1-standard-2-4")),
					statecheck.ExpectKnownValue(instance, tfjsonpath.New("tags"), knownvalue.MapSizeExact(2)),
				},
			},
			{
				// A removed tag key is deleted. A new port goes to the end of the list.
				Config: config("g1-standard-2-4", twoPorts,
					`tags = { env = "test" }`,
					`data_volume_ids = gcore_cloud_volume.data[*].id`,
					`placement_group_id = gcore_cloud_placement_group.test.id`),
				ConfigPlanChecks: inPlace,
				ConfigStateChecks: []statecheck.StateCheck{
					keepsID(),
					statecheck.ExpectKnownValue(instance, tfjsonpath.New("tags"), knownvalue.MapSizeExact(1)),
					statecheck.ExpectKnownValue(instance, tfjsonpath.New("interfaces"), knownvalue.ListSizeExact(2)),
					statecheck.ExpectKnownValue(instance, tfjsonpath.New("data_volume_ids"), knownvalue.ListSizeExact(2)),
					statecheck.CompareValuePairs(instance, tfjsonpath.New("placement_group_id"),
						"gcore_cloud_placement_group.test", tfjsonpath.New("id"), compare.ValuesSame()),
				},
			},
			{
				ResourceName:      instance,
				ImportState:       true,
				ImportStateIdFunc: acctest.BuildImportID(instance, "project_id", "id"),
				ImportStateVerify: true,
			},
			{
				// The instance keeps the detached port and volumes. An empty map clears the tags, an
				// empty list detaches the data volumes, and null leaves the placement group.
				Config:           config("g1-standard-2-4", onePort, `tags = {}`, `data_volume_ids = []`),
				ConfigPlanChecks: inPlace,
				ConfigStateChecks: []statecheck.StateCheck{
					keepsID(),
					statecheck.ExpectKnownValue(instance, tfjsonpath.New("tags"), knownvalue.MapSizeExact(0)),
					statecheck.ExpectKnownValue(instance, tfjsonpath.New("interfaces"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(instance, tfjsonpath.New("data_volume_ids"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(instance, tfjsonpath.New("placement_group_id"), knownvalue.Null()),
				},
			},
		},
	})
}

func testAccCloudInstanceCreateConfig(name, imageID, userData string) string {
	return testAccCloudInstancePrereqs(name, imageID) + fmt.Sprintf(`
resource "gcore_cloud_ssh_key" "test" {
  project_id = %[1]s
  name       = "%[3]s-key"
  public_key = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIFo9Yv8MkEsmt8mUm4gMRpOuIiLPkJfSdmR3lKA3GsOG tf-test@example.com"
}

resource "gcore_cloud_instance" "test" {
  project_id         = %[1]s
  region_id          = %[2]s
  name               = %[3]q
  flavor_name        = "g1-standard-1-2"
  boot_volume_id     = gcore_cloud_volume.boot.id
  ssh_key_id         = gcore_cloud_ssh_key.test.id
  user_data          = base64encode(%[4]q)
  interfaces         = [{ port_id = gcore_cloud_port.public.id }, { port_id = gcore_cloud_port.private.id }]
  data_volume_ids    = [gcore_cloud_volume.data[0].id]
  placement_group_id = gcore_cloud_placement_group.test.id
  tags               = { env = "test" }
}
`, acctest.ProjectID(), acctest.RegionID(), name, userData)
}

// TestAccCloudInstance_createWithAllArguments creates an instance with every optional argument,
// imports it, and replaces it when user_data changes.
func TestAccCloudInstance_createWithAllArguments(t *testing.T) {
	rName := acctest.RandomName()
	imageID := acctest.LatestUbuntuImageID(t)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudInstanceDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCloudInstanceCreateConfig(rName, imageID, "#cloud-config\npackage_update: false\n"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(instance, tfjsonpath.New("interfaces"), knownvalue.ListSizeExact(2)),
					statecheck.ExpectKnownValue(instance, tfjsonpath.New("data_volume_ids"), knownvalue.ListSizeExact(1)),
					statecheck.CompareValuePairs(instance, tfjsonpath.New("ssh_key_id"),
						"gcore_cloud_ssh_key.test", tfjsonpath.New("id"), compare.ValuesSame()),
					statecheck.CompareValuePairs(instance, tfjsonpath.New("placement_group_id"),
						"gcore_cloud_placement_group.test", tfjsonpath.New("id"), compare.ValuesSame()),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// No response returns user_data, so the import cannot verify it.
				ResourceName:            instance,
				ImportState:             true,
				ImportStateIdFunc:       acctest.BuildImportID(instance, "project_id", "id"),
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"user_data"},
			},
			{
				Config: testAccCloudInstanceCreateConfig(rName, imageID, "#cloud-config\npackage_update: true\n"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply:             []plancheck.PlanCheck{plancheck.ExpectResourceAction(instance, plancheck.ResourceActionDestroyBeforeCreate)},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}
