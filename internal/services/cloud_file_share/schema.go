// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_file_share

import (
	"context"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*CloudFileShareResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "File shares provide NFS-based shared storage that can be mounted by virtual machines and Kubernetes clusters for persistent data.",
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
				Description:   "Region ID",
				Required:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"protocol": schema.StringAttribute{
				Description: "File share protocol\nAvailable values: \"NFS\", \"LUSTRE\".",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("NFS", "LUSTRE"),
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"size": schema.Int64Attribute{
				Description: "File share size in GiB",
				Required:    true,
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"type_name": schema.StringAttribute{
				Description: "Standard file share type\nAvailable values: \"standard\", \"ddn\", \"vast\".",
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"standard",
						"ddn",
						"vast",
					),
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplaceIfConfigured()},
			},
			"volume_type": schema.StringAttribute{
				Description:        "Deprecated. Use `type_name` instead.\nAvailable values: \"default_share_type\", \"ddn_share_type\", \"vast_share_type\".",
				Computed:           true,
				Optional:           true,
				DeprecationMessage: "This attribute is deprecated.",
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"default_share_type",
						"ddn_share_type",
						"vast_share_type",
					),
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplaceIfConfigured()},
			},
			"access": schema.ListNestedAttribute{
				Description: "Access Rules",
				Computed:    true,
				Optional:    true,
				CustomType:  customfield.NewNestedObjectListType[CloudFileShareAccessModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"access_mode": schema.StringAttribute{
							Description: "Access mode\nAvailable values: \"ro\", \"rw\".",
							Required:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive("ro", "rw"),
							},
						},
						"ip_address": schema.StringAttribute{
							Description: "Source IP or network",
							Required:    true,
						},
					},
				},
				PlanModifiers: []planmodifier.List{listplanmodifier.RequiresReplaceIfConfigured()},
			},
			"network": schema.SingleNestedAttribute{
				Description: "File share network configuration",
				Computed:    true,
				Optional:    true,
				CustomType:  customfield.NewNestedObjectType[CloudFileShareNetworkModel](ctx),
				Attributes: map[string]schema.Attribute{
					"network_id": schema.StringAttribute{
						Description: "Network ID.",
						Computed:    true,
						Optional:    true,
					},
					"subnet_id": schema.StringAttribute{
						Description: "Subnetwork ID. If the subnet is not selected, it will be selected automatically.",
						Computed:    true,
						Optional:    true,
					},
				},
				PlanModifiers: []planmodifier.Object{objectplanmodifier.RequiresReplaceIfConfigured()},
			},
			"name": schema.StringAttribute{
				Description: "File share name",
				Required:    true,
			},
			"tags": schema.MapAttribute{
				Description: "Key-value tags to associate with the resource. A tag is a key-value pair that can be associated with a resource, enabling efficient filtering and grouping for better organization and management. Both tag keys and values have a maximum length of 255 characters. Tag keys and values cannot contain characters from U+0080 to U+00FF or above U+FFFF. Some tags are read-only and cannot be modified by the user. Tags are also integrated with cost reports, allowing cost data to be filtered based on tag keys or values.",
				Computed:    true,
				Optional:    true,
				CustomType:  customfield.NewMapType[types.String](ctx),
				ElementType: types.StringType,
			},
			"share_settings": schema.SingleNestedAttribute{
				Description: "Configuration settings for the share",
				Computed:    true,
				Optional:    true,
				CustomType:  customfield.NewNestedObjectType[CloudFileShareShareSettingsModel](ctx),
				Attributes: map[string]schema.Attribute{
					"gid": schema.Int64Attribute{
						Description: "When set created file share will be owned by user with given GID",
						Computed:    true,
						Optional:    true,
						Validators: []validator.Int64{
							int64validator.Between(0, 2147483647),
						},
					},
					"uid": schema.Int64Attribute{
						Description: "When set created file share will be owned by group with given UID",
						Computed:    true,
						Optional:    true,
						Validators: []validator.Int64{
							int64validator.Between(0, 2147483647),
						},
					},
					"allowed_characters": schema.StringAttribute{
						Description: "Determines which characters are allowed in file names. Choose between:\n  - Lowest Common Denominator (LCD), allows only characters allowed by all VAST Cluster-supported protocols\n  - Native Protocol Limit (NPL), imposes no limitation beyond that of the client protocol.\nAvailable values: \"LCD\", \"NPL\".",
						Computed:    true,
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("LCD", "NPL"),
						},
						Default: stringdefault.StaticString("LCD"),
					},
					"path_length": schema.StringAttribute{
						Description: "Affects the maximum limit of file path component name length. Choose between:\n  - Lowest Common Denominator (LCD), imposes the lowest common denominator file length limit of all VAST Cluster-supported protocols. With this option, the limitation on the length of a single component of the path is 255 characters\n  - Native Protocol Limit (NPL), imposes no limitation beyond that of the client protocol.\nAvailable values: \"LCD\", \"NPL\".",
						Computed:    true,
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("LCD", "NPL"),
						},
						Default: stringdefault.StaticString("LCD"),
					},
					"quota": schema.SingleNestedAttribute{
						Description: "Default user and group quotas. Use the update request to add quotas for specified users and groups after they write to the file share.",
						Computed:    true,
						Optional:    true,
						CustomType:  customfield.NewNestedObjectType[CloudFileShareShareSettingsQuotaModel](ctx),
						Attributes: map[string]schema.Attribute{
							"default_group_quota": schema.SingleNestedAttribute{
								Description: "Quota for each group without an override.",
								Optional:    true,
								Attributes: map[string]schema.Attribute{
									"hard_limit": schema.Int64Attribute{
										Description: "Maximum capacity in bytes. Write operations fail when the usage reaches this limit. It must not be more than the file share size.",
										Required:    true,
										Validators: []validator.Int64{
											int64validator.AtLeast(1),
										},
									},
									"grace_period": schema.StringAttribute{
										Description: "Time after the usage goes above `soft_limit`, in the `D HH:MM:SS` format. The maximum is 365 days. You must also specify `soft_limit`.",
										Optional:    true,
									},
									"soft_limit": schema.Int64Attribute{
										Description: "Capacity in bytes that starts the grace period. Write operations fail when the grace period ends and the usage is still above this limit. It must not be more than `hard_limit`.",
										Optional:    true,
										Validators: []validator.Int64{
											int64validator.AtLeast(1),
										},
									},
								},
							},
							"default_user_quota": schema.SingleNestedAttribute{
								Description: "Quota for each user without an override.",
								Optional:    true,
								Attributes: map[string]schema.Attribute{
									"hard_limit": schema.Int64Attribute{
										Description: "Maximum capacity in bytes. Write operations fail when the usage reaches this limit. It must not be more than the file share size.",
										Required:    true,
										Validators: []validator.Int64{
											int64validator.AtLeast(1),
										},
									},
									"grace_period": schema.StringAttribute{
										Description: "Time after the usage goes above `soft_limit`, in the `D HH:MM:SS` format. The maximum is 365 days. You must also specify `soft_limit`.",
										Optional:    true,
									},
									"soft_limit": schema.Int64Attribute{
										Description: "Capacity in bytes that starts the grace period. Write operations fail when the grace period ends and the usage is still above this limit. It must not be more than `hard_limit`.",
										Optional:    true,
										Validators: []validator.Int64{
											int64validator.AtLeast(1),
										},
									},
								},
							},
						},
					},
					"root_squash": schema.BoolAttribute{
						Description: "Enables or disables root squash for NFS clients.\n  - If `true`, root squash is enabled: the root user is mapped to nobody for all file and folder management operations on the export.\n  - If `false`, root squash is disabled: the NFS client `root` user retains root privileges. Use this option if you trust the root user not to perform operations that will corrupt data.",
						Computed:    true,
						Optional:    true,
						Default:     booldefault.StaticBool(true),
					},
					"trash_access": schema.BoolAttribute{
						Description: "Enables or disables access to the hidden `.vast_trash` folder of the share.\n  - If `false`, the folder is not accessible.\n  - If `true`, clients within the share's access range can move files and folders to `.vast_trash` for asynchronous deletion, which is much faster than deleting large directory trees in place.\n\nRequires `root_squash` to be disabled, because VAST ignores trash folder access for hosts that are under root squash.",
						Computed:    true,
						Optional:    true,
						Default:     booldefault.StaticBool(false),
					},
				},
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
			"region": schema.StringAttribute{
				Description: "Region name",
				Computed:    true,
			},
			"share_network_name": schema.StringAttribute{
				Description: "Share network name. May be null if the file share was created with volume type VAST",
				Computed:    true,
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
		},
	}
}

func (r *CloudFileShareResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *CloudFileShareResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
