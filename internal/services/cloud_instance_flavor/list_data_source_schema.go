// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_instance_flavor

import (
	"context"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*CloudInstanceFlavorsDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Instance flavors define the CPU, memory, and OS type of an instance, in all regions of the project.",
		Attributes: map[string]schema.Attribute{
			"project_id": schema.Int64Attribute{
				Description: "Project ID.",
				Required:    true,
			},
			"available": schema.BoolAttribute{
				Description: "Set to true to return only the available flavors. Set to false to return only the flavors that are disabled in their region or out of stock there. Omit it to return all flavors.",
				Optional:    true,
			},
			"compatible_with_boot_volume_id": schema.StringAttribute{
				Description: "Return only the flavors that can boot from this volume, from its image metadata. An unknown volume matches no flavor. A non-bootable volume or one without image metadata is a 400. At most one `compatible_with_`* parameter per request.",
				Optional:    true,
			},
			"compatible_with_image_id": schema.StringAttribute{
				Description: "Return only the flavors that can boot this image: its region, OS type and CPU architecture. An unknown image matches no flavor. At most one `compatible_with_`* parameter per request.",
				Optional:    true,
			},
			"compatible_with_snapshot_id": schema.StringAttribute{
				Description: "Return only the flavors that can boot from this snapshot, resolved through its parent volume's image metadata. An unknown snapshot matches no flavor. A parent volume with no image metadata is a 400. At most one `compatible_with_`* parameter per request.",
				Optional:    true,
			},
			"architectures": schema.ListAttribute{
				Description: "Filter by flavor architecture type(s).",
				Optional:    true,
				Validators: []validator.List{
					listvalidator.ValueStringsAre(
						stringvalidator.OneOfCaseInsensitive(
							"aarch64",
							"unknown",
							"x86_64",
						),
					),
				},
				ElementType: types.StringType,
			},
			"os_types": schema.ListAttribute{
				Description: "Filter by flavor operating system(s).",
				Optional:    true,
				Validators: []validator.List{
					listvalidator.ValueStringsAre(
						stringvalidator.OneOfCaseInsensitive(
							"linux",
							"unknown",
							"windows",
						),
					),
				},
				ElementType: types.StringType,
			},
			"region_ids": schema.ListAttribute{
				Description: "Filter by region ID(s). Omit = all regions.",
				Optional:    true,
				ElementType: types.Int64Type,
			},
			"name": schema.SingleNestedAttribute{
				Description: "Operator flavor name filter, e.g. name[prefix]=g2-.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"contains": schema.ListAttribute{
						Description: "Case-insensitive substring, e.g. `[contains]=web`. Repeat the key to match any substring.",
						Optional:    true,
						ElementType: types.StringType,
					},
					"exact": schema.ListAttribute{
						Description: "Case-insensitive exact match, e.g. `[exact]=web-1`. Repeat the key to match any of several.",
						Optional:    true,
						ElementType: types.StringType,
					},
					"prefix": schema.ListAttribute{
						Description: "Case-insensitive starts-with, e.g. `[prefix]=prod-`. Repeat the key to match any prefix.",
						Optional:    true,
						ElementType: types.StringType,
					},
					"suffix": schema.ListAttribute{
						Description: "Case-insensitive ends-with, e.g. `[suffix]=-db`. Repeat the key to match any suffix.",
						Optional:    true,
						ElementType: types.StringType,
					},
				},
			},
			"ram_mib": schema.SingleNestedAttribute{
				Description: "Range filter on RAM size in MiB.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"gt": schema.Int64Attribute{
						Description: "Strictly greater than, e.g. `[gt]=1`.",
						Optional:    true,
						Validators: []validator.Int64{
							int64validator.AtLeast(0),
						},
					},
					"gte": schema.Int64Attribute{
						Description: "Greater than or equal, e.g. `[gte]=2`.",
						Optional:    true,
						Validators: []validator.Int64{
							int64validator.AtLeast(0),
						},
					},
					"lt": schema.Int64Attribute{
						Description: "Strictly less than, e.g. `[lt]=8`.",
						Optional:    true,
						Validators: []validator.Int64{
							int64validator.AtLeast(0),
						},
					},
					"lte": schema.Int64Attribute{
						Description: "Less than or equal, e.g. `[lte]=4`.",
						Optional:    true,
						Validators: []validator.Int64{
							int64validator.AtLeast(0),
						},
					},
				},
			},
			"vcpus": schema.SingleNestedAttribute{
				Description: "Range filter on virtual CPU count.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"gt": schema.Int64Attribute{
						Description: "Strictly greater than, e.g. `[gt]=1`.",
						Optional:    true,
						Validators: []validator.Int64{
							int64validator.AtLeast(0),
						},
					},
					"gte": schema.Int64Attribute{
						Description: "Greater than or equal, e.g. `[gte]=2`.",
						Optional:    true,
						Validators: []validator.Int64{
							int64validator.AtLeast(0),
						},
					},
					"lt": schema.Int64Attribute{
						Description: "Strictly less than, e.g. `[lt]=8`.",
						Optional:    true,
						Validators: []validator.Int64{
							int64validator.AtLeast(0),
						},
					},
					"lte": schema.Int64Attribute{
						Description: "Less than or equal, e.g. `[lte]=4`.",
						Optional:    true,
						Validators: []validator.Int64{
							int64validator.AtLeast(0),
						},
					},
				},
			},
			"order_by": schema.StringAttribute{
				Description: "Sort field and direction.\nAvailable values: \"name.asc\", \"name.desc\", \"ram_mib.asc\", \"ram_mib.desc\", \"region_id.asc\", \"region_id.desc\", \"vcpus.asc\", \"vcpus.desc\".",
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"name.asc",
						"name.desc",
						"ram_mib.asc",
						"ram_mib.desc",
						"region_id.asc",
						"region_id.desc",
						"vcpus.asc",
						"vcpus.desc",
					),
				},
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
				CustomType:  customfield.NewNestedObjectListType[CloudInstanceFlavorsItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"architecture": schema.StringAttribute{
							Description: "Flavor architecture type.\nAvailable values: \"aarch64\", \"unknown\", \"x86_64\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"aarch64",
									"unknown",
									"x86_64",
								),
							},
						},
						"available": schema.BoolAttribute{
							Description: "Whether a new server of this flavor can be created in this region now. The value is false when the flavor is disabled in the region or is out of stock there.",
							Computed:    true,
						},
						"name": schema.StringAttribute{
							Description: "Flavor name.",
							Computed:    true,
						},
						"os_type": schema.StringAttribute{
							Description: "Flavor operating system.\nAvailable values: \"linux\", \"unknown\", \"windows\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"linux",
									"unknown",
									"windows",
								),
							},
						},
						"ram_mib": schema.Int64Attribute{
							Description: "RAM size in MiB.",
							Computed:    true,
						},
						"region_id": schema.Int64Attribute{
							Description: "Region ID.",
							Computed:    true,
						},
						"vcpus": schema.Int64Attribute{
							Description: "Virtual CPU count.",
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

func (d *CloudInstanceFlavorsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *CloudInstanceFlavorsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
