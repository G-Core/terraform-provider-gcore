package cloud_port

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// requiredInEntry requires a value in each configured entry of a nested collection.
//
// The schema marks these values optional and computed. Otherwise Terraform plans to remove an
// omitted ip_assignments or allowed_address_pairs collection whose state holds such a value,
// instead of keeping the state.
type requiredInEntry struct{}

var _ validator.String = requiredInEntry{}

func (requiredInEntry) Description(context.Context) string {
	return "value is required in each entry"
}

func (v requiredInEntry) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (requiredInEntry) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() {
		resp.Diagnostics.AddAttributeError(req.Path, "Missing required argument",
			fmt.Sprintf("The argument %q is required in each entry.", req.Path.Steps()[len(req.Path.Steps())-1]))
	}
}
