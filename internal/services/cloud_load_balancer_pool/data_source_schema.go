// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_load_balancer_pool

import (
	"context"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ datasource.DataSourceWithConfigValidators = (*CloudLoadBalancerPoolDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Load balancer pools group backend instances with a load balancing algorithm and health monitoring configuration.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Pool ID",
				Computed:    true,
			},
			"pool_id": schema.StringAttribute{
				Description: "Pool ID",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"project_id": schema.Int64Attribute{
				Description: "Project ID",
				Required:    true,
			},
			"region_id": schema.Int64Attribute{
				Description: "Region ID",
				Required:    true,
			},
			"admin_state_up": schema.BoolAttribute{
				Description: "Administrative state of the resource. When set to true, the resource is enabled and operational. When set to false, the resource is disabled and will not process traffic. Defaults to true.",
				Computed:    true,
			},
			"ca_secret_id": schema.StringAttribute{
				Description: "Secret ID of CA certificate bundle",
				Computed:    true,
			},
			"creator_task_id": schema.StringAttribute{
				Description: "Task that created this entity",
				Computed:    true,
			},
			"crl_secret_id": schema.StringAttribute{
				Description: "Secret ID of CA revocation list file",
				Computed:    true,
			},
			"lb_algorithm": schema.StringAttribute{
				Description: "Load balancer algorithm\nAvailable values: \"LEAST_CONNECTIONS\", \"ROUND_ROBIN\", \"SOURCE_IP\".",
				Computed:    true,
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
				Computed:    true,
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
			"protocol": schema.StringAttribute{
				Description: "Protocol\nAvailable values: \"HTTP\", \"HTTPS\", \"PROXY\", \"PROXYV2\", \"TCP\", \"UDP\".",
				Computed:    true,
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
			"secret_id": schema.StringAttribute{
				Description: "Secret ID for TLS client authentication to the member servers",
				Computed:    true,
			},
			"task_id": schema.StringAttribute{
				Description: "The UUID of the active task that currently holds a lock on the resource. This lock prevents concurrent modifications to ensure consistency. If `null`, the resource is not locked.",
				Computed:    true,
			},
			"timeout_client_data": schema.Int64Attribute{
				Description:        "Frontend client inactivity timeout in milliseconds",
				Computed:           true,
				DeprecationMessage: "This attribute is deprecated.",
				Validators: []validator.Int64{
					int64validator.Between(0, 86400000),
				},
			},
			"timeout_member_connect": schema.Int64Attribute{
				Description: "Backend member connection timeout in milliseconds",
				Computed:    true,
				Validators: []validator.Int64{
					int64validator.Between(0, 86400000),
				},
			},
			"timeout_member_data": schema.Int64Attribute{
				Description: "Backend member inactivity timeout in milliseconds",
				Computed:    true,
				Validators: []validator.Int64{
					int64validator.Between(0, 86400000),
				},
			},
			"listeners": schema.ListNestedAttribute{
				Description: "Listeners IDs",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectListType[CloudLoadBalancerPoolListenersDataSourceModel](ctx),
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
				CustomType:  customfield.NewNestedObjectListType[CloudLoadBalancerPoolLoadbalancersDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "Resource ID",
							Computed:    true,
						},
					},
				},
			},
			"session_persistence": schema.SingleNestedAttribute{
				Description: "Session persistence parameters",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[CloudLoadBalancerPoolSessionPersistenceDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"cookie_name": schema.StringAttribute{
						Description: "Cookie name. Set for the `APP_COOKIE` type. Null otherwise.",
						Computed:    true,
					},
					"persistence_granularity": schema.StringAttribute{
						Description: "Subnet mask if `source_ip` is used. For UDP ports only, null otherwise.",
						Computed:    true,
					},
					"persistence_timeout": schema.Int64Attribute{
						Description: "Session persistence timeout. For UDP ports only, null otherwise.",
						Computed:    true,
					},
					"type": schema.StringAttribute{
						Description: "Session persistence type\nAvailable values: \"APP_COOKIE\", \"HTTP_COOKIE\", \"SOURCE_IP\".",
						Computed:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"APP_COOKIE",
								"HTTP_COOKIE",
								"SOURCE_IP",
							),
						},
					},
				},
			},
			"find_one_by": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"listener_id": schema.StringAttribute{
						Description: "Listener ID",
						Optional:    true,
					},
					"load_balancer_id": schema.StringAttribute{
						Description: "Load Balancer ID",
						Optional:    true,
					},
					"name": schema.StringAttribute{
						Description: "Filter by name",
						Optional:    true,
					},
				},
			},
		},
	}
}

func (d *CloudLoadBalancerPoolDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *CloudLoadBalancerPoolDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(path.MatchRoot("pool_id"), path.MatchRoot("find_one_by")),
	}
}
