// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_load_balancer_pool

import (
	"context"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/G-Core/terraform-provider-gcore/internal/planmodifiers"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ resource.ResourceWithConfigValidators = (*CloudLoadBalancerPoolResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Load balancer pools group backend instances with a load balancing algorithm and health monitoring configuration.",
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
			"listener_id": schema.StringAttribute{
				Description: "Listener ID",
				Computed:    true, // read back from listeners[]; see backfillParentIDs
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					// NOT UseStateForUnknown: a null state plus a coincident change must
					// plan unknown, not null, because the apply-time back-fill resolves it.
					stringplanmodifier.UseNonNullStateForUnknown(),
					// Shared pools list several default listeners; the API does not
					// mark L7-only entries, so every listed listener stays in place.
					planmodifiers.StringRequiresReplaceUnlessMemberOf("listeners", "id"),
				},
			},
			"load_balancer_id": schema.StringAttribute{
				Description: "Loadbalancer ID",
				Computed:    true, // read back from loadbalancers[]; see backfillParentIDs
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseNonNullStateForUnknown(),
					planmodifiers.StringRequiresReplaceUnlessMemberOf("loadbalancers", "id"),
				},
			},
			"lb_algorithm": schema.StringAttribute{
				Description: "Load balancer algorithm\nAvailable values: \"LEAST_CONNECTIONS\", \"ROUND_ROBIN\", \"SOURCE_IP\".",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"LEAST_CONNECTIONS",
						"ROUND_ROBIN",
						"SOURCE_IP",
					),
				},
			},
			"name": schema.StringAttribute{
				Description: "Pool name",
				Required:    true,
			},
			"protocol": schema.StringAttribute{
				Description: "Protocol\nAvailable values: \"HTTP\", \"HTTPS\", \"PROXY\", \"PROXYV2\", \"TCP\", \"UDP\".",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"HTTP",
						"HTTPS",
						"PROXY",
						"PROXYV2",
						"TCP",
						"UDP",
					),
				},
			},
			"ca_secret_id": schema.StringAttribute{
				Description: "Secret ID of CA certificate bundle",
				Optional:    true,
			},
			"crl_secret_id": schema.StringAttribute{
				Description: "Secret ID of CA revocation list file",
				Optional:    true,
			},
			"secret_id": schema.StringAttribute{
				Description: "Secret ID for TLS client authentication to the member servers",
				Optional:    true,
			},
			"timeout_member_connect": schema.Int64Attribute{
				Description: "Backend member connection timeout in milliseconds",
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.Between(0, 86400000),
				},
			},
			"timeout_member_data": schema.Int64Attribute{
				Description: "Backend member inactivity timeout in milliseconds",
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.Between(0, 86400000),
				},
			},
			"session_persistence": schema.SingleNestedAttribute{
				Description: "Session persistence details",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"type": schema.StringAttribute{
						Description: "Session persistence type\nAvailable values: \"APP_COOKIE\", \"HTTP_COOKIE\", \"SOURCE_IP\".",
						Required:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"APP_COOKIE",
								"HTTP_COOKIE",
								"SOURCE_IP",
							),
						},
					},
					"cookie_name": schema.StringAttribute{
						Description: "Cookie name. Required for the `APP_COOKIE` type. Not allowed for other types.",
						Optional:    true,
					},
					"persistence_granularity": schema.StringAttribute{
						Description: "Subnet mask if `source_ip` is used. For UDP ports only",
						Optional:    true,
					},
					"persistence_timeout": schema.Int64Attribute{
						Description: "Session persistence timeout. For UDP ports only",
						Optional:    true,
					},
				},
			},
			"admin_state_up": schema.BoolAttribute{
				Description: "Administrative state of the resource. When set to true, the resource is enabled and operational. When set to false, the resource is disabled and will not process traffic. Defaults to true.",
				Computed:    true,
				Optional:    true,
			},
			"creator_task_id": schema.StringAttribute{
				Description: "Task that created this entity",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"operating_status": schema.StringAttribute{
				Description: "Pool operating status\nAvailable values: \"DEGRADED\", \"DRAINING\", \"ERROR\", \"NO_MONITOR\", \"OFFLINE\", \"ONLINE\".",
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"DEGRADED",
						"DRAINING",
						"ERROR",
						"NO_MONITOR",
						"OFFLINE",
						"ONLINE",
					),
				},
			},
			"provisioning_status": schema.StringAttribute{
				Description: "Pool lifecycle status\nAvailable values: \"ACTIVE\", \"DELETED\", \"ERROR\", \"PENDING_CREATE\", \"PENDING_DELETE\", \"PENDING_UPDATE\".",
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"ACTIVE",
						"DELETED",
						"ERROR",
						"PENDING_CREATE",
						"PENDING_DELETE",
						"PENDING_UPDATE",
					),
				},
			},
			"listeners": schema.ListNestedAttribute{
				Description: "Listeners IDs",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectListType[CloudLoadBalancerPoolListenersModel](ctx),
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "Resource ID",
							Computed:    true,
						},
					},
				},
			},
			"loadbalancers": schema.ListNestedAttribute{
				Description: "Load balancers IDs",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectListType[CloudLoadBalancerPoolLoadbalancersModel](ctx),
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "Resource ID",
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

func (r *CloudLoadBalancerPoolResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *CloudLoadBalancerPoolResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
