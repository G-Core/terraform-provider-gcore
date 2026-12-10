// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_port_test

import (
	"context"
	"testing"

	"github.com/G-Core/terraform-provider-gcore/internal/services/cloud_port"
	"github.com/G-Core/terraform-provider-gcore/internal/test_helpers"
)

func TestCloudPortsDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	model := (*cloud_port.CloudPortsDataSourceModel)(nil)
	schema := cloud_port.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(model, schema)
	errs.Report(t)
}
