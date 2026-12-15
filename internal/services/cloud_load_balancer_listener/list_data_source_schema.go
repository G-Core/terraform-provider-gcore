// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_load_balancer_listener

import (
	"context"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*CloudLoadBalancerListenersDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Load balancer listeners handle incoming traffic on specified protocols and ports, forwarding requests to backend pools.",
		Attributes: map[string]schema.Attribute{
			"project_id": schema.Int64Attribute{
				Description: "Project ID",
				Required:    true,
			},
			"region_id": schema.Int64Attribute{
				Description: "Region ID",
				Required:    true,
			},
			"load_balancer_id": schema.StringAttribute{
				Description: "Load Balancer ID",
				Optional:    true,
			},
			"name": schema.StringAttribute{
				Description: "Filter by name",
				Optional:    true,
			},
			"show_stats": schema.BoolAttribute{
				Description: "Show stats",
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
				CustomType:  customfield.NewNestedObjectListType[CloudLoadBalancerListenersItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "Load balancer listener ID",
							Computed:    true,
						},
						"admin_state_up": schema.BoolAttribute{
							Description: "Administrative state of the resource. When set to true, the resource is enabled and operational. When set to false, the resource is disabled and will not process traffic. Defaults to true.",
							Computed:    true,
						},
						"allowed_cidrs": schema.ListAttribute{
							Description: "Network CIDRs from which service will be accessible",
							Computed:    true,
							CustomType:  customfield.NewListType[types.String](ctx),
							ElementType: types.StringType,
						},
						"connection_limit": schema.Int64Attribute{
							Description: "Limit of simultaneous connections",
							Computed:    true,
							Validators: []validator.Int64{
								int64validator.Between(-1, 1000000),
							},
						},
						"creator_task_id": schema.StringAttribute{
							Description: "Task that created this entity",
							Computed:    true,
						},
						"default_pool_id": schema.StringAttribute{
							Description: "ID of the default pool of the listener. The value is null if the listener has no default pool.",
							Computed:    true,
						},
						"insert_headers": schema.MapAttribute{
							Description: "Headers that the load balancer adds to the HTTP requests. The key is the header name. The value is `true` when the load balancer adds the header and `false` when it does not. Only for the HTTP and `TERMINATED_HTTPS` protocols.",
							Computed:    true,
							CustomType:  customfield.NewMapType[types.String](ctx),
							ElementType: types.StringType,
						},
						"insert_x_forwarded": schema.BoolAttribute{
							Description: "The value is true if the listener adds all three headers: X-Forwarded-For, X-Forwarded-Port and X-Forwarded-Proto. Only HTTP and `TERMINATED_HTTPS` listeners can add these headers.",
							Computed:    true,
						},
						"load_balancer_id": schema.StringAttribute{
							Description: "Load balancer ID",
							Computed:    true,
						},
						"name": schema.StringAttribute{
							Description: "Load balancer listener name",
							Computed:    true,
						},
						"operating_status": schema.StringAttribute{
							Description: "Listener operating status\nAvailable values: \"DEGRADED\", \"DRAINING\", \"ERROR\", \"NO_MONITOR\", \"OFFLINE\", \"ONLINE\".",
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
							Description: "Load balancer protocol\nAvailable values: \"HTTP\", \"HTTPS\", \"PROMETHEUS\", \"TCP\", \"TERMINATED_HTTPS\", \"UDP\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"HTTP",
									"HTTPS",
									"PROMETHEUS",
									"TCP",
									"TERMINATED_HTTPS",
									"UDP",
								),
							},
						},
						"protocol_port": schema.Int64Attribute{
							Description: "Protocol port",
							Computed:    true,
							Validators: []validator.Int64{
								int64validator.Between(1, 65535),
							},
						},
						"provisioning_status": schema.StringAttribute{
							Description: "Listener lifecycle status\nAvailable values: \"ACTIVE\", \"DELETED\", \"ERROR\", \"PENDING_CREATE\", \"PENDING_DELETE\", \"PENDING_UPDATE\".",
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
							Description: "ID of the secret where PKCS12 file is stored for `TERMINATED_HTTPS` or PROMETHEUS load balancer",
							Computed:    true,
						},
						"sni_secret_id": schema.ListAttribute{
							Description: "List of secret's ID containing PKCS12 format certificate/key bundles for `TERMINATED_HTTPS` or PROMETHEUS listeners",
							Computed:    true,
							CustomType:  customfield.NewListType[types.String](ctx),
							ElementType: types.StringType,
						},
						"stats": schema.SingleNestedAttribute{
							Description: "Statistics of the load balancer. It is available only in get functions by a flag.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[CloudLoadBalancerListenersStatsDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"active_connections": schema.Int64Attribute{
									Description: "Currently active connections",
									Computed:    true,
								},
								"bytes_in": schema.Int64Attribute{
									Description: "Total bytes received",
									Computed:    true,
								},
								"bytes_out": schema.Int64Attribute{
									Description: "Total bytes sent",
									Computed:    true,
								},
								"request_errors": schema.Int64Attribute{
									Description: "Total requests that were unable to be fulfilled",
									Computed:    true,
								},
								"total_connections": schema.Int64Attribute{
									Description: "Total connections handled",
									Computed:    true,
								},
							},
						},
						"task_id": schema.StringAttribute{
							Description: "The UUID of the active task that currently holds a lock on the resource. This lock prevents concurrent modifications to ensure consistency. If `null`, the resource is not locked.",
							Computed:    true,
						},
						"timeout_client_data": schema.Int64Attribute{
							Description: "Frontend client inactivity timeout in milliseconds",
							Computed:    true,
							Validators: []validator.Int64{
								int64validator.Between(0, 86400000),
							},
						},
						"timeout_member_connect": schema.Int64Attribute{
							Description:        "Backend member connection timeout in milliseconds",
							Computed:           true,
							DeprecationMessage: "This attribute is deprecated.",
							Validators: []validator.Int64{
								int64validator.Between(0, 86400000),
							},
						},
						"timeout_member_data": schema.Int64Attribute{
							Description:        "Backend member inactivity timeout in milliseconds",
							Computed:           true,
							DeprecationMessage: "This attribute is deprecated.",
							Validators: []validator.Int64{
								int64validator.Between(0, 86400000),
							},
						},
						"user_list": schema.ListNestedAttribute{
							Description: "Load balancer listener users list",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectListType[CloudLoadBalancerListenersUserListDataSourceModel](ctx),
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"encrypted_password": schema.StringAttribute{
										Description: "Password hash for HTTP basic authentication",
										Computed:    true,
									},
									"username": schema.StringAttribute{
										Description: "Username for HTTP basic authentication",
										Computed:    true,
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func (d *CloudLoadBalancerListenersDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *CloudLoadBalancerListenersDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
