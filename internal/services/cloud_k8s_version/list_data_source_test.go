package cloud_k8s_version_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/G-Core/terraform-provider-gcore/internal/acctest"
)

// The versions new clusters can use are region-global and always present, so
// the list data source is read directly without creating any resource.

func TestAccCloudK8SVersionsDataSource_basic(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccCloudK8SVersionsDataSourceConfig(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("data.gcore_cloud_k8s_versions.test",
						tfjsonpath.New("items").AtSliceIndex(0).AtMapKey("version"),
						knownvalue.StringRegexp(regexp.MustCompile(acctest.K8SVersionPattern))),
				},
			},
		},
	})
}

func TestAccCloudK8SVersionsDataSource_maxItems(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccCloudK8SVersionsDataSourceConfigMaxItems(1),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("data.gcore_cloud_k8s_versions.test",
						tfjsonpath.New("max_items"), knownvalue.Int64Exact(1)),
					statecheck.ExpectKnownValue("data.gcore_cloud_k8s_versions.test",
						tfjsonpath.New("items"), knownvalue.ListSizeExact(1)),
				},
			},
		},
	})
}

// The shared helper that the cluster tests rely on must resolve to a usable
// version, so check it here against the same data source.
func TestAccCloudK8SVersionsDataSource_latestVersionHelper(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccCloudK8SVersionsLatestConfig(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownOutputValue("latest",
						knownvalue.StringRegexp(regexp.MustCompile(acctest.K8SVersionPattern))),
				},
			},
		},
	})
}

func testAccCloudK8SVersionsDataSourceConfig() string {
	return fmt.Sprintf(`
data "gcore_cloud_k8s_versions" "test" {
  project_id = %[1]s
  region_id  = %[2]s
}
`, acctest.ProjectID(), acctest.RegionID())
}

func testAccCloudK8SVersionsDataSourceConfigMaxItems(n int) string {
	return fmt.Sprintf(`
data "gcore_cloud_k8s_versions" "test" {
  project_id = %[1]s
  region_id  = %[2]s
  max_items  = %[3]d
}
`, acctest.ProjectID(), acctest.RegionID(), n)
}

func testAccCloudK8SVersionsLatestConfig() string {
	return acctest.K8SVersionConfig() + fmt.Sprintf(`
output "latest" {
  value = %s
}
`, acctest.K8SVersionRef)
}
