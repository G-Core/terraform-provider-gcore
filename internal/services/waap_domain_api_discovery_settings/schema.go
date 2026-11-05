// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package waap_domain_api_discovery_settings

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ resource.ResourceWithConfigValidators = (*WaapDomainAPIDiscoverySettingsResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "API Discovery settings control how WAAP scans a domain's API description file and traffic to discover its API paths.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Description:   "The domain ID",
				Computed:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseNonNullStateForUnknown(), int64planmodifier.RequiresReplace()},
			},
			"domain_id": schema.Int64Attribute{
				Description:   "The domain ID",
				Required:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseNonNullStateForUnknown(), int64planmodifier.RequiresReplace()},
			},
			"description_file_location": schema.StringAttribute{
				Description: "The URL of the API description file. This will be periodically scanned if `descriptionFileScanEnabled` is enabled. Supported formats are YAML and JSON, and it must adhere to OpenAPI versions 2, 3, or 3.1.",
				Computed:    true,
				Optional:    true,
			},
			"description_file_scan_enabled": schema.BoolAttribute{
				Description: "Indicates if periodic scan of the description file is enabled",
				Computed:    true,
				Optional:    true,
			},
			"description_file_scan_interval_hours": schema.Int64Attribute{
				Description: "The interval in hours for scanning the description file",
				Computed:    true,
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.Between(1, 24),
				},
			},
			"traffic_scan_enabled": schema.BoolAttribute{
				Description: "Indicates if traffic scan is enabled",
				Computed:    true,
				Optional:    true,
			},
			"traffic_scan_interval_hours": schema.Int64Attribute{
				Description: "The interval in hours for scanning the traffic",
				Computed:    true,
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.Between(1, 24),
				},
			},
		},
	}
}

func (r *WaapDomainAPIDiscoverySettingsResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *WaapDomainAPIDiscoverySettingsResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
