// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_file_share

import (
	"context"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ datasource.DataSourceWithConfigValidators = (*CloudFileSharesDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "File shares provide NFS-based shared storage that can be mounted by virtual machines and Kubernetes clusters for persistent data.",
		Attributes: map[string]schema.Attribute{
			"project_id": schema.Int64Attribute{
				Description: "Project ID",
				Required:    true,
			},
			"region_id": schema.Int64Attribute{
				Description: "Region ID",
				Required:    true,
			},
			"name": schema.StringAttribute{
				Description: "File share name. Uses partial match.",
				Optional:    true,
			},
			"type_name": schema.StringAttribute{
				Description: "File share type name\nAvailable values: \"ddn\", \"standard\", \"vast\".",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"ddn",
						"standard",
						"vast",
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
				CustomType:  customfield.NewNestedObjectListType[CloudFileSharesItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "File share ID",
							Computed:    true,
						},
						"connection_point": schema.StringAttribute{
							Description: "Connection point. Can be null during File share creation",
							Computed:    true,
						},
						"created_at": schema.StringAttribute{
							Description: "Datetime when the file share was created",
							Computed:    true,
						},
						"creator_task_id": schema.StringAttribute{
							Description: "Task that created this entity",
							Computed:    true,
						},
						"name": schema.StringAttribute{
							Description: "File share name",
							Computed:    true,
						},
						"network": schema.SingleNestedAttribute{
							Description: "Network and subnet of the file share.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[CloudFileSharesNetworkDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"network_id": schema.StringAttribute{
									Description: "Network ID.",
									Computed:    true,
								},
								"network_name": schema.StringAttribute{
									Description: "Network name.",
									Computed:    true,
								},
								"subnet_id": schema.StringAttribute{
									Description: "ID of the subnet that the file share uses.",
									Computed:    true,
								},
								"subnet_name": schema.StringAttribute{
									Description: "Subnet name.",
									Computed:    true,
								},
							},
						},
						"network_id": schema.StringAttribute{
							Description:        "Deprecated. Use `network.network_id` instead. Network ID.",
							Computed:           true,
							DeprecationMessage: "This attribute is deprecated.",
						},
						"network_name": schema.StringAttribute{
							Description:        "Deprecated. Use `network.network_name` instead. Network name.",
							Computed:           true,
							DeprecationMessage: "This attribute is deprecated.",
						},
						"project_id": schema.Int64Attribute{
							Description: "Project ID",
							Computed:    true,
						},
						"protocol": schema.StringAttribute{
							Description: "File share protocol",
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
						"share_network_name": schema.StringAttribute{
							Description: "Share network name. May be null if the file share was created with volume type VAST",
							Computed:    true,
						},
						"share_settings": schema.SingleNestedAttribute{
							Description: "Share settings specific to the file share type",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[CloudFileSharesShareSettingsDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"type_name": schema.StringAttribute{
									Description: "Standard file share type\nAvailable values: \"standard\", \"ddn\", \"vast\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive(
											"standard",
											"ddn",
											"vast",
										),
									},
								},
								"gid": schema.Int64Attribute{
									Description: "Group ID being owner of the share. The value is null if the share has no group owner.",
									Computed:    true,
								},
								"projid": schema.Int64Attribute{
									Description: "Exascaler project ID. The value is null if the share has no project ID.",
									Computed:    true,
								},
								"uid": schema.Int64Attribute{
									Description: "User ID being owner of the share. The value is null if the share has no user owner.",
									Computed:    true,
								},
								"allowed_characters": schema.StringAttribute{
									Description: "Allowed characters of the file share. The value is null if the share does not set them.\nAvailable values: \"LCD\", \"NPL\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive("LCD", "NPL"),
									},
								},
								"path_length": schema.StringAttribute{
									Description: "Path length rule of the file share. The value is null if the share does not set a path length rule.\nAvailable values: \"LCD\", \"NPL\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive("LCD", "NPL"),
									},
								},
								"quota": schema.SingleNestedAttribute{
									Description: "User and group quotas of the file share. The value is `null` if quotas are disabled or if the quotas are not available.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[CloudFileSharesShareSettingsQuotaDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"default_group_quota": schema.SingleNestedAttribute{
											Description: "Quota for each group without an override. The value is `null` if there is no default.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[CloudFileSharesShareSettingsQuotaDefaultGroupQuotaDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"grace_period": schema.StringAttribute{
													Description: "Time after the usage goes above `soft_limit`, in the `D HH:MM:SS` format.",
													Computed:    true,
												},
												"hard_limit": schema.Int64Attribute{
													Description: "Maximum capacity in bytes. Write operations fail when the usage reaches this limit.",
													Computed:    true,
												},
												"soft_limit": schema.Int64Attribute{
													Description: "Capacity in bytes that starts the grace period.",
													Computed:    true,
												},
											},
										},
										"default_user_quota": schema.SingleNestedAttribute{
											Description: "Quota for each user without an override. The value is `null` if there is no default.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[CloudFileSharesShareSettingsQuotaDefaultUserQuotaDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"grace_period": schema.StringAttribute{
													Description: "Time after the usage goes above `soft_limit`, in the `D HH:MM:SS` format.",
													Computed:    true,
												},
												"hard_limit": schema.Int64Attribute{
													Description: "Maximum capacity in bytes. Write operations fail when the usage reaches this limit.",
													Computed:    true,
												},
												"soft_limit": schema.Int64Attribute{
													Description: "Capacity in bytes that starts the grace period.",
													Computed:    true,
												},
											},
										},
										"overrides": schema.ListNestedAttribute{
											Description: "Quotas for specified users and groups.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectListType[CloudFileSharesShareSettingsQuotaOverridesDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"grace_period": schema.StringAttribute{
														Description: "Time after the usage goes above `soft_limit`, in the `D HH:MM:SS` format.",
														Computed:    true,
													},
													"hard_limit": schema.Int64Attribute{
														Description: "Maximum capacity in bytes. Write operations fail when the usage reaches this limit.",
														Computed:    true,
													},
													"identifier": schema.Int64Attribute{
														Description: "Numeric user ID or group ID.",
														Computed:    true,
													},
													"identifier_type": schema.StringAttribute{
														Description: "Type of `identifier`. The value `uid` is for a user and `gid` is for a group.\nAvailable values: \"gid\", \"uid\".",
														Computed:    true,
														Validators: []validator.String{
															stringvalidator.OneOfCaseInsensitive("gid", "uid"),
														},
													},
													"soft_limit": schema.Int64Attribute{
														Description: "Capacity in bytes that starts the grace period.",
														Computed:    true,
													},
													"state": schema.StringAttribute{
														Description: "Usage state of the quota. `OK` means that the usage is below the limits. `SOFT_EXCEEDED`, `INODE_SOFT_EXCEEDED` and `SOFT_BOTH_EXCEEDED` mean that the capacity, the number of files or both are above the soft limit. `GRACE_EXPIRED` means that the grace period is over and write operations fail. `HARD_EXCEEDED`, `INODE_HARD_EXCEEDED` and `HARD_BOTH_EXCEEDED` mean that the capacity, the number of files or both are at the hard limit and write operations fail. `FAILED` means that the system cannot get the state. `UNKNOWN` means that the state is not available.\nAvailable values: \"FAILED\", \"GRACE_EXPIRED\", \"HARD_BOTH_EXCEEDED\", \"HARD_EXCEEDED\", \"INODE_HARD_EXCEEDED\", \"INODE_SOFT_EXCEEDED\", \"OK\", \"SOFT_BOTH_EXCEEDED\", \"SOFT_EXCEEDED\", \"UNKNOWN\".",
														Computed:    true,
														Validators: []validator.String{
															stringvalidator.OneOfCaseInsensitive(
																"FAILED",
																"GRACE_EXPIRED",
																"HARD_BOTH_EXCEEDED",
																"HARD_EXCEEDED",
																"INODE_HARD_EXCEEDED",
																"INODE_SOFT_EXCEEDED",
																"OK",
																"SOFT_BOTH_EXCEEDED",
																"SOFT_EXCEEDED",
																"UNKNOWN",
															),
														},
													},
												},
											},
										},
									},
								},
								"root_squash": schema.BoolAttribute{
									Description: "Enables or disables root squash for NFS clients.\n  - If `true`, root squash is enabled: the root user is mapped to nobody for all file and folder management operations on the export.\n  - If `false`, root squash is disabled: the NFS client `root` user retains root privileges.",
									Computed:    true,
								},
								"trash_access": schema.BoolAttribute{
									Description: "Shows whether clients within the share's access range can move files and folders to the hidden `.vast_trash` folder for asynchronous deletion.",
									Computed:    true,
								},
							},
						},
						"size": schema.Int64Attribute{
							Description: "File share size in GiB",
							Computed:    true,
							Validators: []validator.Int64{
								int64validator.AtLeast(1),
							},
						},
						"status": schema.StringAttribute{
							Description: "File share status\nAvailable values: \"available\", \"awaiting_transfer\", \"backup_creating\", \"backup_restoring\", \"backup_restoring_error\", \"creating\", \"creating_from_snapshot\", \"deleted\", \"deleting\", \"ensuring\", \"error\", \"error_deleting\", \"extending\", \"extending_error\", \"inactive\", \"manage_error\", \"manage_starting\", \"migrating\", \"migrating_to\", \"replication_change\", \"reverting\", \"reverting_error\", \"shrinking\", \"shrinking_error\", \"shrinking_possible_data_loss_error\", \"unmanage_error\", \"unmanage_starting\", \"unmanaged\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"available",
									"awaiting_transfer",
									"backup_creating",
									"backup_restoring",
									"backup_restoring_error",
									"creating",
									"creating_from_snapshot",
									"deleted",
									"deleting",
									"ensuring",
									"error",
									"error_deleting",
									"extending",
									"extending_error",
									"inactive",
									"manage_error",
									"manage_starting",
									"migrating",
									"migrating_to",
									"replication_change",
									"reverting",
									"reverting_error",
									"shrinking",
									"shrinking_error",
									"shrinking_possible_data_loss_error",
									"unmanage_error",
									"unmanage_starting",
									"unmanaged",
								),
							},
						},
						"subnet_id": schema.StringAttribute{
							Description:        "Deprecated. Use `network.subnet_id` instead. Subnet ID.",
							Computed:           true,
							DeprecationMessage: "This attribute is deprecated.",
						},
						"subnet_name": schema.StringAttribute{
							Description:        "Deprecated. Use `network.subnet_name` instead. Subnet name.",
							Computed:           true,
							DeprecationMessage: "This attribute is deprecated.",
						},
						"tags": schema.ListNestedAttribute{
							Description: "List of key-value tags associated with the resource. A tag is a key-value pair that can be associated with a resource, enabling efficient filtering and grouping for better organization and management. Some tags are read-only and cannot be modified by the user. Tags are also integrated with cost reports, allowing cost data to be filtered based on tag keys or values.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectListType[CloudFileSharesTagsDataSourceModel](ctx),
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"key": schema.StringAttribute{
										Description: "Tag key. Maximum 255 characters. Cannot contain spaces, tabs, newlines, empty string or '=' character. Cannot contain characters from U+0080 to U+00FF or above U+FFFF.",
										Computed:    true,
									},
									"read_only": schema.BoolAttribute{
										Description: "If true, the tag is read-only and cannot be modified by the user",
										Computed:    true,
									},
									"value": schema.StringAttribute{
										Description: "Tag value. Maximum 255 characters. Cannot contain spaces, tabs, newlines, empty string or '=' character. Cannot contain characters from U+0080 to U+00FF or above U+FFFF.",
										Computed:    true,
									},
								},
							},
						},
						"type_name": schema.StringAttribute{
							Description: "File share type name\nAvailable values: \"ddn\", \"standard\", \"vast\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"ddn",
									"standard",
									"vast",
								),
							},
						},
						"volume_type": schema.StringAttribute{
							Description:        "Deprecated. Use `type_name` instead. File share disk type\nAvailable values: \"ddn_share_type\", \"default_share_type\", \"vast_share_type\".",
							Computed:           true,
							DeprecationMessage: "This attribute is deprecated.",
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"ddn_share_type",
									"default_share_type",
									"vast_share_type",
								),
							},
						},
					},
				},
			},
		},
	}
}

func (d *CloudFileSharesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *CloudFileSharesDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
