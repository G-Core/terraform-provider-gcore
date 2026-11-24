package cloud_placement_group_test

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"testing"

	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/gcore-go/packages/param"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/G-Core/terraform-provider-gcore/internal/acctest"
)

func TestAccCloudPlacementGroup_basic(t *testing.T) {
	rName := acctest.RandomName()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudPlacementGroupDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCloudPlacementGroupConfig(rName, "affinity"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cloud_placement_group.test",
						tfjsonpath.New("name"), knownvalue.StringExact(rName)),
					statecheck.ExpectKnownValue("gcore_cloud_placement_group.test",
						tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("gcore_cloud_placement_group.test",
						tfjsonpath.New("servergroup_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("gcore_cloud_placement_group.test",
						tfjsonpath.New("policy"), knownvalue.StringExact("affinity")),
					statecheck.ExpectKnownValue("gcore_cloud_placement_group.test",
						tfjsonpath.New("region"), knownvalue.NotNull()),
				},
			},
		},
	})
}

func TestAccCloudPlacementGroup_antiAffinity(t *testing.T) {
	rName := acctest.RandomName()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudPlacementGroupDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCloudPlacementGroupConfig(rName, "anti-affinity"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cloud_placement_group.test",
						tfjsonpath.New("name"), knownvalue.StringExact(rName)),
					statecheck.ExpectKnownValue("gcore_cloud_placement_group.test",
						tfjsonpath.New("policy"), knownvalue.StringExact("anti-affinity")),
				},
			},
		},
	})
}

func TestAccCloudPlacementGroup_import(t *testing.T) {
	rName := acctest.RandomName()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudPlacementGroupDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCloudPlacementGroupConfig(rName, "affinity"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_cloud_placement_group.test",
						tfjsonpath.New("name"), knownvalue.StringExact(rName)),
				},
			},
			{
				ResourceName:      "gcore_cloud_placement_group.test",
				ImportState:       true,
				ImportStateIdFunc: acctest.BuildImportID("gcore_cloud_placement_group.test", "project_id", "region_id", "servergroup_id"),
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccCloudPlacementGroup_membersFromInstances covers the only membership
// path: instances join the group through servergroup_id, and the group reports
// them in its read-only instances attribute. The instances reference the group
// ID, so destroy removes them before the group; CheckDestroy confirms nothing
// leaks.
func TestAccCloudPlacementGroup_membersFromInstances(t *testing.T) {
	rName := acctest.RandomName()
	imageID := acctest.LatestUbuntuImageID(t)
	config := testAccCloudPlacementGroupConfigWithMembers(rName, imageID)

	const group = "gcore_cloud_placement_group.test"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCloudPlacementGroupMembersDestroy,
		Steps: []resource.TestStep{
			{
				Config: config,
			},
			{
				// The group is created before its members, so its state learns
				// them on refresh. That refresh must plan no changes.
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(group, "instances.#", "2"),
					resource.TestCheckTypeSetElemAttrPair(group, "instances.*.instance_id", "gcore_cloud_instance.test.0", "id"),
					resource.TestCheckTypeSetElemAttrPair(group, "instances.*.instance_id", "gcore_cloud_instance.test.1", "id"),
				),
			},
		},
	})
}

// TestAccCloudPlacementGroup_moveMember changes an instance's servergroup_id
// from one group to another and then removes it. Each change must update the
// instance in place, and the groups must report the new membership on refresh.
// A move to a group that does not exist must fail before the instance leaves
// its group.
func TestAccCloudPlacementGroup_moveMember(t *testing.T) {
	rName := acctest.RandomName()
	imageID := acctest.LatestUbuntuImageID(t)
	inGroup := func(ref string) string {
		return testAccCloudPlacementGroupConfigMove(rName, imageID, "soft-anti-affinity", ref)
	}

	const instance = "gcore_cloud_instance.test"
	updatesInPlace := resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{
			plancheck.ExpectResourceAction(instance, plancheck.ResourceActionUpdate),
		},
	}
	noChanges := resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCloudPlacementGroupMembersDestroy,
		Steps: []resource.TestStep{
			{
				Config: inGroup("gcore_cloud_placement_group.a.id"),
			},
			{
				Config:      inGroup(`"11111111-1111-4111-8111-111111111111"`),
				ExpectError: regexp.MustCompile(`placement group not found`),
			},
			{
				// the failed move left the instance in a
				Config:           inGroup("gcore_cloud_placement_group.a.id"),
				ConfigPlanChecks: noChanges,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("gcore_cloud_placement_group.a", "instances.#", "1"),
					resource.TestCheckTypeSetElemAttrPair("gcore_cloud_placement_group.a", "instances.*.instance_id", instance, "id"),
				),
			},
			{
				Config:           inGroup("gcore_cloud_placement_group.b.id"),
				ConfigPlanChecks: updatesInPlace,
			},
			{
				// the groups learn their members on refresh
				Config:           inGroup("gcore_cloud_placement_group.b.id"),
				ConfigPlanChecks: noChanges,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("gcore_cloud_placement_group.a", "instances.#", "0"),
					resource.TestCheckResourceAttr("gcore_cloud_placement_group.b", "instances.#", "1"),
					resource.TestCheckTypeSetElemAttrPair("gcore_cloud_placement_group.b", "instances.*.instance_id", instance, "id"),
				),
			},
			{
				Config:           inGroup("null"),
				ConfigPlanChecks: updatesInPlace,
			},
			{
				Config:           inGroup("null"),
				ConfigPlanChecks: noChanges,
				Check:            resource.TestCheckResourceAttr("gcore_cloud_placement_group.b", "instances.#", "0"),
			},
		},
	})
}

// TestAccCloudPlacementGroup_moveAfterOutOfBandChange moves an instance from a
// to c outside Terraform, then sets servergroup_id to b. state still names a,
// so the move must leave the group the API reports.
func TestAccCloudPlacementGroup_moveAfterOutOfBandChange(t *testing.T) {
	rName := acctest.RandomName()
	imageID := acctest.LatestUbuntuImageID(t)
	inGroup := func(ref string) string {
		return testAccCloudPlacementGroupConfigMove(rName, imageID, "soft-anti-affinity", ref)
	}

	const instance = "gcore_cloud_instance.test"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCloudPlacementGroupMembersDestroy,
		Steps: []resource.TestStep{
			{
				Config: inGroup("gcore_cloud_placement_group.a.id"),
			},
			{
				PreConfig: testAccMoveInstanceOutOfBand(t, rName+"-a", rName+"-c"),
				Config:    inGroup("gcore_cloud_placement_group.b.id"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(instance, plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				Config: inGroup("gcore_cloud_placement_group.b.id"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("gcore_cloud_placement_group.a", "instances.#", "0"),
					resource.TestCheckResourceAttr("gcore_cloud_placement_group.c", "instances.#", "0"),
					resource.TestCheckTypeSetElemAttrPair("gcore_cloud_placement_group.b", "instances.*.instance_id", instance, "id"),
				),
			},
		},
	})
}

// TestAccCloudPlacementGroup_replaceWithMember changes the policy of a group
// with a member, which replaces the group. The instance takes servergroup_id
// from the group's id, so it must move to the new group in place.
func TestAccCloudPlacementGroup_replaceWithMember(t *testing.T) {
	rName := acctest.RandomName()
	imageID := acctest.LatestUbuntuImageID(t)
	withPolicy := func(policy string) string {
		return testAccCloudPlacementGroupConfigMove(rName, imageID, policy, "gcore_cloud_placement_group.a.id")
	}

	const instance = "gcore_cloud_instance.test"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCloudPlacementGroupMembersDestroy,
		Steps: []resource.TestStep{
			{
				Config: withPolicy("soft-anti-affinity"),
			},
			{
				// let group a learn its member, so the replace plan can warn
				Config: withPolicy("soft-anti-affinity"),
			},
			{
				Config: withPolicy("affinity"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("gcore_cloud_placement_group.a", plancheck.ResourceActionDestroyBeforeCreate),
						plancheck.ExpectResourceAction(instance, plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				Config: withPolicy("affinity"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("gcore_cloud_placement_group.a", "instances.#", "1"),
					resource.TestCheckTypeSetElemAttrPair("gcore_cloud_placement_group.a", "instances.*.instance_id", instance, "id"),
				),
			},
		},
	})
}

// TestAccCloudPlacementGroup_instancesNotConfigurable checks that the group no
// longer accepts members. Validation fails before any request is sent.
func TestAccCloudPlacementGroup_instancesNotConfigurable(t *testing.T) {
	rName := acctest.RandomName()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
resource "gcore_cloud_placement_group" "test" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = %[3]q
  policy     = "affinity"

  instances = [
    { instance_id = "00000000-0000-0000-0000-000000000000" },
  ]
}`, acctest.ProjectID(), acctest.RegionID(), rName),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Invalid Configuration for Read-Only Attribute`),
			},
		},
	})
}

// testAccCheckCloudPlacementGroupDestroy verifies the placement group is deleted.
// This resource requires project_id and region_id in the API call.
func testAccCheckCloudPlacementGroupDestroy(s *terraform.State) error {
	client, err := acctest.NewGcoreClient()
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "gcore_cloud_placement_group" {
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

		_, err = client.Cloud.PlacementGroups.Get(context.Background(), rs.Primary.ID, cloud.PlacementGroupGetParams{
			ProjectID: param.NewOpt(projectID),
			RegionID:  param.NewOpt(regionID),
		})

		if err == nil {
			return fmt.Errorf("placement group %s still exists", rs.Primary.ID)
		}
		if !acctest.IsNotFoundError(err) {
			return fmt.Errorf("error checking placement group deletion: %w", err)
		}
	}
	return nil
}

func testAccCloudPlacementGroupConfig(name, policy string) string {
	return fmt.Sprintf(`
resource "gcore_cloud_placement_group" "test" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = %[3]q
  policy     = %[4]q
}`, acctest.ProjectID(), acctest.RegionID(), name, policy)
}

// testAccCheckCloudPlacementGroupMembersDestroy verifies the group, its member
// instances and their boot volumes are all deleted.
func testAccCheckCloudPlacementGroupMembersDestroy(s *terraform.State) error {
	if err := testAccCheckCloudPlacementGroupDestroy(s); err != nil {
		return err
	}

	client, err := acctest.NewGcoreClient()
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "gcore_cloud_instance" && rs.Type != "gcore_cloud_volume" {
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

		if rs.Type == "gcore_cloud_instance" {
			_, err = client.Cloud.InstancesRegional.Get(context.Background(), rs.Primary.ID, cloud.InstancesRegionalGetParams{
				ProjectID: param.NewOpt(projectID),
				RegionID:  param.NewOpt(regionID),
			})
		} else {
			_, err = client.Cloud.Volumes.Get(context.Background(), rs.Primary.ID, cloud.VolumeGetParams{
				ProjectID: param.NewOpt(projectID),
				RegionID:  param.NewOpt(regionID),
			})
		}

		if err == nil {
			return fmt.Errorf("%s %s still exists", rs.Type, rs.Primary.ID)
		}
		if !acctest.IsNotFoundError(err) {
			return fmt.Errorf("error checking %s deletion: %w", rs.Type, err)
		}
	}
	return nil
}

// testAccCloudPlacementGroupConfigWithMembers declares a group and two
// instances that join it through servergroup_id. soft-anti-affinity keeps the
// test independent of how many hosts the region has free.
func testAccCloudPlacementGroupConfigWithMembers(name, imageID string) string {
	return fmt.Sprintf(`
resource "gcore_cloud_placement_group" "test" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = %[3]q
  policy     = "soft-anti-affinity"
}

resource "gcore_cloud_volume" "boot" {
  count = 2

  project_id = %[1]s
  region_id  = %[2]s
  name       = "%[3]s-vol-${count.index}"
  size       = 10
  type_name  = "ssd_hiiops"
  source     = "image"
  image_id   = %[4]q
}

resource "gcore_cloud_instance" "test" {
  count = 2

  project_id     = %[1]s
  region_id      = %[2]s
  name           = "%[3]s-${count.index}"
  flavor         = "g1-standard-1-2"
  servergroup_id = gcore_cloud_placement_group.test.id

  volumes = [
    {
      volume_id = gcore_cloud_volume.boot[count.index].id
    }
  ]

  interfaces = [
    {
      type = "external"
    }
  ]
}`, acctest.ProjectID(), acctest.RegionID(), name, imageID)
}

// testAccCloudPlacementGroupConfigMove declares groups a, b and c and one
// instance whose servergroup_id is the given expression. policyA lets a test
// replace group a
func testAccCloudPlacementGroupConfigMove(name, imageID, policyA, servergroupID string) string {
	return fmt.Sprintf(`
resource "gcore_cloud_placement_group" "a" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = "%[3]s-a"
  policy     = %[5]q
}

resource "gcore_cloud_placement_group" "b" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = "%[3]s-b"
  policy     = "soft-anti-affinity"
}

resource "gcore_cloud_placement_group" "c" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = "%[3]s-c"
  policy     = "soft-anti-affinity"
}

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
  project_id     = %[1]s
  region_id      = %[2]s
  name           = %[3]q
  flavor         = "g1-standard-1-2"
  servergroup_id = %[6]s

  volumes = [
    {
      volume_id = gcore_cloud_volume.boot.id
    }
  ]

  interfaces = [
    {
      type = "external"
    }
  ]
}`, acctest.ProjectID(), acctest.RegionID(), name, imageID, policyA, servergroupID)
}

// testAccMoveInstanceOutOfBand moves the test instance from group from to
// group to through the API, the way a user would in the portal
func testAccMoveInstanceOutOfBand(t *testing.T, from, to string) func() {
	return func() {
		ctx := context.Background()
		client, err := acctest.NewGcoreClient()
		if err != nil {
			t.Fatalf("failed to create client: %s", err)
		}

		projectID, _ := strconv.ParseInt(acctest.ProjectID(), 10, 64)
		regionID, _ := strconv.ParseInt(acctest.RegionID(), 10, 64)
		groupID := func(name string) string {
			iter := client.Cloud.PlacementGroups.ListAutoPaging(ctx, cloud.PlacementGroupListParams{
				ProjectID: param.NewOpt(projectID),
				RegionID:  param.NewOpt(regionID),
			})
			for iter.Next() {
				if iter.Current().Name == name {
					return iter.Current().ServergroupID
				}
			}
			t.Fatalf("placement group %s not found: %v", name, iter.Err())
			return ""
		}

		fromGroup, err := client.Cloud.PlacementGroups.Get(ctx, groupID(from), cloud.PlacementGroupGetParams{
			ProjectID: param.NewOpt(projectID),
			RegionID:  param.NewOpt(regionID),
		})
		if err != nil || len(fromGroup.Instances) != 1 {
			t.Fatalf("placement group %s: want one member, got %v (err %v)", from, fromGroup, err)
		}
		instanceID := fromGroup.Instances[0].InstanceID

		if _, err := client.Cloud.InstancesRegional.RemoveFromPlacementGroupAndPoll(ctx, instanceID, cloud.InstancesRegionalRemoveFromPlacementGroupParams{
			ProjectID: param.NewOpt(projectID),
			RegionID:  param.NewOpt(regionID),
		}); err != nil {
			t.Fatalf("failed to remove instance from %s: %s", from, err)
		}
		if _, err := client.Cloud.InstancesRegional.AddToPlacementGroupAndPoll(ctx, instanceID, cloud.InstancesRegionalAddToPlacementGroupParams{
			ServergroupID: groupID(to),
			ProjectID:     param.NewOpt(projectID),
			RegionID:      param.NewOpt(regionID),
		}); err != nil {
			t.Fatalf("failed to add instance to %s: %s", to, err)
		}
	}
}
