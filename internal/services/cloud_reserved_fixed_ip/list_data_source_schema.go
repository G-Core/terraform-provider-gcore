// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_reserved_fixed_ip

import (
	"context"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ datasource.DataSourceWithConfigValidators = (*CloudReservedFixedIPsDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Reserved fixed IPs are static IP addresses that persist independently of instances and can be used as virtual IPs (VIPs) for high availability.",
		Attributes: map[string]schema.Attribute{
			"project_id": schema.Int64Attribute{
				Description: "Project ID",
				Optional:    true,
			},
			"region_id": schema.Int64Attribute{
				Description: "Region ID",
				Optional:    true,
			},
			"device_id": schema.StringAttribute{
				Description: "Filter IPs by device ID it is attached to",
				Optional:    true,
			},
			"ip_address": schema.StringAttribute{
				Description: "Optional. An IPv4 address to filter results by. Regular expression allowed",
				Optional:    true,
			},
			"available_only": schema.BoolAttribute{
				Description: "Set True if response should only list IP addresses that are not attached to any instance",
				Computed:    true,
				Optional:    true,
			},
			"external_only": schema.BoolAttribute{
				Description: "Set to true if the response should only list public IP addresses",
				Computed:    true,
				Optional:    true,
			},
			"internal_only": schema.BoolAttribute{
				Description: "Set to true if the response should only list private IP addresses",
				Computed:    true,
				Optional:    true,
			},
			"order_by": schema.StringAttribute{
				Description: "Optional. Ordering reserved fixed IP list result by name, status, `updated_at`, `fixed_ip_address` or `created_at` fields of the reserved fixed IP and directions (status.asc).\nAvailable values: \"created_at.asc\", \"created_at.desc\", \"fixed_ip_address.asc\", \"fixed_ip_address.desc\", \"name.asc\", \"name.desc\", \"status.asc\", \"status.desc\", \"updated_at.asc\", \"updated_at.desc\".",
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"created_at.asc",
						"created_at.desc",
						"fixed_ip_address.asc",
						"fixed_ip_address.desc",
						"name.asc",
						"name.desc",
						"status.asc",
						"status.desc",
						"updated_at.asc",
						"updated_at.desc",
					),
				},
			},
			"vip_only": schema.BoolAttribute{
				Description: "Set to true if the response should only list VIPs",
				Computed:    true,
				Optional:    true,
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
				CustomType:  customfield.NewNestedObjectListType[CloudReservedFixedIPsItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"allowed_address_pairs": schema.ListNestedAttribute{
							Description: "Group of subnet masks and/or IP addresses that share the current IP as VIP",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectListType[CloudReservedFixedIPsAllowedAddressPairsDataSourceModel](ctx),
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"ip_address": schema.StringAttribute{
										Description: "Subnet mask or IP address of the port specified in `allowed_address_pairs`",
										Computed:    true,
									},
									"mac_address": schema.StringAttribute{
										Description: "MAC address of the port specified in `allowed_address_pairs`. Null when the pair has no explicit MAC.",
										Computed:    true,
									},
								},
							},
						},
						"attachments": schema.ListNestedAttribute{
							Description: "Reserved fixed IP attachment entities",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectListType[CloudReservedFixedIPsAttachmentsDataSourceModel](ctx),
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"resource_id": schema.StringAttribute{
										Description: "Resource ID. Null when the attachment's resource is unknown.",
										Computed:    true,
									},
									"resource_type": schema.StringAttribute{
										Description: "Resource type. Null when the attachment's resource type is unknown.",
										Computed:    true,
									},
								},
							},
						},
						"created_at": schema.StringAttribute{
							Description: "Datetime when the reserved fixed IP was created",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"creator_task_id": schema.StringAttribute{
							Description: "Task that created this entity. Null when the reservation wasn't created via a tracked task.",
							Computed:    true,
						},
						"fixed_ip_address": schema.StringAttribute{
							Description: "IPv4 address of the reserved fixed IP. Null when the reservation has no IPv4 address.",
							Computed:    true,
						},
						"fixed_ipv6_address": schema.StringAttribute{
							Description: "IPv6 address of the reserved fixed IP. Null when the reservation has no IPv6 address.",
							Computed:    true,
						},
						"is_external": schema.BoolAttribute{
							Description: "If reserved fixed IP belongs to a public network",
							Computed:    true,
						},
						"is_vip": schema.BoolAttribute{
							Description: "If reserved fixed IP is a VIP",
							Computed:    true,
						},
						"name": schema.StringAttribute{
							Description: "Reserved fixed IP name",
							Computed:    true,
						},
						"network_id": schema.StringAttribute{
							Description: "ID of the network the port is attached to",
							Computed:    true,
						},
						"port_id": schema.StringAttribute{
							Description: "ID of the port underlying the reserved fixed IP",
							Computed:    true,
						},
						"project_id": schema.Int64Attribute{
							Description: "Project ID. Null in an internal, project-less context.",
							Computed:    true,
						},
						"region": schema.StringAttribute{
							Description: "Region name",
							Computed:    true,
						},
						"region_id": schema.Int64Attribute{
							Description: "Region ID",
							Computed:    true,
						},
						"status": schema.StringAttribute{
							Description: "Underlying port status",
							Computed:    true,
						},
						"subnet_id": schema.StringAttribute{
							Description: "ID of the subnet that owns the IP address. Null when the reservation has no IPv4 address.",
							Computed:    true,
						},
						"subnet_v6_id": schema.StringAttribute{
							Description: "ID of the subnet that owns the IPv6 address. Null when the reservation has no IPv6 address.",
							Computed:    true,
						},
						"updated_at": schema.StringAttribute{
							Description: "Datetime when the reserved fixed IP was last updated",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
					},
				},
			},
		},
	}
}

func (d *CloudReservedFixedIPsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *CloudReservedFixedIPsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
