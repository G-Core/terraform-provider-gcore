package cloud_instance_test

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/gcore-go/packages/param"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/G-Core/terraform-provider-gcore/internal/acctest"
)

// Update used to compare only how many interfaces the state and the plan had.
// An edit that kept the count did nothing, and a removal always detached the
// last interface. The test below pins the shape that broke: an interface
// removed from the middle of the list.

// TestAccCloudInstance_removeMiddleInterface removes the second of three
// interfaces. That interface must be the one detached, and the third must keep
// its port.
func TestAccCloudInstance_removeMiddleInterface(t *testing.T) {
	rName := acctest.RandomName()
	imageID := latestUbuntuImageID(t)

	var thirdPort string

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudInstanceDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCloudInstanceConfigThreeInterfaces(rName, imageID, true),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckInstanceSubnets("gcore_cloud_instance.test",
						"gcore_cloud_network_subnet.s1",
						"gcore_cloud_network_subnet.s2",
						"gcore_cloud_network_subnet.s3"),
					func(s *terraform.State) error {
						thirdPort = s.RootModule().Resources["gcore_cloud_instance.test"].Primary.Attributes["interfaces.2.port_id"]
						return nil
					},
				),
			},
			{
				Config: testAccCloudInstanceConfigThreeInterfaces(rName, imageID, false),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckInstanceSubnets("gcore_cloud_instance.test",
						"gcore_cloud_network_subnet.s1",
						"gcore_cloud_network_subnet.s3"),
					func(s *terraform.State) error {
						got := s.RootModule().Resources["gcore_cloud_instance.test"].Primary.Attributes["interfaces.1.port_id"]
						if got != thirdPort {
							return fmt.Errorf("interfaces.1.port_id is %q, want the former third interface's port %q", got, thirdPort)
						}
						return nil
					},
				),
			},
			{
				Config: testAccCloudInstanceConfigThreeInterfaces(rName, imageID, false),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// testAccCheckInstanceSubnets asks the API which subnets the instance is on and
// compares them with the named subnets.
func testAccCheckInstanceSubnets(instanceResource string, subnetResources ...string) resource.TestCheckFunc {
	return testAccCheckInstanceInterfaces(instanceResource, subnetResources, "id",
		func(iface cloud.NetworkInterfaceUnion) []string {
			var subnets []string
			for _, assignment := range iface.IPAssignments {
				subnets = append(subnets, assignment.SubnetID)
			}
			return subnets
		})
}

func testAccCheckInstanceInterfaces(instanceResource string, wantResources []string, wantAttr string, actual func(cloud.NetworkInterfaceUnion) []string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[instanceResource]
		if !ok {
			return fmt.Errorf("resource not found: %s", instanceResource)
		}

		var want []string
		for _, name := range wantResources {
			wanted, ok := s.RootModule().Resources[name]
			if !ok {
				return fmt.Errorf("resource not found: %s", name)
			}
			want = append(want, wanted.Primary.Attributes[wantAttr])
		}
		sort.Strings(want)

		count, err := strconv.Atoi(rs.Primary.Attributes["interfaces.#"])
		if err != nil {
			return fmt.Errorf("error parsing interfaces.#: %w", err)
		}
		var portsInState []string
		for i := 0; i < count; i++ {
			portsInState = append(portsInState, rs.Primary.Attributes[fmt.Sprintf("interfaces.%d.port_id", i)])
		}
		sort.Strings(portsInState)

		client, err := acctest.NewGcoreClient()
		if err != nil {
			return err
		}
		projectID, err := strconv.ParseInt(rs.Primary.Attributes["project_id"], 10, 64)
		if err != nil {
			return fmt.Errorf("error parsing project_id: %w", err)
		}
		regionID, err := strconv.ParseInt(rs.Primary.Attributes["region_id"], 10, 64)
		if err != nil {
			return fmt.Errorf("error parsing region_id: %w", err)
		}

		page, err := client.Cloud.InstancesRegional.Interfaces.List(
			context.Background(),
			rs.Primary.ID,
			cloud.InstancesRegionalInterfaceListParams{
				ProjectID: param.NewOpt(projectID),
				RegionID:  param.NewOpt(regionID),
			},
		)
		if err != nil {
			return fmt.Errorf("listing instance interfaces: %w", err)
		}
		var got, portsOnInstance []string
		for _, iface := range page.Results {
			got = append(got, actual(iface)...)
			portsOnInstance = append(portsOnInstance, iface.PortID)
		}
		sort.Strings(got)
		sort.Strings(portsOnInstance)

		if strings.Join(got, ",") != strings.Join(want, ",") {
			return fmt.Errorf("instance %s has %s %v, want %v", rs.Primary.ID, wantAttr, got, want)
		}
		if strings.Join(portsInState, ",") != strings.Join(portsOnInstance, ",") {
			return fmt.Errorf("state lists ports %v, the instance is on %v", portsInState, portsOnInstance)
		}
		return nil
	}
}

func testAccCloudInstanceInterfaceChangesBase(prefix, imageID string) string {
	return fmt.Sprintf(`
resource "gcore_cloud_volume" "boot" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = "%[3]s-vol"
  size       = 10
  type_name  = "ssd_hiiops"
  source     = "image"
  image_id   = %[4]q
}
`, acctest.ProjectID(), acctest.RegionID(), prefix, imageID)
}

// testAccCloudInstanceConfigThreeInterfaces gives the instance a subnet
// interface on each of three networks. withMiddle=false drops the second
// interface and keeps its network declared. Separate networks are deliberate:
// a second attach to a network the instance is already on creates no port.
func testAccCloudInstanceConfigThreeInterfaces(prefix, imageID string, withMiddle bool) string {
	config := testAccCloudInstanceInterfaceChangesBase(prefix, imageID)

	for i := 1; i <= 3; i++ {
		config += fmt.Sprintf(`
resource "gcore_cloud_network" "n%[4]d" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = "%[3]s-net%[4]d"
  type       = "vxlan"
}

resource "gcore_cloud_network_subnet" "s%[4]d" {
  project_id  = %[1]s
  region_id   = %[2]s
  name        = "%[3]s-subnet%[4]d"
  network_id  = gcore_cloud_network.n%[4]d.id
  cidr        = "192.168.%[5]d.0/24"
  enable_dhcp = true
}
`, acctest.ProjectID(), acctest.RegionID(), prefix, i, 80+i)
	}

	iface := func(i int) string {
		return fmt.Sprintf(`
    {
      type       = "subnet"
      network_id = gcore_cloud_network.n%[1]d.id
      subnet_id  = gcore_cloud_network_subnet.s%[1]d.id
    },`, i)
	}
	interfaces := iface(1)
	if withMiddle {
		interfaces += iface(2)
	}
	interfaces += iface(3)

	return config + fmt.Sprintf(`
resource "gcore_cloud_instance" "test" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = %[3]q
  flavor     = "g1-standard-1-2"

  volumes = [{
    volume_id  = gcore_cloud_volume.boot.id
    boot_index = 0
  }]

  interfaces = [%[4]s
  ]
}
`, acctest.ProjectID(), acctest.RegionID(), prefix, interfaces)
}
