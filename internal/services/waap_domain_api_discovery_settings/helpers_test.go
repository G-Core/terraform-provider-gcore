package waap_domain_api_discovery_settings_test

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"testing"

	"github.com/G-Core/gcore-go/packages/param"
	"github.com/G-Core/gcore-go/packages/respjson"
	"github.com/G-Core/gcore-go/waap"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/G-Core/terraform-provider-gcore/internal/acctest"
)

const resourceName = "gcore_waap_domain_api_discovery_settings.test"

// apiDiscoveryFeature is the account feature that the API Discovery endpoints require.
const apiDiscoveryFeature = "api-discovery"

func hasAPIDiscovery(t *testing.T) bool {
	t.Helper()

	client, err := acctest.NewGcoreClient()
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	account, err := client.Waap.GetAccountOverview(context.Background())
	if err != nil {
		t.Fatalf("failed to read the WAAP account overview: %v", err)
	}
	return slices.Contains(account.Features, apiDiscoveryFeature)
}

// skipWithoutAPIDiscovery skips a test that needs the API Discovery feature on
// an account that does not have it.
func skipWithoutAPIDiscovery(t *testing.T) {
	t.Helper()

	if !hasAPIDiscovery(t) {
		t.Skipf("The account does not have the %q WAAP feature", apiDiscoveryFeature)
	}
}

func optString(f respjson.Field, v string) param.Opt[string] {
	if !f.Valid() {
		return param.Null[string]()
	}
	return param.NewOpt(v)
}

func optBool(f respjson.Field, v bool) param.Opt[bool] {
	if !f.Valid() {
		return param.Null[bool]()
	}
	return param.NewOpt(v)
}

func optInt(f respjson.Field, v int64) param.Opt[int64] {
	if !f.Valid() {
		return param.Null[int64]()
	}
	return param.NewOpt(v)
}

// restoreSettingsOnCleanup snapshots the shared test domain's API Discovery
// settings and puts them back when the test ends. Destroy leaves the settings in
// place, so without this every run would leave its last values on the domain.
func restoreSettingsOnCleanup(t *testing.T, domainID int64) {
	t.Helper()

	client, err := acctest.NewGcoreClient()
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	orig, err := client.Waap.Domains.APIDiscovery.Settings.Get(context.Background(), domainID)
	if err != nil {
		t.Fatalf("failed to read WAAP API Discovery settings: %v", err)
	}
	t.Cleanup(func() {
		_, err := client.Waap.Domains.APIDiscovery.Settings.Update(context.Background(), domainID, waap.DomainAPIDiscoverySettingUpdateParams{
			DescriptionFileLocation:          optString(orig.JSON.DescriptionFileLocation, orig.DescriptionFileLocation),
			DescriptionFileScanEnabled:       optBool(orig.JSON.DescriptionFileScanEnabled, orig.DescriptionFileScanEnabled),
			DescriptionFileScanIntervalHours: optInt(orig.JSON.DescriptionFileScanIntervalHours, orig.DescriptionFileScanIntervalHours),
			TrafficScanEnabled:               optBool(orig.JSON.TrafficScanEnabled, orig.TrafficScanEnabled),
			TrafficScanIntervalHours:         optInt(orig.JSON.TrafficScanIntervalHours, orig.TrafficScanIntervalHours),
		})
		if err != nil {
			t.Errorf("failed to restore WAAP API Discovery settings: %v", err)
		}
	})
}

// testAccCheckDestroy checks that destroy left the domain in place: the
// resource only drops the settings from state.
func testAccCheckDestroy(s *terraform.State) error {
	client, err := acctest.NewGcoreClient()
	if err != nil {
		return err
	}
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "gcore_waap_domain_api_discovery_settings" {
			continue
		}
		domainID, err := strconv.ParseInt(rs.Primary.Attributes["domain_id"], 10, 64)
		if err != nil {
			return fmt.Errorf("failed to parse domain_id: %w", err)
		}
		if _, err := client.Waap.Domains.Get(context.Background(), domainID); err != nil {
			return fmt.Errorf("WAAP domain %d is gone after destroy: %w", domainID, err)
		}
	}
	return nil
}

// setTrafficScanIntervalHours changes the interval outside Terraform, to test drift.
func setTrafficScanIntervalHours(t *testing.T, domainID, hours int64) {
	t.Helper()

	client, err := acctest.NewGcoreClient()
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	_, err = client.Waap.Domains.APIDiscovery.Settings.Update(context.Background(), domainID, waap.DomainAPIDiscoverySettingUpdateParams{
		TrafficScanIntervalHours: param.NewOpt(hours),
	})
	if err != nil {
		t.Fatalf("failed to update WAAP API Discovery settings: %v", err)
	}
}

func testAccConfig(domainID int64, body string) string {
	return fmt.Sprintf(`
resource "gcore_waap_domain_api_discovery_settings" "test" {
  domain_id = %d
%s
}
`, domainID, body)
}
