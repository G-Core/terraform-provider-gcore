// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package waap_domain_api_discovery_settings_test

import (
	"context"
	"testing"

	"github.com/G-Core/terraform-provider-gcore/internal/services/waap_domain_api_discovery_settings"
	"github.com/G-Core/terraform-provider-gcore/internal/test_helpers"
)

func TestWaapDomainAPIDiscoverySettingsModelSchemaParity(t *testing.T) {
	t.Parallel()
	model := (*waap_domain_api_discovery_settings.WaapDomainAPIDiscoverySettingsModel)(nil)
	schema := waap_domain_api_discovery_settings.ResourceSchema(context.TODO())
	errs := test_helpers.ValidateResourceModelSchemaIntegrity(model, schema)
	errs.Report(t)
}
