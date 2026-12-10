// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_port

import (
	"context"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*CloudPortResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Ports reserve IP addresses on a network and act as network interfaces of compute resources, with their own security groups and allowed address pairs.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"project_id": schema.Int64Attribute{
				Description:   "Project ID",
				Required:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"region_id": schema.Int64Attribute{
				Description:   "Region ID where the port is created",
				Required:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"network_id": schema.StringAttribute{
				Description:   "Network to create the port in. When omitted, it is the network of the subnets in `ip_assignments`, or the region's public network if `ip_assignments` is omitted. Every subnet in `ip_assignments` must belong to it.",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplaceIfConfigured(), stringplanmodifier.UseStateForUnknown()},
			},
			"port_security_enabled": schema.BoolAttribute{
				Description:   "When true, the network driver enforces port security on this port (anti-spoofing checks and security-group filtering apply). Defaults to the network's setting.",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"security_group_ids": schema.SetAttribute{
				Description:   "List of security group IDs to attach to the port.",
				Computed:      true,
				Optional:      true,
				CustomType:    customfield.NewSetType[types.String](ctx),
				ElementType:   types.StringType,
				PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()},
				Validators:    []validator.Set{setvalidator.SizeAtMost(10)},
			},
			"tags": schema.MapAttribute{
				Description:   "Key-value tags to associate with the resource. A tag is a key-value pair that can be associated with a resource, enabling efficient filtering and grouping for better organization and management. Both tag keys and values have a maximum length of 255 characters. Tag keys and values cannot contain characters from U+0080 to U+00FF or above U+FFFF. Some tags are read-only and cannot be modified by the user. Tags are also integrated with cost reports, allowing cost data to be filtered based on tag keys or values.",
				Computed:      true,
				Optional:      true,
				CustomType:    customfield.NewMapType[types.String](ctx),
				ElementType:   types.StringType,
				PlanModifiers: []planmodifier.Map{mapplanmodifier.UseStateForUnknown()},
			},
			"allowed_address_pairs": schema.SetNestedAttribute{
				Description:   "A set of zero or more allowed port address pair and/or subnet masks.",
				Computed:      true,
				Optional:      true,
				CustomType:    customfield.NewNestedObjectSetType[CloudPortAllowedAddressPairsModel](ctx),
				PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()},
				Validators:    []validator.Set{setvalidator.SizeAtMost(10)},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"ip_address": schema.StringAttribute{
							Description: "IP address or subnet of the allowed address pair. Required in each entry.",
							Computed:    true,
							Optional:    true,
							Validators:  []validator.String{requiredInEntry{}},
						},
					},
				},
			},
			"ip_assignments": schema.ListNestedAttribute{
				Description:   "IP addresses to assign. All subnets must belong to the same network. Repeat a subnet to get several addresses from it. Omit the field to get one address from an IPv4 subnet.",
				Computed:      true,
				Optional:      true,
				CustomType:    customfield.NewNestedObjectListType[CloudPortIPAssignmentsModel](ctx),
				PlanModifiers: []planmodifier.List{listplanmodifier.UseStateForUnknown()},
				Validators:    []validator.List{listvalidator.SizeBetween(1, 64)},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"subnet_id": schema.StringAttribute{
							Description: "ID of the subnet. Required in each entry.",
							Computed:    true,
							Optional:    true,
							Validators:  []validator.String{requiredInEntry{}},
						},
						"ip_address": schema.StringAttribute{
							Description: "IP address to assign. Omit it to get any free address of the subnet, which is the only option when the subnet's free addresses are not known to the caller.",
							Computed:    true,
							Optional:    true,
						},
					},
				},
			},
			"created_at": schema.StringAttribute{
				Description:   "Datetime when the port was created.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"mac_address": schema.StringAttribute{
				Description:   "MAC address of the port",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"updated_at": schema.StringAttribute{
				Description: "Datetime when the port was last updated.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"system_tags": schema.MapAttribute{
				Description: "Read-only key-value tags on the port, set by the platform and not modifiable by the user",
				Computed:    true,
				CustomType:  customfield.NewMapType[types.String](ctx),
				ElementType: types.StringType,
			},
			"attached_to": schema.SingleNestedAttribute{
				Description: "The compute resource this port is attached to, including trunk role for trunk parents and sub-ports. null when the port is standalone (unattached).",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[CloudPortAttachedToModel](ctx),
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
						CustomType:  customfield.NewNestedObjectType[CloudPortAttachedToTrunkModel](ctx),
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
				CustomType:  customfield.NewNestedObjectType[CloudPortCapabilitiesModel](ctx),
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
			"managed_by": schema.SingleNestedAttribute{
				Description: "Service managing this port. null if customer-operated. null also when this API version does not know the manager type. Such a port is read-only: a change or a delete returns permission-denied.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[CloudPortManagedByModel](ctx),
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
		},
	}
}

func (r *CloudPortResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *CloudPortResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
