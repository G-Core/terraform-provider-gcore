package waap_domain_settings

import (
	"context"
	"fmt"
	"log"

	"github.com/G-Core/gcore-go/packages/param"
	"github.com/G-Core/gcore-go/waap"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/G-Core/terraform-provider-gcore/internal/sweep"
)

func init() {
	resource.AddTestSweepers("gcore_waap_domain_settings", &resource.Sweeper{
		Name: "gcore_waap_domain_settings",
		F:    sweepWaapDomainSettings,
	})
}

// sweepWaapDomainSettings puts the settings of the WAAP test domain
// (sweep.WaapDomainID) back to their baseline. Every domain has settings and
// destroy leaves them in place, so there is nothing to delete. The tests restore
// the settings in t.Cleanup; this covers a run killed before that.
func sweepWaapDomainSettings(_ string) error {
	ctx := context.Background()
	// Resolve asserts GCORE_SWEEP_ACCOUNT_ID, so wrong credentials cannot reset
	// another account's domain.
	target, err := sweep.Resolve(ctx)
	if err != nil {
		return err
	}
	client := target.Client

	domainID, err := sweep.WaapDomainID(ctx, client)
	if err != nil {
		if sweep.SkipSweepError(err) {
			log.Printf("[WARN] Skipping WAAP domain settings sweep: %s", err)
			return nil
		}
		return err
	}

	log.Printf("[INFO] Resetting WAAP domain settings on domain %d", domainID)
	_, err = client.Waap.Domains.Settings.Update(ctx, domainID, waap.DomainSettingUpdateParams{
		API: waap.DomainSettingUpdateParamsAPI{
			IsAPI:   param.NewOpt(false),
			APIURLs: []string{},
		},
		DDOS: waap.DomainSettingUpdateParamsDDOS{
			GlobalThreshold: param.NewOpt[int64](5000),
			BurstThreshold:  param.NewOpt[int64](1000),
		},
	})
	if err != nil {
		return fmt.Errorf("error resetting WAAP domain settings on domain %d: %w", domainID, err)
	}
	return nil
}
