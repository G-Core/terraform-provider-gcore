package cloud_instance_test

import (
	"context"
	"fmt"
	"strconv"
	"testing"

	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/gcore-go/packages/param"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/G-Core/terraform-provider-gcore/internal/acctest"
)

// The instance used to manage a floating IP through interfaces[].floating_ip
// while gcore_cloud_floating_ip managed the same attachment through port_id.
// Refresh copied whatever was attached to a port into the instance's state, so
// an attachment owned by the standalone resource planned as a detach on the
// instance. The tests below pin the single-owner contract: the instance never
// reads or writes a floating IP.

// TestAccCloudInstance_preboundFloatingIP covers the documented shape: a
// floating IP bound to a reserved fixed IP port before the instance exists.
// Create, update and delete of the instance must each leave it attached.
func TestAccCloudInstance_preboundFloatingIP(t *testing.T) {
	rName := acctest.RandomName()
	imageID := latestUbuntuImageID(t)

	attached := testAccCheckFloatingIPAttachedTo(
		"gcore_cloud_floating_ip.test", "gcore_cloud_reserved_fixed_ip.test", "port_id")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudInstanceAndFloatingIPDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCloudInstanceConfigPreboundFloatingIP(rName, rName, imageID, true),
				Check:  attached,
			},
			// The refresh that follows a create is where the instance used to
			// adopt the attachment.
			{
				Config: testAccCloudInstanceConfigPreboundFloatingIP(rName, rName, imageID, true),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: testAccCloudInstanceConfigPreboundFloatingIP(rName, rName+"-renamed", imageID, true),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("gcore_cloud_instance.test", plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction("gcore_cloud_floating_ip.test", plancheck.ResourceActionNoop),
					},
				},
				Check: attached,
			},
			{
				ResourceName:      "gcore_cloud_instance.test",
				ImportState:       true,
				ImportStateIdFunc: acctest.BuildImportID("gcore_cloud_instance.test", "project_id", "region_id", "id"),
				Check:             attached,
			},
			// Deleting the instance keeps the port, so the floating IP stays on it.
			{
				Config: testAccCloudInstanceConfigPreboundFloatingIP(rName, rName, imageID, false),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("gcore_cloud_floating_ip.test", plancheck.ResourceActionNoop),
					},
				},
				Check: attached,
			},
		},
	})
}

// TestAccCloudInstance_detachReservedPortKeepsFloatingIP removes a reserved
// fixed IP interface from a running instance. The port and the floating IP
// resource both stay in the configuration, so Terraform plans nothing for the
// floating IP, and the detach must not leave it unassigned.
func TestAccCloudInstance_detachReservedPortKeepsFloatingIP(t *testing.T) {
	rName := acctest.RandomName()
	imageID := latestUbuntuImageID(t)

	attached := testAccCheckFloatingIPAttachedTo(
		"gcore_cloud_floating_ip.test", "gcore_cloud_reserved_fixed_ip.test", "port_id")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudInstanceAndFloatingIPDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCloudInstanceConfigReservedPortInterface(rName, imageID, true),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckInstanceInterfaceCount("gcore_cloud_instance.test", 2),
					attached,
				),
			},
			{
				Config: testAccCloudInstanceConfigReservedPortInterface(rName, imageID, false),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("gcore_cloud_instance.test", plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction("gcore_cloud_floating_ip.test", plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckInstanceInterfaceCount("gcore_cloud_instance.test", 1),
					attached,
				),
			},
			{
				Config: testAccCloudInstanceConfigReservedPortInterface(rName, imageID, false),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// TestAccCloudInstance_floatingIPOnInstancePort covers a floating IP attached
// to a port the instance created. This shape planned a detach on every run.
func TestAccCloudInstance_floatingIPOnInstancePort(t *testing.T) {
	rName := acctest.RandomName()
	imageID := latestUbuntuImageID(t)
	config := testAccCloudInstanceConfigFloatingIPOnInstancePort(rName, imageID)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudInstanceAndFloatingIPDestroy),
		Steps: []resource.TestStep{
			{Config: config},
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: testAccCheckFloatingIPAttachedTo(
					"gcore_cloud_floating_ip.test", "gcore_cloud_instance.test", "interfaces.0.port_id"),
			},
			// Replacing the instance gives it a new port. The floating IP
			// must follow it in the same apply, not plan the old port.
			{
				Config: config,
				Taint:  []string{"gcore_cloud_instance.test"},
				Check: testAccCheckFloatingIPAttachedTo(
					"gcore_cloud_floating_ip.test", "gcore_cloud_instance.test", "interfaces.0.port_id"),
			},
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// testAccCheckFloatingIPAttachedTo asks the API, not state, whether the
// floating IP is on the port that portResource.portAttr names.
func testAccCheckFloatingIPAttachedTo(fipResource, portResource, portAttr string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		fip, ok := s.RootModule().Resources[fipResource]
		if !ok {
			return fmt.Errorf("resource not found: %s", fipResource)
		}
		port, ok := s.RootModule().Resources[portResource]
		if !ok {
			return fmt.Errorf("resource not found: %s", portResource)
		}
		wantPort := port.Primary.Attributes[portAttr]
		if wantPort == "" {
			return fmt.Errorf("%s has no %s in state", portResource, portAttr)
		}

		client, err := acctest.NewGcoreClient()
		if err != nil {
			return err
		}
		projectID, err := strconv.ParseInt(fip.Primary.Attributes["project_id"], 10, 64)
		if err != nil {
			return fmt.Errorf("error parsing project_id: %w", err)
		}
		regionID, err := strconv.ParseInt(fip.Primary.Attributes["region_id"], 10, 64)
		if err != nil {
			return fmt.Errorf("error parsing region_id: %w", err)
		}

		got, err := client.Cloud.FloatingIPs.Get(context.Background(), fip.Primary.ID, cloud.FloatingIPGetParams{
			ProjectID: param.NewOpt(projectID),
			RegionID:  param.NewOpt(regionID),
		})
		if err != nil {
			return fmt.Errorf("error reading floating IP %s: %w", fip.Primary.ID, err)
		}
		if got.PortID != wantPort {
			return fmt.Errorf("floating IP %s is on port %q, want %q", fip.Primary.ID, got.PortID, wantPort)
		}
		return nil
	}
}

func testAccCheckCloudInstanceAndFloatingIPDestroy(s *terraform.State) error {
	if err := testAccCheckCloudInstanceDestroy(s); err != nil {
		return err
	}

	client, err := acctest.NewGcoreClient()
	if err != nil {
		return err
	}

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "gcore_cloud_floating_ip" {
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

		_, err = client.Cloud.FloatingIPs.Get(context.Background(), rs.Primary.ID, cloud.FloatingIPGetParams{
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

func testAccCloudInstanceFloatingIPNetworkConfig(prefix, cidr string) string {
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
  cidr        = %[4]q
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
`, acctest.ProjectID(), acctest.RegionID(), prefix, cidr)
}

// testAccCloudInstanceConfigPreboundFloatingIP binds the floating IP to a
// reserved fixed IP port. withInstance=false keeps everything but the instance
// and its boot volume.
func testAccCloudInstanceConfigPreboundFloatingIP(prefix, instanceName, imageID string, withInstance bool) string {
	config := testAccCloudInstanceFloatingIPNetworkConfig(prefix, "192.168.50.0/24") + fmt.Sprintf(`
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
    %[3]s
  }

  depends_on = [gcore_cloud_network_router.test]
}
`, acctest.ProjectID(), acctest.RegionID(), acctest.OwnershipTagHCL())

	if !withInstance {
		return config
	}

	return config + fmt.Sprintf(`
resource "gcore_cloud_volume" "boot" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = "%[3]s-vol"
  size       = 10
  type_name  = "ssd_hiiops"
  source     = "image"
  image_id   = %[5]q
}

resource "gcore_cloud_instance" "test" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = %[4]q
  flavor     = "g1-standard-1-2"

  volumes = [{
    volume_id  = gcore_cloud_volume.boot.id
    boot_index = 0
  }]

  interfaces = [{
    type    = "reserved_fixed_ip"
    port_id = gcore_cloud_reserved_fixed_ip.test.port_id
  }]

  depends_on = [gcore_cloud_floating_ip.test]
}
`, acctest.ProjectID(), acctest.RegionID(), prefix, instanceName, imageID)
}

// testAccCloudInstanceConfigReservedPortInterface gives the instance an
// external interface and, with reservedPort=true, a second interface on a
// reserved fixed IP port that carries a floating IP. The port and the floating
// IP are declared either way.
func testAccCloudInstanceConfigReservedPortInterface(prefix, imageID string, reservedPort bool) string {
	reservedInterface := ""
	if reservedPort {
		reservedInterface = `,
    {
      type    = "reserved_fixed_ip"
      port_id = gcore_cloud_reserved_fixed_ip.test.port_id
    }`
	}

	return testAccCloudInstanceConfigPreboundFloatingIP(prefix, prefix, imageID, false) + fmt.Sprintf(`
resource "gcore_cloud_volume" "boot" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = "%[3]s-vol"
  size       = 10
  type_name  = "ssd_hiiops"
  source     = "image"
  image_id   = %[4]q
}

resource "gcore_cloud_instance" "test" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = %[3]q
  flavor     = "g1-standard-1-2"

  volumes = [{
    volume_id  = gcore_cloud_volume.boot.id
    boot_index = 0
  }]

  interfaces = [
    {
      type = "external"
    }%[5]s
  ]

  depends_on = [gcore_cloud_floating_ip.test]
}
`, acctest.ProjectID(), acctest.RegionID(), prefix, imageID, reservedInterface)
}

// testAccCloudInstanceConfigFloatingIPOnInstancePort puts a floating IP on the
// port of a subnet interface: the floating IP names the instance's port.
func testAccCloudInstanceConfigFloatingIPOnInstancePort(prefix, imageID string) string {
	return testAccCloudInstanceFloatingIPNetworkConfig(prefix, "192.168.60.0/24") + fmt.Sprintf(`
resource "gcore_cloud_volume" "boot" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = "%[3]s-vol"
  size       = 10
  type_name  = "ssd_hiiops"
  source     = "image"
  image_id   = %[4]q
}

resource "gcore_cloud_instance" "test" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = %[3]q
  flavor     = "g1-standard-1-2"

  volumes = [{
    volume_id  = gcore_cloud_volume.boot.id
    boot_index = 0
  }]

  interfaces = [{
    type       = "subnet"
    network_id = gcore_cloud_network.test.id
    subnet_id  = gcore_cloud_network_subnet.test.id
  }]
}

resource "gcore_cloud_floating_ip" "test" {
  project_id       = %[1]s
  region_id        = %[2]s
  port_id          = gcore_cloud_instance.test.interfaces[0].port_id
  fixed_ip_address = gcore_cloud_instance.test.interfaces[0].ip_address
  tags = {
    %[5]s
  }

  depends_on = [gcore_cloud_network_router.test]
}
`, acctest.ProjectID(), acctest.RegionID(), prefix, imageID, acctest.OwnershipTagHCL())
}
