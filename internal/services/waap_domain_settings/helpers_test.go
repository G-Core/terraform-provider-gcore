package waap_domain_settings_test

import (
	"context"
	"fmt"
	"strconv"
	"testing"

	"github.com/G-Core/gcore-go/packages/param"
	"github.com/G-Core/gcore-go/waap"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/G-Core/terraform-provider-gcore/internal/acctest"
)

const resourceName = "gcore_waap_domain_settings.test"

// restoreSettingsOnCleanup snapshots the shared test domain's settings and puts
// them back when the test ends. Destroy leaves the settings in place, so
// without this every run would leave its last values on the domain.
func restoreSettingsOnCleanup(t *testing.T, domainID int64) {
	t.Helper()

	client, err := acctest.NewGcoreClient()
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	orig, err := client.Waap.Domains.Settings.Get(context.Background(), domainID)
	if err != nil {
		t.Fatalf("failed to read WAAP domain settings: %v", err)
	}
	t.Cleanup(func() {
		urls := append([]string{}, orig.API.APIURLs...)
		_, err := client.Waap.Domains.Settings.Update(context.Background(), domainID, waap.DomainSettingUpdateParams{
			API: waap.DomainSettingUpdateParamsAPI{
				IsAPI:   param.NewOpt(orig.API.IsAPI),
				APIURLs: urls,
			},
			DDOS: waap.DomainSettingUpdateParamsDDOS{
				GlobalThreshold: param.NewOpt(orig.DDOS.GlobalThreshold),
				BurstThreshold:  param.NewOpt(orig.DDOS.BurstThreshold),
			},
		})
		if err != nil {
			t.Errorf("failed to restore WAAP domain settings: %v", err)
		}
	})
}

// testAccCheckWaapDomainSettingsDestroy checks that destroy left the domain in
// place: the resource only drops the settings from state.
func testAccCheckWaapDomainSettingsDestroy(s *terraform.State) error {
	client, err := acctest.NewGcoreClient()
	if err != nil {
		return err
	}
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "gcore_waap_domain_settings" {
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

// setGlobalThreshold changes the threshold outside Terraform, to test drift.
func setGlobalThreshold(t *testing.T, domainID, threshold int64) {
	t.Helper()

	client, err := acctest.NewGcoreClient()
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	_, err = client.Waap.Domains.Settings.Update(context.Background(), domainID, waap.DomainSettingUpdateParams{
		DDOS: waap.DomainSettingUpdateParamsDDOS{GlobalThreshold: param.NewOpt(threshold)},
	})
	if err != nil {
		t.Fatalf("failed to update WAAP domain settings: %v", err)
	}
}

func testAccWaapDomainSettingsConfig(domainID int64, body string) string {
	return fmt.Sprintf(`
resource "gcore_waap_domain_settings" "test" {
  domain_id = %d
%s
}
`, domainID, body)
}
