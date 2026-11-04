// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package waap_domain_settings

import (
	"context"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*WaapDomainSettingsResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "WAAP domain settings control the DDoS protection thresholds and API detection of a domain.",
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
			"api": schema.SingleNestedAttribute{
				Description: "Editable API settings of a domain",
				Computed:    true,
				Optional:    true,
				CustomType:  customfield.NewNestedObjectType[WaapDomainSettingsAPIModel](ctx),
				Attributes: map[string]schema.Attribute{
					"api_urls": schema.ListAttribute{
						Description: "The API base paths for a domain. If your domain has a common base path for all API endpoints, it can be set here. When set or updated, each entry must contain at least one letter or digit; a value that would match the whole domain (such as \"/\") is rejected - to treat the entire domain as an API domain, use the `is_api` field instead.",
						Computed:    true,
						Optional:    true,
						CustomType:  customfield.NewListType[types.String](ctx),
						ElementType: types.StringType,
					},
					"is_api": schema.BoolAttribute{
						Description: "Indicates if the domain is an API domain. All requests to an API domain are treated as API requests. If this is set to true then the `api_urls` field is ignored.",
						Computed:    true,
						Optional:    true,
					},
				},
			},
			"ddos": schema.SingleNestedAttribute{
				Description: "Editable DDoS settings for a domain.",
				Computed:    true,
				Optional:    true,
				CustomType:  customfield.NewNestedObjectType[WaapDomainSettingsDDOSModel](ctx),
				Attributes: map[string]schema.Attribute{
					"burst_threshold": schema.Int64Attribute{
						Description: "The burst threshold detects sudden rises in traffic. If it is met and the number of requests is at least five times the last 2-second interval, DDoS protection will activate. Default is 1000.",
						Computed:    true,
						Optional:    true,
						Validators: []validator.Int64{
							int64validator.Between(30, 10000),
						},
					},
					"global_threshold": schema.Int64Attribute{
						Description: "The global threshold is responsible for identifying DDoS attacks with a slow rise in traffic. If the threshold is met and the current number of requests is at least double that of the previous 10-second window, DDoS protection will activate. Default is 5000.",
						Computed:    true,
						Optional:    true,
						Validators: []validator.Int64{
							int64validator.Between(250, 50000),
						},
					},
				},
			},
		},
	}
}

func (r *WaapDomainSettingsResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *WaapDomainSettingsResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
