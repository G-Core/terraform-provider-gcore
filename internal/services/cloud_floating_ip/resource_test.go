package cloud_floating_ip_test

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
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/G-Core/terraform-provider-gcore/internal/acctest"
)

func TestAccCloudFloatingIP_basic(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudFloatingIPDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCloudFloatingIPConfig(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cloud_floating_ip.test",
						tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("gcore_cloud_floating_ip.test",
						tfjsonpath.New("floating_ip_address"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("gcore_cloud_floating_ip.test",
						tfjsonpath.New("status"), knownvalue.StringExact("DOWN")),
				},
			},
		},
	})
}

func TestAccCloudFloatingIP_withTags(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudFloatingIPDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCloudFloatingIPConfigWithTags("value1"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cloud_floating_ip.test",
						tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("gcore_cloud_floating_ip.test",
						tfjsonpath.New("tags").AtMapKey("test_key"), knownvalue.StringExact("value1")),
				},
			},
			{
				Config: testAccCloudFloatingIPConfigWithTags("value2"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cloud_floating_ip.test",
						tfjsonpath.New("tags").AtMapKey("test_key"), knownvalue.StringExact("value2")),
				},
			},
		},
	})
}

// TestAccCloudFloatingIP_withReservedFixedIP is the regression guard for
// GCLOUD2-24423: creating a floating IP whose port_id/fixed_ip_address
// reference a reserved fixed IP in the same apply must succeed in a single
// plan-apply cycle (no "Provider produced invalid plan" error).
func TestAccCloudFloatingIP_withReservedFixedIP(t *testing.T) {
	rName := acctest.RandomName()
	comparePortID := statecheck.CompareValuePairs(
		"gcore_cloud_reserved_fixed_ip.test", tfjsonpath.New("port_id"),
		"gcore_cloud_floating_ip.test", tfjsonpath.New("port_id"),
		compare.ValuesSame(),
	)
	compareFixedIP := statecheck.CompareValuePairs(
		"gcore_cloud_reserved_fixed_ip.test", tfjsonpath.New("fixed_ip_address"),
		"gcore_cloud_floating_ip.test", tfjsonpath.New("fixed_ip_address"),
		compare.ValuesSame(),
	)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudFloatingIPDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCloudFloatingIPConfigWithReservedFixedIP(rName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cloud_floating_ip.test",
						tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("gcore_cloud_floating_ip.test",
						tfjsonpath.New("port_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("gcore_cloud_floating_ip.test",
						tfjsonpath.New("fixed_ip_address"), knownvalue.NotNull()),
					comparePortID,
					compareFixedIP,
				},
			},
		},
	})
}

func TestAccCloudFloatingIP_import(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudFloatingIPDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCloudFloatingIPConfig(),
			},
			{
				ResourceName:      "gcore_cloud_floating_ip.test",
				ImportState:       true,
				ImportStateIdFunc: acctest.BuildImportID("gcore_cloud_floating_ip.test", "project_id", "region_id", "id"),
				ImportStateVerify: true,
			},
		},
	})
}

func testAccCheckCloudFloatingIPDestroy(s *terraform.State) error {
	client, err := acctest.NewGcoreClient()
	if err != nil {
		return err
	}

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "gcore_cloud_floating_ip" {
			continue
		}

		projectID, _ := strconv.ParseInt(rs.Primary.Attributes["project_id"], 10, 64)
		regionID, _ := strconv.ParseInt(rs.Primary.Attributes["region_id"], 10, 64)

		_, err := client.Cloud.FloatingIPs.Get(context.Background(), rs.Primary.ID, cloud.FloatingIPGetParams{
			ProjectID: param.NewOpt(projectID),
			RegionID:  param.NewOpt(regionID),
		})

		if err == nil {
			return fmt.Errorf("floating IP %s still exists", rs.Primary.ID)
		}
		if !acctest.IsNotFoundError(err) {
			return fmt.Errorf("error checking floating IP deletion: %w", err)
		}
	}
	return nil
}

func testAccCloudFloatingIPConfig() string {
	return fmt.Sprintf(`
resource "gcore_cloud_floating_ip" "test" {
  project_id = %[1]s
  region_id  = %[2]s
  tags = {
    %[3]s
  }
}`, acctest.ProjectID(), acctest.RegionID(), acctest.OwnershipTagHCL())
}

func testAccCloudFloatingIPConfigWithReservedFixedIP(name string) string {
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
  cidr        = "192.168.30.0/24"
  enable_dhcp = true
}

# A floating IP needs a router from the subnet to an external network.
resource "gcore_cloud_network_router" "test" {
  project_id            = %[1]s
  region_id             = %[2]s
  name                  = "%[3]s-router"
  external_gateway_info = { enable_snat = true }
  interfaces            = [{ subnet_id = gcore_cloud_network_subnet.test.id }]
}

resource "gcore_cloud_reserved_fixed_ip" "test" {
  project_id = %[1]s
  region_id  = %[2]s
  type       = "subnet"
  network_id = gcore_cloud_network.test.id
  subnet_id  = gcore_cloud_network_subnet.test.id
}

resource "gcore_cloud_floating_ip" "test" {
  project_id       = %[1]s
  region_id        = %[2]s
  port_id          = gcore_cloud_reserved_fixed_ip.test.port_id
  fixed_ip_address = gcore_cloud_reserved_fixed_ip.test.fixed_ip_address
  tags = {
    %[4]s
  }

  depends_on = [gcore_cloud_network_router.test]
}`, acctest.ProjectID(), acctest.RegionID(), name, acctest.OwnershipTagHCL())
}

func testAccCloudFloatingIPConfigWithTags(tagValue string) string {
	return fmt.Sprintf(`
resource "gcore_cloud_floating_ip" "test" {
  project_id = %[1]s
  region_id  = %[2]s
  tags = {
    test_key = %[3]q
    %[4]s
  }
}`, acctest.ProjectID(), acctest.RegionID(), tagValue, acctest.OwnershipTagHCL())
}
