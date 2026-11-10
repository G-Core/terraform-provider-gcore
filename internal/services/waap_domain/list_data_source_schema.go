// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package waap_domain

import (
	"context"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*WaapDomainsDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "WAAP domains enable Web Application and API Protection for monitoring and defending web applications against security threats.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Description: "Filter domains based on the domain name or any of its aliases. Supports '*' as a wildcard character",
				Optional:    true,
			},
			"ordering": schema.StringAttribute{
				Description: "Sort the response by given field.\nAvailable values: \"id\", \"name\", \"status\", \"created_at\", \"-id\", \"-name\", \"-status\", \"-created_at\", \"total_requests\", \"-total_requests\", \"attacks_detected\", \"-attacks_detected\".",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"id",
						"name",
						"status",
						"created_at",
						"-id",
						"-name",
						"-status",
						"-created_at",
						"total_requests",
						"-total_requests",
						"attacks_detected",
						"-attacks_detected",
					),
				},
			},
			"status": schema.StringAttribute{
				Description: "Filter domains based on the domain status\nAvailable values: \"active\", \"bypass\", \"monitor\", \"locked\".",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"active",
						"bypass",
						"monitor",
						"locked",
					),
				},
			},
			"ids": schema.ListAttribute{
				Description: "Filter domains based on their IDs",
				Optional:    true,
				ElementType: types.Int64Type,
			},
			"max_items": schema.Int64Attribute{
				Description: "Max items to fetch, default: 1000",
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
				},
			},
			"items": schema.ListNestedAttribute{
				Description: "The items returned by the data source",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectListType[WaapDomainsItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.Int64Attribute{
							Description: "The domain ID",
							Computed:    true,
						},
						"created_at": schema.StringAttribute{
							Description: "The date and time the domain was created in ISO 8601 format",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"custom_page_set": schema.Int64Attribute{
							Description: "The ID of the custom page set",
							Computed:    true,
						},
						"name": schema.StringAttribute{
							Description: "The domain name",
							Computed:    true,
						},
						"status": schema.StringAttribute{
							Description: "The different statuses a domain can have\nAvailable values: \"active\", \"bypass\", \"monitor\", \"locked\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"active",
									"bypass",
									"monitor",
									"locked",
								),
							},
						},
						"aliases": schema.ListAttribute{
							Description: "CNAME aliases pointing at this domain's CDN resource",
							Computed:    true,
							CustomType:  customfield.NewListType[types.String](ctx),
							ElementType: types.StringType,
						},
						"cdn_resource_id": schema.Int64Attribute{
							Description: "The ID of the CDN resource this domain is bound to",
							Computed:    true,
						},
						"stats": schema.SingleNestedAttribute{
							Description: "Traffic statistics for a domain.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[WaapDomainsStatsDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"attacks_blocked": schema.Int64Attribute{
									Description: "Total number of blocked attacks for the last 30 days",
									Computed:    true,
								},
								"attacks_detected": schema.Int64Attribute{
									Description: "Total number of detected attacks for the last 30 days",
									Computed:    true,
								},
								"total_requests": schema.Int64Attribute{
									Description: "Total number of requests for the last 30 days",
									Computed:    true,
								},
							},
						},
					},
				},
			},
		},
	}
}

func (d *WaapDomainsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *WaapDomainsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
