// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_port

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

var _ datasource.DataSourceWithConfigValidators = (*CloudPortsDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Ports reserve IP addresses on a network and act as network interfaces of compute resources, with their own security groups and allowed address pairs.",
		Attributes: map[string]schema.Attribute{
			"project_id": schema.Int64Attribute{
				Description: "Project ID",
				Required:    true,
			},
			"attached": schema.BoolAttribute{
				Description: "Filter attached (true) or standalone (false) ports.",
				Optional:    true,
			},
			"managed": schema.BoolAttribute{
				Description: "Filter by managed status. true = managed by a service, false = customer-operated. A port with a manager type that this API version does not know counts as managed, but its `managed_by` is null. Cannot be combined with `managed_by` when false.",
				Optional:    true,
			},
			"managed_by": schema.StringAttribute{
				Description: "Filter by manager type, e.g. system or `k8s_cluster`.\nAvailable values: \"file_share\", \"gpu_baremetal_cluster\", \"gpu_virtual_cluster\", \"k8s_cluster\", \"load_balancer\", \"network\", \"router\", \"system\".",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"file_share",
						"gpu_baremetal_cluster",
						"gpu_virtual_cluster",
						"k8s_cluster",
						"load_balancer",
						"network",
						"router",
						"system",
					),
				},
			},
			"public": schema.BoolAttribute{
				Description: "Filter ports on networks that give publicly routed address space (true) or not (false).",
				Optional:    true,
			},
			"attached_to_resource_ids": schema.ListAttribute{
				Description: "Filter by attached resource ID(s). Matches ports attached to any of the given resources.",
				Optional:    true,
				ElementType: types.StringType,
			},
			"attached_to_resource_types": schema.ListAttribute{
				Description: "Filter by attachment resource type(s). A port matches if its type is any of the given values.",
				Optional:    true,
				Validators: []validator.List{
					listvalidator.ValueStringsAre(
						stringvalidator.OneOfCaseInsensitive(
							"baremetal_server",
							"basic_vm",
							"dhcp",
							"gpu_baremetal_server",
							"gpu_virtual_server",
							"instance",
							"load_balancer",
							"router",
						),
					),
				},
				ElementType: types.StringType,
			},
			"ids": schema.ListAttribute{
				Description: "Filter by port UUID(s).",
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
				Description: "Filter by network ID(s).",
				Optional:    true,
				ElementType: types.StringType,
			},
			"region_ids": schema.ListAttribute{
				Description: "Filter by region ID(s). Omit = all regions.",
				Optional:    true,
				ElementType: types.Int64Type,
			},
			"security_group_ids": schema.ListAttribute{
				Description: "Filter by security group ID(s). A port matches if it has any of the given security groups.",
				Optional:    true,
				ElementType: types.StringType,
			},
			"subnet_ids": schema.ListAttribute{
				Description: "Filter by subnet ID(s). A port matches if it has a fixed IP in any of the given subnets.",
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
			"ip_address": schema.SingleNestedAttribute{
				Description: "Filter by fixed IP address.",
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
				Description: "Sort field and direction. `network_grouping.asc` keeps the ports of one network together. In each region, the networks shared with the project come first, in the order of the share. If no shared network is public, the default public network of the region comes next. Then come other public networks, then all other networks.\nAvailable values: \"created_at.asc\", \"created_at.desc\", \"network_grouping.asc\", \"region_id.asc\", \"region_id.desc\", \"updated_at.asc\", \"updated_at.desc\".",
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"created_at.asc",
						"created_at.desc",
						"network_grouping.asc",
						"region_id.asc",
						"region_id.desc",
						"updated_at.asc",
						"updated_at.desc",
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
				CustomType:  customfield.NewNestedObjectListType[CloudPortsItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "Port ID",
							Computed:    true,
						},
						"allowed_address_pairs": schema.SetNestedAttribute{
							Description: "List of allowed address pairs. Sorted by `ip_address` for stable client refreshes.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectSetType[CloudPortsAllowedAddressPairsDataSourceModel](ctx),
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"ip_address": schema.StringAttribute{
										Description: "Subnet mask or IP address of the allowed address pair",
										Computed:    true,
									},
								},
							},
						},
						"attached_to": schema.SingleNestedAttribute{
							Description: "The compute resource this port is attached to, including trunk role for trunk parents and sub-ports. null when the port is standalone (unattached).",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[CloudPortsAttachedToDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"resource_id": schema.StringAttribute{
									Description: "ID of the compute resource the port is attached to. null for DHCP attachments.",
									Computed:    true,
								},
								"resource_type": schema.StringAttribute{
									Description: "Type of resource the port is attached to. null when the compute resource's type is not yet known.\nAvailable values: \"baremetal_server\", \"basic_vm\", \"dhcp\", \"gpu_baremetal_server\", \"gpu_virtual_server\", \"instance\", \"load_balancer\", \"router\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive(
											"baremetal_server",
											"basic_vm",
											"dhcp",
											"gpu_baremetal_server",
											"gpu_virtual_server",
											"instance",
											"load_balancer",
											"router",
										),
									},
								},
								"trunk": schema.SingleNestedAttribute{
									Description: "Trunk info: present when port is a trunk parent or `sub_port`. null otherwise.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[CloudPortsAttachedToTrunkDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"role": schema.StringAttribute{
											Description: "Trunk role. 'parent' means this port is a trunk parent.\nAvailable values: \"parent\", \"sub_port\".",
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("parent", "sub_port"),
											},
										},
										"parent_port_id": schema.StringAttribute{
											Description: "ID of the trunk parent port this sub-port belongs to.",
											Computed:    true,
										},
									},
								},
							},
						},
						"capabilities": schema.SingleNestedAttribute{
							Description: "What the driver enforces. null when the port is unattached or managed, or when the project sees the port only because it owns the network of the port. null also when this API version does not know the manager type. Such a port is read-only: a change or a delete returns permission-denied.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[CloudPortsCapabilitiesDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"allowed_address_pairs": schema.BoolAttribute{
									Description: "Whether the driver enforces allowed address pairs on this port",
									Computed:    true,
								},
								"port_security": schema.BoolAttribute{
									Description: "Whether the driver enforces port security on this port",
									Computed:    true,
								},
								"security_groups": schema.BoolAttribute{
									Description: "Whether the driver enforces security groups on this port",
									Computed:    true,
								},
							},
						},
						"created_at": schema.StringAttribute{
							Description: "Datetime when the port was created.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"ip_assignments": schema.ListNestedAttribute{
							Description: "List of IP addresses assigned to the port.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectListType[CloudPortsIPAssignmentsDataSourceModel](ctx),
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"ip_address": schema.StringAttribute{
										Description: "IP address assigned to the port",
										Computed:    true,
									},
									"subnet_id": schema.StringAttribute{
										Description: "ID of the subnet",
										Computed:    true,
									},
								},
							},
						},
						"mac_address": schema.StringAttribute{
							Description: "MAC address of the port",
							Computed:    true,
						},
						"managed_by": schema.SingleNestedAttribute{
							Description: "Service managing this port. null if customer-operated. null also when this API version does not know the manager type. Such a port is read-only: a change or a delete returns permission-denied.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[CloudPortsManagedByDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"resource_id": schema.StringAttribute{
									Description: "ID of the managing resource. Null for system.",
									Computed:    true,
								},
								"resource_name": schema.StringAttribute{
									Description: "Name of the managing resource. Null for system.",
									Computed:    true,
								},
								"type": schema.StringAttribute{
									Description: "Type of the managing service.\nAvailable values: \"file_share\", \"gpu_baremetal_cluster\", \"gpu_virtual_cluster\", \"k8s_cluster\", \"load_balancer\", \"network\", \"router\", \"system\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive(
											"file_share",
											"gpu_baremetal_cluster",
											"gpu_virtual_cluster",
											"k8s_cluster",
											"load_balancer",
											"network",
											"router",
											"system",
										),
									},
								},
							},
						},
						"network_id": schema.StringAttribute{
							Description: "ID of the network the port belongs to",
							Computed:    true,
						},
						"port_security_enabled": schema.BoolAttribute{
							Description: "When true, the driver enforces port security on this port (anti-spoofing checks and security-group filtering apply). When false, all traffic is allowed and security groups are not applied.",
							Computed:    true,
						},
						"region_id": schema.Int64Attribute{
							Description: "Region ID.",
							Computed:    true,
						},
						"security_group_ids": schema.SetAttribute{
							Description: "List of security group IDs applied to the port. Sorted lexicographically for stable client refreshes.",
							Computed:    true,
							CustomType:  customfield.NewSetType[types.String](ctx),
							ElementType: types.StringType,
						},
						"system_tags": schema.MapAttribute{
							Description: "Read-only key-value tags on the port, set by the platform and not modifiable by the user",
							Computed:    true,
							CustomType:  customfield.NewMapType[types.String](ctx),
							ElementType: types.StringType,
						},
						"tags": schema.MapAttribute{
							Description: "Key-value tags on the port",
							Computed:    true,
							CustomType:  customfield.NewMapType[types.String](ctx),
							ElementType: types.StringType,
						},
						"updated_at": schema.StringAttribute{
							Description: "Datetime when the port was last updated.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
					},
				},
			},
		},
	}
}

func (d *CloudPortsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *CloudPortsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
