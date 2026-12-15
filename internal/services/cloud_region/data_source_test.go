package cloud_region_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/G-Core/terraform-provider-gcore/internal/acctest"
)

func TestAccCloudRegionDataSource_byID(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccCloudRegionDataSourceConfigByID(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("data.gcore_cloud_region.test",
						tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("data.gcore_cloud_region.test",
						tfjsonpath.New("display_name"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("data.gcore_cloud_region.test",
						tfjsonpath.New("state"), knownvalue.StringExact("ACTIVE")),
					statecheck.ExpectKnownValue("data.gcore_cloud_region.test",
						tfjsonpath.New("endpoint_type"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("data.gcore_cloud_region.test",
						tfjsonpath.New("zone"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("data.gcore_cloud_region.test",
						tfjsonpath.New("country"), knownvalue.NotNull()),
				},
			},
		},
	})
}

func TestAccCloudRegionDataSource_withVolumeTypes(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccCloudRegionDataSourceConfigWithVolumeTypes(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("data.gcore_cloud_region.test",
						tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("data.gcore_cloud_region.test",
						tfjsonpath.New("available_volume_types"), knownvalue.NotNull()),
				},
			},
		},
	})
}

// The region is looked up by name, without region_id.
func TestAccCloudRegionDataSource_findOneBy(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccCloudRegionDataSourceConfigFindOneBy(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(
						"data.gcore_cloud_region.by_name", tfjsonpath.New("region_id"),
						"data.gcore_cloud_region.by_id", tfjsonpath.New("region_id"),
						compare.ValuesSame()),
				},
			},
		},
	})
}

func testAccCloudRegionDataSourceConfigFindOneBy() string {
	return fmt.Sprintf(`
data "gcore_cloud_region" "by_id" {
  region_id = %s
}

data "gcore_cloud_region" "by_name" {
  find_one_by = {
    display_name = data.gcore_cloud_region.by_id.display_name
  }
}`, acctest.RegionID())
}

func testAccCloudRegionDataSourceConfigByID() string {
	return fmt.Sprintf(`
data "gcore_cloud_region" "test" {
  region_id = %s
}`, acctest.RegionID())
}

func testAccCloudRegionDataSourceConfigWithVolumeTypes() string {
	return fmt.Sprintf(`
data "gcore_cloud_region" "test" {
  region_id        = %s
  show_volume_types = true
}`, acctest.RegionID())
}
