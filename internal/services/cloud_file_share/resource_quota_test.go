package cloud_file_share_test

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/G-Core/terraform-provider-gcore/internal/acctest"
)

const (
	testAccMiB = 1 << 20
	testAccGiB = 1 << 30

	// testAccCloudFileShareQuotaLegacyVersion is the last release without
	// share_settings.quota.
	testAccCloudFileShareQuotaLegacyVersion = "2.0.0-rc.3"
)

// The quota blocks below use only these values, so the state checks can
// refer to them.
const (
	testAccQuotaUser = `{
      default_user_quota  = { hard_limit = 536870912, soft_limit = 268435456, grace_period = "7 00:00:00" }
      default_group_quota = { hard_limit = 1073741824 }
    }`
	testAccQuotaUserUpdated = `{
      default_user_quota = { hard_limit = 536870912, soft_limit = 134217728 }
    }`
)

func testAccVastRegionID(t *testing.T) string {
	t.Helper()
	regionID := os.Getenv("GCORE_FILE_SHARE_VAST_REGION_ID")
	if regionID == "" {
		t.Skip("GCORE_FILE_SHARE_VAST_REGION_ID must be set to a region with VAST file shares")
	}
	return regionID
}

func testAccQuotaPath(steps ...string) tfjsonpath.Path {
	p := tfjsonpath.New("share_settings").AtMapKey("quota")
	for _, s := range steps {
		p = p.AtMapKey(s)
	}
	return p
}

// TestAccCloudFileShare_vastQuota creates a VAST share with default quotas,
// changes and removes limits, imports it, and checks that omitting quota
// keeps the quotas instead of disabling them.
func TestAccCloudFileShare_vastQuota(t *testing.T) {
	regionID := testAccVastRegionID(t)
	rName := acctest.RandomName()
	const res = "gcore_cloud_file_share.test"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudFileShareDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCloudFileShareConfigVastQuota(rName, regionID, 1, testAccQuotaUser),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res, testAccQuotaPath("default_user_quota", "hard_limit"), knownvalue.Int64Exact(512*testAccMiB)),
					statecheck.ExpectKnownValue(res, testAccQuotaPath("default_user_quota", "soft_limit"), knownvalue.Int64Exact(256*testAccMiB)),
					statecheck.ExpectKnownValue(res, testAccQuotaPath("default_user_quota", "grace_period"), knownvalue.StringExact("7 00:00:00")),
					statecheck.ExpectKnownValue(res, testAccQuotaPath("default_group_quota", "hard_limit"), knownvalue.Int64Exact(testAccGiB)),
					statecheck.ExpectKnownValue(res, testAccQuotaPath("default_group_quota", "soft_limit"), knownvalue.Null()),
				},
			},
			{
				Config: testAccCloudFileShareConfigVastQuota(rName, regionID, 1, testAccQuotaUser),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			// Change soft_limit, remove grace_period and the group default
			{
				Config: testAccCloudFileShareConfigVastQuota(rName, regionID, 1, testAccQuotaUserUpdated),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res, testAccQuotaPath("default_user_quota", "soft_limit"), knownvalue.Int64Exact(128*testAccMiB)),
					statecheck.ExpectKnownValue(res, testAccQuotaPath("default_user_quota", "grace_period"), knownvalue.Null()),
					statecheck.ExpectKnownValue(res, testAccQuotaPath("default_group_quota"), knownvalue.Null()),
				},
			},
			{
				ResourceName:      res,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: acctest.BuildImportID(res, "project_id", "region_id", "id"),
				// Create stores no access rule IDs, but VAST shares get a default
				// access rule that import reads
				ImportStateVerifyIgnore: []string{"access_rule_ids"},
			},
			// Omitting quota must not send quota: null, which disables quotas
			{
				Config: testAccCloudFileShareConfigVastQuota(rName, regionID, 1, ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res, testAccQuotaPath("default_user_quota", "hard_limit"), knownvalue.Int64Exact(512*testAccMiB)),
				},
			},
			// A settings change with quota omitted must keep the quotas
			{
				Config: testAccCloudFileShareConfigVastQuotaRootSquash(rName, regionID, false),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res, plancheck.ResourceActionUpdate),
					},
					// Update keeps the planned quota in state, so only a refresh
					// shows whether the API still has it
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
						plancheck.ExpectKnownValue(res, testAccQuotaPath("default_user_quota", "hard_limit"), knownvalue.Int64Exact(512*testAccMiB)),
						plancheck.ExpectKnownValue(res, testAccQuotaPath("default_user_quota", "soft_limit"), knownvalue.Int64Exact(128*testAccMiB)),
					},
				},
			},
			// An empty quota removes the defaults but keeps quotas enabled
			{
				Config: testAccCloudFileShareConfigVastQuota(rName, regionID, 1, "{}"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res, testAccQuotaPath(), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(res, testAccQuotaPath("default_user_quota"), knownvalue.Null()),
					statecheck.ExpectKnownValue(res, testAccQuotaPath("default_group_quota"), knownvalue.Null()),
				},
			},
			{
				Config: testAccCloudFileShareConfigVastQuota(rName, regionID, 1, "{}"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// TestAccCloudFileShare_vastQuotaGrow raises size and hard_limit above the old
// size in one apply. The API checks hard_limit against the current size, so
// the share must be resized before the update.
func TestAccCloudFileShare_vastQuotaGrow(t *testing.T) {
	regionID := testAccVastRegionID(t)
	rName := acctest.RandomName()
	const res = "gcore_cloud_file_share.test"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckCloudFileShareDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccCloudFileShareConfigVastQuota(rName, regionID, 1,
					`{ default_user_quota = { hard_limit = 1073741824 } }`),
			},
			{
				Config: testAccCloudFileShareConfigVastQuota(rName, regionID, 2,
					`{ default_user_quota = { hard_limit = 1610612736 } }`),
				// A replacement would also end at 2 GiB without testing the resize
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res, tfjsonpath.New("size"), knownvalue.Int64Exact(2)),
					statecheck.ExpectKnownValue(res, testAccQuotaPath("default_user_quota", "hard_limit"), knownvalue.Int64Exact(1536*testAccMiB)),
				},
			},
			{
				Config: testAccCloudFileShareConfigVastQuota(rName, regionID, 2,
					`{ default_user_quota = { hard_limit = 1610612736 } }`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// TestAccCloudFileShare_vastQuotaValidation checks the plan-time quota
// validation. It creates no resources.
func TestAccCloudFileShare_vastQuotaValidation(t *testing.T) {
	rName := acctest.RandomName()
	regionID := acctest.RegionID()

	tests := []struct {
		quota   string
		typeHCL string
		size    int
		err     string
	}{
		{quota: `{ default_user_quota = { hard_limit = 1073741825 } }`, typeHCL: `"vast"`, size: 1, err: `hard_limit must not be more than the file share size`},
		{quota: `{ default_user_quota = { hard_limit = 1024, soft_limit = 2048 } }`, typeHCL: `"vast"`, size: 1, err: `soft_limit must not be more than hard_limit`},
		{quota: `{ default_group_quota = { hard_limit = 1024, grace_period = "7 00:00:00" } }`, typeHCL: `"vast"`, size: 1, err: `grace_period needs soft_limit`},
		{quota: `{ default_user_quota = { hard_limit = 2048, soft_limit = 1024, grace_period = "07 00:00:00" } }`, typeHCL: `"vast"`, size: 1, err: `without leading zeros`},
		{quota: `{ default_user_quota = { hard_limit = 2048, soft_limit = 1024, grace_period = "366 00:00:00" } }`, typeHCL: `"vast"`, size: 1, err: `not be more than 365 days`},
		{quota: `{ default_user_quota = { hard_limit = 1024 } }`, typeHCL: `null`, size: 1, err: `quota needs type_name = "vast"`},
		{quota: `{}`, typeHCL: `"vast"`, size: 1, err: `needs default_user_quota or default_group_quota`},
	}

	steps := make([]resource.TestStep, 0, len(tests))
	for _, tt := range tests {
		steps = append(steps, resource.TestStep{
			Config: fmt.Sprintf(`
resource "gcore_cloud_file_share" "test" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = %[3]q
  protocol   = "NFS"
  size       = %[4]d
  type_name  = %[5]s
  share_settings = {
    quota = %[6]s
  }
}`, acctest.ProjectID(), regionID, rName, tt.size, tt.typeHCL, tt.quota),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile(regexp.QuoteMeta(tt.err)),
		})
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

// TestAccCloudFileShare_upgradeVastQuota checks that a VAST share written by
// the last release without quota plans no change, and that quotas can then be
// added in place.
//
// Run it without a CLI dev override for G-Core/gcore, for the reason given on
// TestAccCloudFileShare_upgradeAutoSubnet.
func TestAccCloudFileShare_upgradeVastQuota(t *testing.T) {
	regionID := testAccVastRegionID(t)
	t.Setenv(resource.EnvTfAccProviderNamespace, "g-core")
	rName := acctest.RandomName()
	const res = "gcore_cloud_file_share.test"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acctest.PreCheck(t) },
		CheckDestroy: acctest.RetryDestroy(testAccCheckCloudFileShareDestroy),
		Steps: []resource.TestStep{
			{
				ExternalProviders: map[string]resource.ExternalProvider{
					"gcore": {Source: "G-Core/gcore", VersionConstraint: testAccCloudFileShareQuotaLegacyVersion},
				},
				Config: testAccCloudFileShareConfigVastQuotaRootSquash(rName, regionID, true),
			},
			{
				ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
				Config:                   testAccCloudFileShareConfigVastQuotaRootSquash(rName, regionID, true),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					// A VAST share has quotas enabled, without defaults, until they are set
					statecheck.ExpectKnownValue(res, testAccQuotaPath("default_user_quota"), knownvalue.Null()),
					statecheck.ExpectKnownValue(res, testAccQuotaPath("default_group_quota"), knownvalue.Null()),
				},
			},
			{
				ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
				Config:                   testAccCloudFileShareConfigVastQuota(rName, regionID, 1, testAccQuotaUser),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(res, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(res, testAccQuotaPath("default_user_quota", "hard_limit"), knownvalue.Int64Exact(512*testAccMiB)),
				},
			},
		},
	})
}

// testAccCloudFileShareConfigVastQuota creates a VAST share with root squash
// enabled. An empty quota omits the attribute.
func testAccCloudFileShareConfigVastQuota(name, regionID string, size int, quota string) string {
	quotaHCL := ""
	if quota != "" {
		quotaHCL = "quota       = " + quota
	}
	return fmt.Sprintf(`
resource "gcore_cloud_file_share" "test" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = %[3]q
  protocol   = "NFS"
  size       = %[4]d
  type_name  = "vast"
  share_settings = {
    root_squash = true
    %[5]s
  }
}`, acctest.ProjectID(), regionID, name, size, quotaHCL)
}

// testAccCloudFileShareConfigVastQuotaRootSquash creates a 1 GiB VAST share
// that sets only root_squash.
func testAccCloudFileShareConfigVastQuotaRootSquash(name, regionID string, rootSquash bool) string {
	return fmt.Sprintf(`
resource "gcore_cloud_file_share" "test" {
  project_id = %[1]s
  region_id  = %[2]s
  name       = %[3]q
  protocol   = "NFS"
  size       = 1
  type_name  = "vast"
  share_settings = {
    root_squash = %[4]t
  }
}`, acctest.ProjectID(), regionID, name, rootSquash)
}
