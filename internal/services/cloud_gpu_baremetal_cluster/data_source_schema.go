// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_gpu_baremetal_cluster

import (
	"context"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*CloudGPUBaremetalClusterDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Cluster unique identifier",
				Computed:    true,
			},
			"cluster_id": schema.StringAttribute{
				Description: "Cluster unique identifier",
				Required:    true,
			},
			"project_id": schema.Int64Attribute{
				Description: "Project ID",
				Optional:    true,
			},
			"region_id": schema.Int64Attribute{
				Description: "Region ID",
				Optional:    true,
			},
			"created_at": schema.StringAttribute{
				Description: "Cluster creation date time",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"flavor": schema.StringAttribute{
				Description: "Cluster flavor name",
				Computed:    true,
			},
			"has_pending_changes": schema.BoolAttribute{
				Description: "True if any server in the cluster has pending (not yet applied) settings changes",
				Computed:    true,
			},
			"image_id": schema.StringAttribute{
				Description: "Image ID",
				Computed:    true,
			},
			"managed_by": schema.StringAttribute{
				Description: "User type managing the resource\nAvailable values: \"k8s\", \"user\".",
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("k8s", "user"),
				},
			},
			"name": schema.StringAttribute{
				Description: "Cluster name",
				Computed:    true,
			},
			"servers_count": schema.Int64Attribute{
				Description: "Cluster servers count",
				Computed:    true,
			},
			"status": schema.StringAttribute{
				Description: "Cluster status\nAvailable values: \"active\", \"creating\", \"degraded\", \"deleting\", \"error\", \"rebooting\", \"rebuilding\", \"resizing\", \"shutoff\".",
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"active",
						"creating",
						"degraded",
						"deleting",
						"error",
						"rebooting",
						"rebuilding",
						"resizing",
						"shutoff",
					),
				},
			},
			"updated_at": schema.StringAttribute{
				Description: "Cluster update date time. The value is null if the cluster was never updated.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"servers_ids": schema.ListAttribute{
				Description: "List of cluster nodes",
				Computed:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"servers_settings": schema.SingleNestedAttribute{
				Computed:   true,
				CustomType: customfield.NewNestedObjectType[CloudGPUBaremetalClusterServersSettingsDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"file_shares": schema.ListNestedAttribute{
						Description: "List of file shares mounted across the cluster.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectListType[CloudGPUBaremetalClusterServersSettingsFileSharesDataSourceModel](ctx),
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"id": schema.StringAttribute{
									Description: "Unique identifier of the file share in UUID format.",
									Computed:    true,
								},
								"mount_path": schema.StringAttribute{
									Description: "Absolute mount path inside the system where the file share will be mounted.",
									Computed:    true,
								},
							},
						},
					},
					"interfaces": schema.ListNestedAttribute{
						Computed:   true,
						CustomType: customfield.NewNestedObjectListType[CloudGPUBaremetalClusterServersSettingsInterfacesDataSourceModel](ctx),
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"ip_family": schema.StringAttribute{
									Description: "Which subnets should be selected: IPv4, IPv6, or use dual stack.\nAvailable values: \"dual\", \"ipv4\", \"ipv6\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive(
											"dual",
											"ipv4",
											"ipv6",
										),
									},
								},
								"name": schema.StringAttribute{
									Description: "Interface name",
									Computed:    true,
								},
								"port_security_enabled": schema.BoolAttribute{
									Description: "Shows the port security state of this interface. A `null` value means port security is on, with the default security group attached. A `true` or `false` value shows the state set at creation.",
									Computed:    true,
								},
								"security_groups": schema.ListNestedAttribute{
									Description: "Resolved security groups applied to this interface.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectListType[CloudGPUBaremetalClusterServersSettingsInterfacesSecurityGroupsDataSourceModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"id": schema.StringAttribute{
												Description: "Security group ID",
												Computed:    true,
											},
											"name": schema.StringAttribute{
												Description: "Security group name",
												Computed:    true,
											},
										},
									},
								},
								"type": schema.StringAttribute{
									Description: `Available values: "external", "subnet", "any_subnet".`,
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive(
											"external",
											"subnet",
											"any_subnet",
										),
									},
								},
								"floating_ip": schema.SingleNestedAttribute{
									Description: "Floating IP config for this subnet attachment",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[CloudGPUBaremetalClusterServersSettingsInterfacesFloatingIPDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"source": schema.StringAttribute{
											Description: `Available values: "new".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("new"),
											},
										},
									},
								},
								"network_id": schema.StringAttribute{
									Description: "Network ID the subnet belongs to. Port will be plugged in this network",
									Computed:    true,
								},
								"subnet_id": schema.StringAttribute{
									Description: "Port is assigned an IP address from this subnet",
									Computed:    true,
								},
								"ip_address": schema.StringAttribute{
									Description: "Fixed IP address",
									Computed:    true,
								},
							},
						},
					},
					"security_groups": schema.ListNestedAttribute{
						Description:        "Deprecated. Deduplicated union of security groups across all interfaces; the actual assignment may differ per interface. Use `interfaces[].security_groups` for the authoritative per-interface list.",
						Computed:           true,
						DeprecationMessage: "This attribute is deprecated.",
						CustomType:         customfield.NewNestedObjectListType[CloudGPUBaremetalClusterServersSettingsSecurityGroupsDataSourceModel](ctx),
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"id": schema.StringAttribute{
									Description: "Security group ID",
									Computed:    true,
								},
								"name": schema.StringAttribute{
									Description: "Security group name",
									Computed:    true,
								},
							},
						},
					},
					"ssh_key_name": schema.StringAttribute{
						Description: "SSH key name. The value is null if no key pair is set.",
						Computed:    true,
					},
					"user_data": schema.StringAttribute{
						Description: "Optional custom user data. The value is null if no user data was set.",
						Sensitive:   true,
						Computed:    true,
					},
					"username": schema.StringAttribute{
						Description: "Shows the username that `credentials.username` set at creation. The value is `null` when the cluster uses only `credentials.ssh_key_name`, or has no credentials.",
						Computed:    true,
					},
				},
			},
			"tags": schema.ListNestedAttribute{
				Description: "List of key-value tags associated with the resource. A tag is a key-value pair that can be associated with a resource, enabling efficient filtering and grouping for better organization and management. Some tags are read-only and cannot be modified by the user. Tags are also integrated with cost reports, allowing cost data to be filtered based on tag keys or values.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectListType[CloudGPUBaremetalClusterTagsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"key": schema.StringAttribute{
							Description: "Tag key. Maximum 255 characters. Cannot contain spaces, tabs, newlines, empty string or '=' character. Cannot contain characters from U+0080 to U+00FF.",
							Computed:    true,
						},
						"read_only": schema.BoolAttribute{
							Description: "If true, the tag is read-only and cannot be modified by the user",
							Computed:    true,
						},
						"value": schema.StringAttribute{
							Description: "Tag value. Maximum 255 characters. Cannot contain spaces, tabs, newlines, empty string or '=' character. Cannot contain characters from U+0080 to U+00FF.",
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

func (d *CloudGPUBaremetalClusterDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *CloudGPUBaremetalClusterDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
