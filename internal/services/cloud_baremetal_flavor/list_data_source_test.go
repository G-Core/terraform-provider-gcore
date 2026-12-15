package cloud_baremetal_flavor_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/G-Core/terraform-provider-gcore/internal/acctest"
)

const flavors = "data.gcore_cloud_baremetal_flavors.test"

// Bare metal flavors always exist, so the test reads the list without creating a resource.
func TestAccCloudBaremetalFlavorsDataSource_region(t *testing.T) {
	regionID := acctest.RegionID()
	first := tfjsonpath.New("items").AtSliceIndex(0)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
data "gcore_cloud_baremetal_flavors" "test" {
  project_id = %[1]s
  region_ids = [%[2]s]
  os_types   = ["linux"]
  max_items  = 1
}`, acctest.ProjectID(), regionID),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(flavors, tfjsonpath.New("items"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(flavors, first.AtMapKey("name"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(flavors, first.AtMapKey("os_type"), knownvalue.StringExact("linux")),
					statecheck.ExpectKnownValue(flavors, first.AtMapKey("cpu_threads"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(flavors, first.AtMapKey("ram_mib"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(flavors, first.AtMapKey("networking_capabilities").AtMapKey("security_groups"), knownvalue.NotNull()),
				},
			},
		},
	})
}
