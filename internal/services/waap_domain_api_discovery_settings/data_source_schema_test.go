// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package waap_domain_api_discovery_settings_test

import (
	"context"
	"testing"

	"github.com/G-Core/terraform-provider-gcore/internal/services/waap_domain_api_discovery_settings"
	"github.com/G-Core/terraform-provider-gcore/internal/test_helpers"
)

func TestWaapDomainAPIDiscoverySettingsDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	model := (*waap_domain_api_discovery_settings.WaapDomainAPIDiscoverySettingsDataSourceModel)(nil)
	schema := waap_domain_api_discovery_settings.DataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(model, schema)
	errs.Report(t)
}
