package cdn_rule_template

import (
	"context"
	"fmt"
	"log"

	"github.com/G-Core/gcore-go/cdn"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/G-Core/terraform-provider-gcore/internal/sweep"
)

func init() {
	resource.AddTestSweepers("gcore_cdn_rule_template", &resource.Sweeper{
		Name: "gcore_cdn_rule_template",
		F:    sweepCDNRuleTemplates,
	})
}

// sweepCDNRuleTemplates deletes the rule templates created by the run being
// swept.
//
// Account-global: the listing holds every template in the account, and the
// system templates shared by all customers. The run token in the template name
// is the only thing bounding what gets deleted.
func sweepCDNRuleTemplates(_ string) error {
	const resourceType = "gcore_cdn_rule_template"
	defer sweep.Finish(resourceType)

	ctx := context.Background()
	target, err := sweep.Resolve(ctx)
	if err != nil {
		return err
	}

	// Collect first, delete second. Deleting while iterating an
	// offset-paginated collection shifts it, so the next offset skips exactly
	// as many items as were removed.
	var doomed []cdn.RuleTemplate
	iter := target.Client.CDN.RuleTemplates.ListAutoPaging(ctx, cdn.RuleTemplateListParams{})
	for iter.Next() {
		template := iter.Current()
		sweep.RecordListed(resourceType, 1)
		if !template.Default && sweep.ShouldSweep(resourceType, template.Name) {
			doomed = append(doomed, template)
		}
	}
	if err := iter.Err(); err != nil {
		if sweep.SkipSweepError(err) {
			log.Printf("[WARN] Skipping CDN rule template sweep: %s", err)
			return nil
		}
		return fmt.Errorf("error listing CDN rule templates: %w", err)
	}

	for _, template := range doomed {
		log.Printf("[INFO] Deleting CDN rule template: %s (%d)", template.Name, template.ID)
		if err := target.Client.CDN.RuleTemplates.Delete(ctx, template.ID); err != nil {
			sweep.RecordFailure(resourceType, template.Name, err)
			continue
		}
		sweep.RecordDeleted(resourceType, template.Name)
	}

	return nil
}
