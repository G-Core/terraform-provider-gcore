// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package waap_domain_settings

import (
	"context"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*WaapDomainSettingsDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "WAAP domain settings control the DDoS protection thresholds and API detection of a domain.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Description: "The domain ID",
				Computed:    true,
			},
			"domain_id": schema.Int64Attribute{
				Description: "The domain ID",
				Required:    true,
			},
			"api": schema.SingleNestedAttribute{
				Description: "API settings of a domain",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[WaapDomainSettingsAPIDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"api_urls": schema.ListAttribute{
						Description: "The API base paths for a domain. If your domain has a common base path for all API endpoints, it can be set here. When set or updated, each entry must contain at least one letter or digit; a value that would match the whole domain (such as \"/\") is rejected - to treat the entire domain as an API domain, use the `is_api` field instead.",
						Computed:    true,
						CustomType:  customfield.NewListType[types.String](ctx),
						ElementType: types.StringType,
					},
					"is_api": schema.BoolAttribute{
						Description: "Indicates if the domain is an API domain. All requests to an API domain are treated as API requests. If this is set to true then the `api_urls` field is ignored.",
						Computed:    true,
					},
				},
			},
			"ddos": schema.SingleNestedAttribute{
				Description: "DDoS settings for a domain.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[WaapDomainSettingsDDOSDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"burst_threshold": schema.Int64Attribute{
						Description: "The burst threshold detects sudden rises in traffic. If it is met and the number of requests is at least five times the last 2-second interval, DDoS protection will activate. Default is 1000.",
						Computed:    true,
						Validators: []validator.Int64{
							int64validator.Between(30, 10000),
						},
					},
					"global_threshold": schema.Int64Attribute{
						Description: "The global threshold is responsible for identifying DDoS attacks with a slow rise in traffic. If the threshold is met and the current number of requests is at least double that of the previous 10-second window, DDoS protection will activate. Default is 5000.",
						Computed:    true,
						Validators: []validator.Int64{
							int64validator.Between(250, 50000),
						},
					},
					"sub_second_threshold": schema.Int64Attribute{
						Description: "The sub-second threshold protects WAAP servers against attacks from traffic bursts. When this threshold is reached, the DDoS mode will activate on the affected WAAP server, not the whole WAAP cluster. Default is 50.",
						Computed:    true,
						Validators: []validator.Int64{
							int64validator.Between(25, 1000),
						},
					},
				},
			},
		},
	}
}

func (d *WaapDomainSettingsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *WaapDomainSettingsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
