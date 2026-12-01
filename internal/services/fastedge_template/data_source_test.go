package fastedge_template_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/G-Core/terraform-provider-gcore/internal/acctest"
)

func TestAccFastedgeTemplateDataSource_basic(t *testing.T) {
	rName := acctest.RandomName()
	binaryID := testAccBinaryID(t)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             acctest.RetryDestroy(testAccCheckFastedgeTemplateDestroy),
		Steps: []resource.TestStep{
			{
				Config: testAccFastedgeTemplateConfig(binaryID, rName, "desc", "[]") + `
data "gcore_fastedge_template" "test" {
  template_id = gcore_fastedge_template.test.id
}
`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("data.gcore_fastedge_template.test",
						tfjsonpath.New("name"), knownvalue.StringExact(rName)),
					statecheck.ExpectKnownValue("data.gcore_fastedge_template.test",
						tfjsonpath.New("owned"), knownvalue.Bool(true)),
				},
			},
		},
	})
}
