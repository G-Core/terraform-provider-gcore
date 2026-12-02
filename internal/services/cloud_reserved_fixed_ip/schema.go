// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_reserved_fixed_ip

import (
	"context"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/G-Core/terraform-provider-gcore/internal/planmodifiers"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ resource.ResourceWithConfigValidators = (*CloudReservedFixedIPResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Reserved fixed IPs are static IP addresses that persist independently of instances and can be used as virtual IPs (VIPs) for high availability.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"project_id": schema.Int64Attribute{
				Description:   "Project ID",
				Optional:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplaceIfConfigured()},
			},
			"region_id": schema.Int64Attribute{
				Description:   "Region ID",
				Optional:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplaceIfConfigured()},
			},
			"type": schema.StringAttribute{
				Description: "Type of the reserved fixed IP. `external`: the platform selects an address in a public network. `subnet`: an address in the subnet `subnet_id`. `any_subnet`: an address in a subnet of the network `network_id`. `ip_address`: the address `ip_address` in the network `network_id`. `port`: the address of the port `port_id`.\nAvailable values: \"external\", \"subnet\", \"any_subnet\", \"ip_address\", \"port\".",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"external",
						"subnet",
						"any_subnet",
						"ip_address",
						"port",
					),
				},
				PlanModifiers: []planmodifier.String{reservedFixedIPTypeModifier()},
			},
			"ip_address": schema.StringAttribute{
				Description:   "Reserved fixed IP will be allocated the given IP address",
				Optional:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"ip_family": schema.StringAttribute{
				Description: "Which subnets should be selected: IPv4, IPv6 or use dual stack.\nAvailable values: \"dual\", \"ipv4\", \"ipv6\".",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"dual",
						"ipv4",
						"ipv6",
					),
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"network_id": schema.StringAttribute{
				Description: "Reserved fixed IP will be allocated in a subnet of this network",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					planmodifiers.StringRequiresReplaceIfConfiguredPreservingState(),
				},
			},
			"port_id": schema.StringAttribute{
				Description:   "Port ID to make a reserved fixed IP (for example, `vip_port_id` of the Load Balancer entity).",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplaceIfConfigured()},
			},
			"subnet_id": schema.StringAttribute{
				Description: "Reserved fixed IP will be allocated in this subnet",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					planmodifiers.StringRequiresReplaceIfConfiguredPreservingState(),
				},
			},
			"is_vip": schema.BoolAttribute{
				Description:   "If reserved fixed IP is a VIP",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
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
			"name": schema.StringAttribute{
				Description: "Reserved fixed IP name",
				Computed:    true,
			},
			"region": schema.StringAttribute{
				Description: "Region name",
				Computed:    true,
			},
			"status": schema.StringAttribute{
				Description: "Underlying port status",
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
			"allowed_address_pairs": schema.ListNestedAttribute{
				Description: "Group of subnet masks and/or IP addresses that share the current IP as VIP",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectListType[CloudReservedFixedIPAllowedAddressPairsModel](ctx),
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
				CustomType:  customfield.NewNestedObjectListType[CloudReservedFixedIPAttachmentsModel](ctx),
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
		},
	}
}

func (r *CloudReservedFixedIPResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *CloudReservedFixedIPResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
