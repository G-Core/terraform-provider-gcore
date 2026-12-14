// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_baremetal_server

import (
	"context"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*CloudBaremetalServersDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Bare metal servers are dedicated physical machines that boot an OS image from a local disk and connect to networks through ports, in any region of the project.",
		Attributes: map[string]schema.Attribute{
			"project_id": schema.Int64Attribute{
				Description: "Project ID.",
				Required:    true,
			},
			"managed": schema.BoolAttribute{
				Description: "Filter by managed status. true = managed by a service, false = customer-operated.",
				Optional:    true,
			},
			"managed_by": schema.StringAttribute{
				Description: "Filter by manager type, e.g. `k8s_cluster`.\nAvailable values: \"k8s_cluster\".",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("k8s_cluster"),
				},
			},
			"ids": schema.ListAttribute{
				Description: "Filter by baremetal server UUID(s).",
				Optional:    true,
				ElementType: types.StringType,
			},
			"managed_by_resource_ids": schema.ListAttribute{
				Description: "Filter by managing resource ID(s).",
				Optional:    true,
				ElementType: types.StringType,
			},
			"managed_by_resource_names": schema.ListAttribute{
				Description: "Filter by managing resource name(s).",
				Optional:    true,
				ElementType: types.StringType,
			},
			"network_ids": schema.ListAttribute{
				Description: "Filter by network ID(s) the server has a port on.",
				Optional:    true,
				ElementType: types.StringType,
			},
			"region_ids": schema.ListAttribute{
				Description: "Filter by region ID(s). Omit = all regions.",
				Optional:    true,
				ElementType: types.Int64Type,
			},
			"statuses": schema.ListAttribute{
				Description: "Filter by lifecycle status(es).",
				Optional:    true,
				Validators: []validator.List{
					listvalidator.ValueStringsAre(
						stringvalidator.OneOfCaseInsensitive(
							"active",
							"deleted",
							"deleting",
							"error",
							"provisioning",
							"rebooting",
							"rebuilding",
							"resizing",
							"stopped",
							"unknown",
							"updating",
						),
					),
				},
				ElementType: types.StringType,
			},
			"subnet_ids": schema.ListAttribute{
				Description: "Filter by subnet ID(s).",
				Optional:    true,
				ElementType: types.StringType,
			},
			"tags": schema.MapAttribute{
				Description: "Filter by exact tag key-value pairs, e.g. `tags[env]=prod&tags[team]=core`. Repeat a key to match any of several values for it, e.g. `tags[env]=prod&tags[env]=dev`. Values for one key are ORed, different keys are ANDed; values match case-insensitively.",
				Optional:    true,
				ElementType: types.ListType{
					ElemType: types.StringType,
				},
			},
			"created_at": schema.SingleNestedAttribute{
				Description: "Range filter on creation time.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"gt": schema.StringAttribute{
						Description: "Strictly after this timestamp, e.g. `[gt]=2026-01-01T00:00:00Z`.",
						Optional:    true,
						CustomType:  timetypes.RFC3339Type{},
					},
					"gte": schema.StringAttribute{
						Description: "At or after this timestamp (inclusive), e.g. `[gte]=2026-01-01T00:00:00Z`.",
						Optional:    true,
						CustomType:  timetypes.RFC3339Type{},
					},
					"lt": schema.StringAttribute{
						Description: "Strictly before this timestamp, e.g. `[lt]=2026-02-01T00:00:00Z`.",
						Optional:    true,
						CustomType:  timetypes.RFC3339Type{},
					},
					"lte": schema.StringAttribute{
						Description: "At or before this timestamp (inclusive), e.g. `[lte]=2026-02-01T00:00:00Z`.",
						Optional:    true,
						CustomType:  timetypes.RFC3339Type{},
					},
				},
			},
			"flavor_name": schema.SingleNestedAttribute{
				Description: "Operator flavor name filter.",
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
			"ip_address": schema.SingleNestedAttribute{
				Description: "Filter by an IP address of a port of the server. The filter compares the fixed IPs and the floating IPs of the port.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"contains": schema.ListAttribute{
						Description: "Substring match on IP address, e.g. `[contains]=192.168`. Repeat the key to match any substring.",
						Optional:    true,
						ElementType: types.StringType,
					},
					"exact": schema.ListAttribute{
						Description: "Exact IP match, e.g. `[exact]=192.168.1.10`. Repeat the key to match any of several.",
						Optional:    true,
						ElementType: types.StringType,
					},
				},
			},
			"name": schema.SingleNestedAttribute{
				Description: "Operator name filter, e.g. name[contains]=web.",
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
			"tag_key": schema.SingleNestedAttribute{
				Description: "Filter by tag key regardless of value, e.g. `tag_key[contains]=team`.",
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
			"tag_value": schema.SingleNestedAttribute{
				Description: "Filter by tag value regardless of key, e.g. `tag_value[prefix]=prod`.",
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
			"updated_at": schema.SingleNestedAttribute{
				Description: "Range filter on last-update time.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"gt": schema.StringAttribute{
						Description: "Strictly after this timestamp, e.g. `[gt]=2026-01-01T00:00:00Z`.",
						Optional:    true,
						CustomType:  timetypes.RFC3339Type{},
					},
					"gte": schema.StringAttribute{
						Description: "At or after this timestamp (inclusive), e.g. `[gte]=2026-01-01T00:00:00Z`.",
						Optional:    true,
						CustomType:  timetypes.RFC3339Type{},
					},
					"lt": schema.StringAttribute{
						Description: "Strictly before this timestamp, e.g. `[lt]=2026-02-01T00:00:00Z`.",
						Optional:    true,
						CustomType:  timetypes.RFC3339Type{},
					},
					"lte": schema.StringAttribute{
						Description: "At or before this timestamp (inclusive), e.g. `[lte]=2026-02-01T00:00:00Z`.",
						Optional:    true,
						CustomType:  timetypes.RFC3339Type{},
					},
				},
			},
			"order_by": schema.StringAttribute{
				Description: "Sort field and direction.\nAvailable values: \"created_at.asc\", \"created_at.desc\", \"name.asc\", \"name.desc\", \"region_id.asc\", \"region_id.desc\", \"status.asc\", \"status.desc\".",
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"created_at.asc",
						"created_at.desc",
						"name.asc",
						"name.desc",
						"region_id.asc",
						"region_id.desc",
						"status.asc",
						"status.desc",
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
				CustomType:  customfield.NewNestedObjectListType[CloudBaremetalServersItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "Baremetal server ID.",
							Computed:    true,
						},
						"created_at": schema.StringAttribute{
							Description: "Datetime when the server was created.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"flavor_name": schema.StringAttribute{
							Description: "Flavor name.",
							Computed:    true,
						},
						"image_id": schema.StringAttribute{
							Description: "Image ID the server was provisioned from.",
							Computed:    true,
						},
						"interfaces": schema.ListNestedAttribute{
							Description: "Attached network interfaces with trunk/bond metadata.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectListType[CloudBaremetalServersInterfacesDataSourceModel](ctx),
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"ip_assignments": schema.ListNestedAttribute{
										Description: "Fixed IPs assigned to the port, each with its floating IP.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectListType[CloudBaremetalServersInterfacesIPAssignmentsDataSourceModel](ctx),
										NestedObject: schema.NestedAttributeObject{
											Attributes: map[string]schema.Attribute{
												"floating_ip": schema.SingleNestedAttribute{
													Description: "Floating IP that translates this address. `null` when the address has no floating IP. An IPv6 address always has `null`.",
													Computed:    true,
													CustomType:  customfield.NewNestedObjectType[CloudBaremetalServersInterfacesIPAssignmentsFloatingIPDataSourceModel](ctx),
													Attributes: map[string]schema.Attribute{
														"id": schema.StringAttribute{
															Description: "Floating IP ID.",
															Computed:    true,
														},
														"ip_address": schema.StringAttribute{
															Description: "Public IP address of the floating IP.",
															Computed:    true,
														},
													},
												},
												"ip_address": schema.StringAttribute{
													Description: "The IP address assigned to the port from the specified subnet",
													Computed:    true,
												},
												"subnet_id": schema.StringAttribute{
													Description: "ID of the subnet that allocated the IP",
													Computed:    true,
												},
											},
										},
									},
									"mac_address": schema.StringAttribute{
										Description: "Port MAC address.",
										Computed:    true,
									},
									"network_id": schema.StringAttribute{
										Description: "Network the port is attached to.",
										Computed:    true,
									},
									"port_group": schema.Int64Attribute{
										Description: "0-based bond index. `null` on DPU/SmartNIC bare metal (no trunk).",
										Computed:    true,
									},
									"port_id": schema.StringAttribute{
										Description: "ID of the port that connects the server to the network.",
										Computed:    true,
									},
									"trunk": schema.SingleNestedAttribute{
										Description: "Trunk role within the bond. `null` when the port is not part of a trunk.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectType[CloudBaremetalServersInterfacesTrunkDataSourceModel](ctx),
										Attributes: map[string]schema.Attribute{
											"role": schema.StringAttribute{
												Description: "Role of this interface within its bond/trunk.\nAvailable values: \"parent\", \"sub_port\".",
												Computed:    true,
												Validators: []validator.String{
													stringvalidator.OneOfCaseInsensitive("parent", "sub_port"),
												},
											},
											"parent_port_id": schema.StringAttribute{
												Description: "Parent (bond) port ID.",
												Computed:    true,
											},
										},
									},
								},
							},
						},
						"managed_by": schema.SingleNestedAttribute{
							Description: "Service managing this server, or null if customer-operated.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[CloudBaremetalServersManagedByDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"resource_id": schema.StringAttribute{
									Description: "ID of the managing resource. Null when it is not known.",
									Computed:    true,
								},
								"resource_name": schema.StringAttribute{
									Description: "Name of the managing resource.",
									Computed:    true,
								},
								"type": schema.StringAttribute{
									Description: "Type of the managing service.\nAvailable values: \"k8s_cluster\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive("k8s_cluster"),
									},
								},
							},
						},
						"name": schema.StringAttribute{
							Description: "Baremetal server name.",
							Computed:    true,
						},
						"region_id": schema.Int64Attribute{
							Description: "Region ID.",
							Computed:    true,
						},
						"ssh_key_id": schema.StringAttribute{
							Description: "ID of the SSH key of the default user, or null.",
							Computed:    true,
						},
						"status": schema.StringAttribute{
							Description: "Canonical lifecycle status.\nAvailable values: \"active\", \"deleted\", \"deleting\", \"error\", \"provisioning\", \"rebooting\", \"rebuilding\", \"resizing\", \"stopped\", \"unknown\", \"updating\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"active",
									"deleted",
									"deleting",
									"error",
									"provisioning",
									"rebooting",
									"rebuilding",
									"resizing",
									"stopped",
									"unknown",
									"updating",
								),
							},
						},
						"system_tags": schema.MapAttribute{
							Description: "Read-only key-value tags set by the platform.",
							Computed:    true,
							CustomType:  customfield.NewMapType[types.String](ctx),
							ElementType: types.StringType,
						},
						"tags": schema.MapAttribute{
							Description: "Customer-owned key-value tags.",
							Computed:    true,
							CustomType:  customfield.NewMapType[types.String](ctx),
							ElementType: types.StringType,
						},
						"updated_at": schema.StringAttribute{
							Description: "Datetime when the server was last updated.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
					},
				},
			},
		},
	}
}

func (d *CloudBaremetalServersDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *CloudBaremetalServersDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
