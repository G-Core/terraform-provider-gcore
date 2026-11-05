package waap_domain_api_discovery_settings

import (
	"context"
	"fmt"
	"log"
	"slices"

	"github.com/G-Core/gcore-go/packages/param"
	"github.com/G-Core/gcore-go/waap"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/G-Core/terraform-provider-gcore/internal/sweep"
)

func init() {
	resource.AddTestSweepers("gcore_waap_domain_api_discovery_settings", &resource.Sweeper{
		Name: "gcore_waap_domain_api_discovery_settings",
		F:    sweepWaapDomainAPIDiscoverySettings,
	})
}

// sweepWaapDomainAPIDiscoverySettings turns off the API Discovery scans of the
// WAAP test domain (sweep.WaapDomainID). Every domain has these settings and
// destroy leaves them in place, so there is nothing to delete. The tests restore
// the settings in t.Cleanup; this covers a run killed before that.
func sweepWaapDomainAPIDiscoverySettings(_ string) error {
	ctx := context.Background()
	// Resolve asserts GCORE_SWEEP_ACCOUNT_ID, so wrong credentials cannot reset
	// another account's domain.
	target, err := sweep.Resolve(ctx)
	if err != nil {
		return err
	}
	client := target.Client

	account, err := client.Waap.GetAccountOverview(ctx)
	if err != nil {
		return fmt.Errorf("error reading the WAAP account overview: %w", err)
	}
	if !slices.Contains(account.Features, "api-discovery") {
		log.Printf("[INFO] Skipping WAAP API Discovery settings sweep: the account does not have the api-discovery feature")
		return nil
	}

	domainID, err := sweep.WaapDomainID(ctx, client)
	if err != nil {
		if sweep.SkipSweepError(err) {
			log.Printf("[WARN] Skipping WAAP API Discovery settings sweep: %s", err)
			return nil
		}
		return err
	}

	log.Printf("[INFO] Turning off the WAAP API Discovery scans on domain %d", domainID)
	_, err = client.Waap.Domains.APIDiscovery.Settings.Update(ctx, domainID, waap.DomainAPIDiscoverySettingUpdateParams{
		DescriptionFileScanEnabled: param.NewOpt(false),
		TrafficScanEnabled:         param.NewOpt(false),
	})
	if err != nil {
		return fmt.Errorf("error resetting WAAP API Discovery settings on domain %d: %w", domainID, err)
	}
	return nil
}
