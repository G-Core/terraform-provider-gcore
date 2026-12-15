package cloud_instance_flavor_test

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/G-Core/terraform-provider-gcore/internal/acctest"
)

// Instance flavors are always present, so the list data source is read
// directly without creating any resource.

func TestAccCloudInstanceFlavorsDataSource_basic(t *testing.T) {
	regionID, _ := strconv.ParseInt(acctest.RegionID(), 10, 64)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccCloudInstanceFlavorsDataSourceConfig(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("data.gcore_cloud_instance_flavors.test",
						tfjsonpath.New("items").AtSliceIndex(0).AtMapKey("name"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("data.gcore_cloud_instance_flavors.test",
						tfjsonpath.New("items").AtSliceIndex(0).AtMapKey("vcpus"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("data.gcore_cloud_instance_flavors.test",
						tfjsonpath.New("items").AtSliceIndex(0).AtMapKey("ram_mib"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("data.gcore_cloud_instance_flavors.test",
						tfjsonpath.New("items").AtSliceIndex(0).AtMapKey("region_id"), knownvalue.Int64Exact(regionID)),
				},
			},
		},
	})
}

func TestAccCloudInstanceFlavorsDataSource_maxItems(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccCloudInstanceFlavorsDataSourceConfigMaxItems(1),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("data.gcore_cloud_instance_flavors.test",
						tfjsonpath.New("max_items"), knownvalue.Int64Exact(1)),
					statecheck.ExpectKnownValue("data.gcore_cloud_instance_flavors.test",
						tfjsonpath.New("items"), knownvalue.ListSizeExact(1)),
				},
			},
		},
	})
}

func testAccCloudInstanceFlavorsDataSourceConfig() string {
	return fmt.Sprintf(`
data "gcore_cloud_instance_flavors" "test" {
  project_id = %[1]s
  region_ids = [%[2]s]
}
`, acctest.ProjectID(), acctest.RegionID())
}

func testAccCloudInstanceFlavorsDataSourceConfigMaxItems(n int) string {
	return fmt.Sprintf(`
data "gcore_cloud_instance_flavors" "test" {
  project_id = %[1]s
  region_ids = [%[2]s]
  max_items  = %[3]d
}
`, acctest.ProjectID(), acctest.RegionID(), n)
}
