// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_baremetal_flavor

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

var _ datasource.DataSourceWithConfigValidators = (*CloudBaremetalFlavorsDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Bare metal flavors define the CPU, memory, disks, and network cards of a bare metal server, in all regions of the project.",
		Attributes: map[string]schema.Attribute{
			"project_id": schema.Int64Attribute{
				Description: "Project ID.",
				Required:    true,
			},
			"compatible_with_image_id": schema.StringAttribute{
				Description: "Return only the flavors that can boot this image: its region, OS type and CPU architecture, minus the flavors registered as incompatible with its OS release. An unknown image matches no flavor.",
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
			"cpu_threads": schema.SingleNestedAttribute{
				Description: "Range filter on CPU thread count.",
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
			"name": schema.SingleNestedAttribute{
				Description: "Operator flavor name filter, e.g. name[prefix]=bm2-.",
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
			"order_by": schema.StringAttribute{
				Description: "Sort field and direction.\nAvailable values: \"cpu_threads.asc\", \"cpu_threads.desc\", \"name.asc\", \"name.desc\", \"ram_mib.asc\", \"ram_mib.desc\", \"region_id.asc\", \"region_id.desc\".",
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"cpu_threads.asc",
						"cpu_threads.desc",
						"name.asc",
						"name.desc",
						"ram_mib.asc",
						"ram_mib.desc",
						"region_id.asc",
						"region_id.desc",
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
				CustomType:  customfield.NewNestedObjectListType[CloudBaremetalFlavorsItemsDataSourceModel](ctx),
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
						"capacity": schema.Int64Attribute{
							Description: "How many servers of this flavor the client can build in this region now, after reservations. 0 also means the count is unavailable.",
							Computed:    true,
						},
						"cpu_threads": schema.Int64Attribute{
							Description: "CPU thread count. The server is dedicated, so nothing is oversubscribed.",
							Computed:    true,
						},
						"hardware_description": schema.SingleNestedAttribute{
							Description: "Hardware of the flavor, as text to show to a person.\n\n`disk` gives the disk layout. `license` marks a Windows flavor. The value is null for a flavor\nwith no hardware text.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[CloudBaremetalFlavorsHardwareDescriptionDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"cpu": schema.StringAttribute{
									Description: "CPU model and core count.",
									Computed:    true,
								},
								"disk": schema.StringAttribute{
									Description: "Disk layout, including count and RAID level.",
									Computed:    true,
								},
								"license": schema.StringAttribute{
									Description: "Bundled license, empty for the Linux variants.",
									Computed:    true,
								},
								"network": schema.StringAttribute{
									Description: "Network interfaces.",
									Computed:    true,
								},
								"ram": schema.StringAttribute{
									Description: "Memory size.",
									Computed:    true,
								},
							},
						},
						"name": schema.StringAttribute{
							Description: "Flavor name.",
							Computed:    true,
						},
						"networking_capabilities": schema.SingleNestedAttribute{
							Description: "What ports attached to a server of this flavor support.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[CloudBaremetalFlavorsNetworkingCapabilitiesDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"allowed_address_pairs": schema.BoolAttribute{
									Description: "Whether ports on this flavor accept allowed address pairs.",
									Computed:    true,
								},
								"port_security": schema.BoolAttribute{
									Description: "Whether ports on this flavor accept port security.",
									Computed:    true,
								},
								"security_groups": schema.BoolAttribute{
									Description: "Whether ports on this flavor accept security groups.",
									Computed:    true,
								},
							},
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
						"reserved_capacity": schema.Int64Attribute{
							Description: "How many of `capacity` exist only because of the client's own reservations.",
							Computed:    true,
						},
						"resource_class": schema.StringAttribute{
							Description: "Hardware class the flavor is served from. The value is null if the flavor has no resource class.",
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

func (d *CloudBaremetalFlavorsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *CloudBaremetalFlavorsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
