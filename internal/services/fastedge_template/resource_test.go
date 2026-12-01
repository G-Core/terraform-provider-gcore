package fastedge_template_test

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"testing"

	"github.com/G-Core/gcore-go"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/G-Core/terraform-provider-gcore/internal/acctest"
)

// testAccBinaryID returns the ID of an existing WebAssembly binary to build
// templates on. The API rejects anything but a real component, so a test cannot
// upload a stand-in; point GCORE_FASTEDGE_BINARY_ID at a binary in the account.
func testAccBinaryID(t *testing.T) string {
	t.Helper()
	id := os.Getenv("GCORE_FASTEDGE_BINARY_ID")
	if id == "" {
		t.Skip("GCORE_FASTEDGE_BINARY_ID must be set to an existing FastEdge binary ID")
	}
	return id
}

func TestAccFastedgeTemplate_basic(t *testing.T) {
	rName := acctest.RandomName()
	binaryID := testAccBinaryID(t)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckFastedgeTemplateDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccFastedgeTemplateConfig(binaryID, rName, "first description", `[
    {
      name      = "API_KEY"
      data_type = "string"
      mandatory = true
      descr     = "API key"
    }
  ]`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_fastedge_template.test",
						tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("gcore_fastedge_template.test",
						tfjsonpath.New("name"), knownvalue.StringExact(rName)),
					statecheck.ExpectKnownValue("gcore_fastedge_template.test",
						tfjsonpath.New("short_descr"), knownvalue.StringExact("first description")),
					statecheck.ExpectKnownValue("gcore_fastedge_template.test",
						tfjsonpath.New("params"), knownvalue.ListSizeExact(1)),
				},
			},
			{
				ResourceName:      "gcore_fastedge_template.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccFastedgeTemplateConfig(binaryID, rName, "second description", `[
    {
      name      = "API_KEY"
      data_type = "string"
      mandatory = true
      descr     = "API key"
    },
    {
      name      = "REGION"
      data_type = "string"
    }
  ]`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_fastedge_template.test",
						tfjsonpath.New("short_descr"), knownvalue.StringExact("second description")),
					statecheck.ExpectKnownValue("gcore_fastedge_template.test",
						tfjsonpath.New("params"), knownvalue.ListSizeExact(2)),
				},
			},
			{
				// Removing an optional attribute must update in place.
				Config: fmt.Sprintf(`
resource "gcore_fastedge_template" "test" {
  name      = %[2]q
  binary_id = %[1]s
  params    = []
}
`, binaryID, rName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_fastedge_template.test",
						tfjsonpath.New("short_descr"), knownvalue.Null()),
					statecheck.ExpectKnownValue("gcore_fastedge_template.test",
						tfjsonpath.New("params"), knownvalue.ListSizeExact(0)),
				},
			},
		},
	})
}

func TestAccFastedgeTemplate_minimal(t *testing.T) {
	rName := acctest.RandomName()
	binaryID := testAccBinaryID(t)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckFastedgeTemplateDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccFastedgeTemplateConfig(binaryID, rName, "", "[]"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("gcore_fastedge_template.test",
						tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("gcore_fastedge_template.test",
						tfjsonpath.New("params"), knownvalue.ListSizeExact(0)),
				},
			},
		},
	})
}

func testAccCheckFastedgeTemplateDestroy(s *terraform.State) error {
	return acctest.CheckResourceDestroyed(s, "gcore_fastedge_template", func(client *gcore.Client, id string) error {
		idInt, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			return fmt.Errorf("failed to parse template ID: %w", err)
		}
		_, err = client.Fastedge.Templates.Get(context.Background(), idInt)
		return err
	})
}

func testAccFastedgeTemplateConfig(binaryID, name, shortDescr, params string) string {
	return fmt.Sprintf(`
resource "gcore_fastedge_template" "test" {
  name        = %[2]q
  binary_id   = %[1]s
  short_descr = %[3]q
  params      = %[4]s
}
`, binaryID, name, shortDescr, params)
}
