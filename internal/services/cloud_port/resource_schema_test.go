// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_port_test

import (
	"context"
	"testing"

	"github.com/G-Core/terraform-provider-gcore/internal/services/cloud_port"
	"github.com/G-Core/terraform-provider-gcore/internal/test_helpers"
)

func TestCloudPortModelSchemaParity(t *testing.T) {
	t.Parallel()
	model := (*cloud_port.CloudPortModel)(nil)
	schema := cloud_port.ResourceSchema(context.TODO())
	errs := test_helpers.ValidateResourceModelSchemaIntegrity(model, schema)
	errs.Report(t)
}
