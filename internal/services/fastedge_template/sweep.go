package fastedge_template

import (
	"context"
	"fmt"
	"log"

	"github.com/G-Core/gcore-go/fastedge"
	"github.com/G-Core/gcore-go/packages/param"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/G-Core/terraform-provider-gcore/internal/sweep"
)

func init() {
	resource.AddTestSweepers("gcore_fastedge_template", &resource.Sweeper{
		Name: "gcore_fastedge_template",
		F:    sweepFastedgeTemplates,
	})
}

func sweepFastedgeTemplates(_ string) error {
	const resourceType = "gcore_fastedge_template"
	defer sweep.Finish(resourceType)

	ctx := context.Background()
	target, err := sweep.Resolve(ctx)
	if err != nil {
		return err
	}

	// Collect first, delete second: deleting while paging shifts the offsets.
	// Only templates owned by this client are listed, and the name prefix and
	// run token still bound what gets deleted.
	var doomed []fastedge.TemplateShort
	iter := target.Client.Fastedge.Templates.ListAutoPaging(ctx, fastedge.TemplateListParams{
		OnlyMine: param.NewOpt(true),
	})
	for iter.Next() {
		tpl := iter.Current()
		sweep.RecordListed(resourceType, 1)
		if sweep.ShouldSweep(resourceType, tpl.Name) {
			doomed = append(doomed, tpl)
		}
	}
	if err := iter.Err(); err != nil {
		if sweep.SkipSweepError(err) {
			log.Printf("[WARN] Skipping fastedge template sweep: %s", err)
			return nil
		}
		return fmt.Errorf("error listing fastedge templates: %w", err)
	}

	for _, tpl := range doomed {
		log.Printf("[INFO] Deleting fastedge template: %s (%d)", tpl.Name, tpl.ID)
		if err := target.Client.Fastedge.Templates.Delete(ctx, tpl.ID, fastedge.TemplateDeleteParams{}); err != nil {
			sweep.RecordFailure(resourceType, tpl.Name, err)
			continue
		}
		sweep.RecordDeleted(resourceType, tpl.Name)
	}

	return nil
}
