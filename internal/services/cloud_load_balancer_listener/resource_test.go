package cloud_load_balancer_listener_test

import (
	"context"
	"fmt"
	"strconv"
	"testing"

	"github.com/G-Core/gcore-go"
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

const (
	listenerAddr = "gcore_cloud_load_balancer_listener.test"
	poolAddr     = "gcore_cloud_load_balancer_pool.test"
)

// TestAccCloudLoadBalancerListener_importReadsCreateOnly checks that an import
// reads default_pool_id and insert_x_forwarded from the API, so the plan after
// the import is empty. A changed create-only value must still replace the
// listener.
func TestAccCloudLoadBalancerListener_importReadsCreateOnly(t *testing.T) {
	rName := acctest.RandomName()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudLoadBalancerListenerDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccListenerConfig(rName, listenerWithPoolAndXFF(true)),
			},
			{
				Config:            testAccListenerConfig(rName, listenerWithPoolAndXFF(true)),
				ResourceName:      listenerAddr,
				ImportState:       true,
				ImportStateKind:   resource.ImportBlockWithID,
				ImportStateIdFunc: acctest.BuildImportID(listenerAddr, "project_id", "region_id", "id"),
				ImportPlanChecks: resource.ImportPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(listenerAddr, plancheck.ResourceActionNoop),
						plancheck.ExpectKnownValue(listenerAddr, tfjsonpath.New("insert_x_forwarded"), knownvalue.Bool(true)),
						plancheck.ExpectKnownValue(listenerAddr, tfjsonpath.New("default_pool_id"), knownvalue.NotNull()),
					},
				},
			},
			{
				Config: testAccListenerConfig(rName, listenerWithPoolAndXFF(false)),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(listenerAddr, plancheck.ResourceActionReplace),
					},
				},
			},
		},
	})
}

// TestAccCloudLoadBalancerListener_defaultPoolFromAPI checks that a pool
// created with listener_id does not cause drift. The API makes the pool the
// default pool of the listener, and the listener does not configure
// default_pool_id, so refresh must record the pool and plan nothing.
func TestAccCloudLoadBalancerListener_defaultPoolFromAPI(t *testing.T) {
	rName := acctest.RandomName()
	config := testAccListenerWithChildPoolConfig(rName, "")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudLoadBalancerListenerDestroy),
		Steps: []resource.TestStep{
			{
				Config: config,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(listenerAddr, tfjsonpath.New("insert_x_forwarded"), knownvalue.Bool(false)),
				},
			},
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(
						listenerAddr, tfjsonpath.New("default_pool_id"),
						poolAddr, tfjsonpath.New("id"),
						compare.ValuesSame(),
					),
				},
			},
			{
				// Destroying the pool clears the default pool of the listener.
				// Refresh must record that, and the listener must stay in place.
				Config: testAccListenerOnlyConfig(rName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(listenerAddr, plancheck.ResourceActionNoop),
					},
					// the listener state is refreshed after the apply, so check it here
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
						plancheck.ExpectKnownValue(listenerAddr, tfjsonpath.New("default_pool_id"), knownvalue.Null()),
					},
				},
			},
			{
				Config: testAccListenerWithChildPoolConfig(rName, "\n  insert_x_forwarded = true"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(listenerAddr, plancheck.ResourceActionReplace),
					},
				},
			},
		},
	})
}

// listenerWithPoolAndXFF returns the extra attributes of the listener block.
func listenerWithPoolAndXFF(xff bool) string {
	return fmt.Sprintf(`
  default_pool_id    = gcore_cloud_load_balancer_pool.test.id
  insert_x_forwarded = %t`, xff)
}

const testAccListenerBaseConfig = `
resource "gcore_cloud_network" "test" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = %[3]q
}

resource "gcore_cloud_network_subnet" "test" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = %[3]q
  network_id = gcore_cloud_network.test.id
  cidr       = "10.30.0.0/24"
}

resource "gcore_cloud_port" "test" {
  project_id     = %[1]s
  region_id      = %[2]s
  # the load balancer API rejects a VIP port with security groups, and the
  # load balancer then adds its own group to the port
  security_group_ids = []
  lifecycle {
    ignore_changes = [security_group_ids]
  }
  network_id     = gcore_cloud_network.test.id
  ip_assignments = [{ subnet_id = gcore_cloud_network_subnet.test.id }]
  tags           = { %[5]s }
}

resource "gcore_cloud_load_balancer" "test" {
  project_id  = %[1]s
  region_id   = %[2]s
  name        = %[3]q
  flavor      = "lb1-1-2"
  vip_port_id = gcore_cloud_port.test.id
}
`

// testAccListenerConfig declares network, subnet, VIP port, load
// balancer and pool, plus a listener that can use the pool as its default pool.
func testAccListenerConfig(name, listenerAttrs string) string {
	return fmt.Sprintf(testAccListenerBaseConfig+`
resource "gcore_cloud_load_balancer_pool" "test" {
  project_id       = %[1]s
  region_id        = %[2]s
  name             = %[3]q
  load_balancer_id = gcore_cloud_load_balancer.test.id
  lb_algorithm     = "ROUND_ROBIN"
  protocol         = "HTTP"
}

resource "gcore_cloud_load_balancer_listener" "test" {
  project_id       = %[1]s
  region_id        = %[2]s
  load_balancer_id = gcore_cloud_load_balancer.test.id
  name             = %[3]q
  protocol         = "HTTP"
  protocol_port    = 80
  # admin_state_up is set because an import that leaves it unset hits an API bug
  # on apply (a 400). user_list is set because the API returns [], and an import
  # otherwise plans a one-off [] -> null update.
  admin_state_up   = true
  user_list        = []%[4]s

  # The API locks the load balancer while a child is created, so the pool and
  # listener must not be created concurrently.
  depends_on = [gcore_cloud_load_balancer_pool.test]
}
`, acctest.ProjectID(), acctest.RegionID(), name, listenerAttrs, acctest.OwnershipTagHCL())
}

// testAccListenerWithChildPoolConfig declares a listener without
// default_pool_id and a pool created with its listener_id.
func testAccListenerWithChildPoolConfig(name, listenerAttrs string) string {
	return fmt.Sprintf(testAccListenerBaseConfig+`
resource "gcore_cloud_load_balancer_listener" "test" {
  project_id       = %[1]s
  region_id        = %[2]s
  load_balancer_id = gcore_cloud_load_balancer.test.id
  name             = %[3]q
  protocol         = "HTTP"
  protocol_port    = 80
  # see testAccListenerConfig for why admin_state_up and user_list are set
  admin_state_up   = true
  user_list        = []%[4]s
}

resource "gcore_cloud_load_balancer_pool" "test" {
  project_id   = %[1]s
  region_id    = %[2]s
  name         = %[3]q
  listener_id  = gcore_cloud_load_balancer_listener.test.id
  lb_algorithm = "ROUND_ROBIN"
  protocol     = "HTTP"
}
`, acctest.ProjectID(), acctest.RegionID(), name, listenerAttrs, acctest.OwnershipTagHCL())
}

// testAccListenerOnlyConfig declares the listener of testAccListenerWithChildPoolConfig
// without the pool.
func testAccListenerOnlyConfig(name string) string {
	return fmt.Sprintf(testAccListenerBaseConfig+`
resource "gcore_cloud_load_balancer_listener" "test" {
  project_id       = %[1]s
  region_id        = %[2]s
  load_balancer_id = gcore_cloud_load_balancer.test.id
  name             = %[3]q
  protocol         = "HTTP"
  protocol_port    = 80
  admin_state_up   = true
  user_list        = []
}
`, acctest.ProjectID(), acctest.RegionID(), name, "", acctest.OwnershipTagHCL())
}

func testAccCheckCloudLoadBalancerListenerDestroy(s *terraform.State) error {
	regionID, err := strconv.ParseInt(acctest.RegionID(), 10, 64)
	if err != nil {
		return fmt.Errorf("parsing region id: %w", err)
	}

	return acctest.CheckResourceDestroyed(s, "gcore_cloud_load_balancer_listener", func(client *gcore.Client, id string) error {
		_, err := client.Cloud.LoadBalancers.Listeners.Get(context.Background(), id, cloud.LoadBalancerListenerGetParams{
			RegionID: param.NewOpt(regionID),
		})
		return err
	})
}
