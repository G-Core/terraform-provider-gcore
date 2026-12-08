// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_volume

import (
	"context"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/G-Core/terraform-provider-gcore/internal/planmodifiers"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*CloudVolumeResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Volumes are block storage devices that can be attached to instances as boot or data disks, with support for resizing and type changes.",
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
			"source": schema.StringAttribute{
				Description: "Volume source type\nAvailable values: \"image\", \"snapshot\", \"new-volume\".",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"image",
						"snapshot",
						"new-volume",
					),
				},
				PlanModifiers: []planmodifier.String{planmodifiers.StringRequiresReplaceUnlessAdopting(importAdoption.Key)},
			},
			"attachment_tag": schema.StringAttribute{
				Description:   "Block device attachment tag (not exposed in the user tags). Only used in conjunction with `instance_id_to_attach_to`",
				Optional:      true,
				PlanModifiers: []planmodifier.String{planmodifiers.StringRequiresReplaceUnlessAdopting(importAdoption.Key)},
			},
			"image_id": schema.StringAttribute{
				Description:   "Image ID",
				Optional:      true,
				PlanModifiers: []planmodifier.String{planmodifiers.StringRequiresReplaceUnlessAdopting(importAdoption.Key)},
			},
			"instance_id_to_attach_to": schema.StringAttribute{
				Description:   "`instance_id` to attach newly-created volume to",
				Optional:      true,
				PlanModifiers: []planmodifier.String{planmodifiers.StringRequiresReplaceUnlessAdopting(importAdoption.Key)},
			},
			"snapshot_id": schema.StringAttribute{
				Description:   "ID of the source snapshot used to create the volume. Required when `source` is `snapshot`.",
				Optional:      true,
				PlanModifiers: []planmodifier.String{planmodifiers.StringRequiresReplaceUnlessAdopting(importAdoption.Key)},
			},
			"type_name": schema.StringAttribute{
				Description: "Volume type. Defaults to `standard`. If not specified for source `snapshot`, volume type will be derived from the snapshot volume.\nAvailable values: \"cold\", \"ssd_hiiops\", \"ssd_local\", \"ssd_lowlatency\", \"standard\", \"ultra\".",
				Computed:    true, // read back as volume_type; see backfillTypeName
				Optional:    true,
				Validators: []validator.String{
					// Case-sensitive: the API reports lowercase, and a case-only
					// difference between config and state can never plan clean.
					stringvalidator.OneOf(
						"cold",
						"ssd_hiiops",
						"ssd_local",
						"ssd_lowlatency",
						"standard",
						"ultra",
					),
				},
				PlanModifiers: []planmodifier.String{
					// NOT UseStateForUnknown: a null rc.1 state under -refresh=false must
					// plan unknown, not null, because the apply-time back-fill resolves it.
					stringplanmodifier.UseNonNullStateForUnknown(),
					TypeNameReplaceUnlessRetypable(),
				},
			},
			"lifecycle_policy_ids": schema.ListAttribute{
				Description:   "List of lifecycle policy IDs (snapshot creation schedules) to associate with the volume",
				Optional:      true,
				ElementType:   types.Int64Type,
				PlanModifiers: []planmodifier.List{planmodifiers.ListRequiresReplaceIfNotNull()},
			},
			"size": schema.Int64Attribute{
				Description: "Volume size in GiB",
				Computed:    true,
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
				PlanModifiers: []planmodifier.Int64{RequireSizeUnlessDerived()},
			},
			"name": schema.StringAttribute{
				Description: "Volume name",
				Required:    true,
			},
			"tags": schema.MapAttribute{
				Description: "Key-value tags to associate with the resource. A tag is a key-value pair that can be associated with a resource, enabling efficient filtering and grouping for better organization and management. Both tag keys and values have a maximum length of 255 characters. Tag keys and values cannot contain characters from U+0080 to U+00FF or above U+FFFF. Some tags are read-only and cannot be modified by the user. Tags are also integrated with cost reports, allowing cost data to be filtered based on tag keys or values.",
				Computed:    true,
				Optional:    true,
				CustomType:  customfield.NewMapType[types.String](ctx),
				ElementType: types.StringType,
			},
			"bootable": schema.BoolAttribute{
				Description: "Indicates whether the volume is bootable.",
				Computed:    true,
			},
			"created_at": schema.StringAttribute{
				Description: "The date and time when the volume was created.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"creator_task_id": schema.StringAttribute{
				Description:   "The ID of the task that created this volume. The value is null if the volume was not created by a task.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"is_root_volume": schema.BoolAttribute{
				Description: "Indicates whether this is a root volume.",
				Computed:    true,
			},
			"region": schema.StringAttribute{
				Description: "The region where the volume is located.",
				Computed:    true,
			},
			"status": schema.StringAttribute{
				Description: "The current status of the volume.\nAvailable values: \"attaching\", \"available\", \"awaiting-transfer\", \"backing-up\", \"creating\", \"deleting\", \"detaching\", \"downloading\", \"error\", \"error_backing-up\", \"error_deleting\", \"error_extending\", \"error_restoring\", \"extending\", \"in-use\", \"maintenance\", \"reserved\", \"restoring-backup\", \"retyping\", \"reverting\", \"uploading\".",
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"attaching",
						"available",
						"awaiting-transfer",
						"backing-up",
						"creating",
						"deleting",
						"detaching",
						"downloading",
						"error",
						"error_backing-up",
						"error_deleting",
						"error_extending",
						"error_restoring",
						"extending",
						"in-use",
						"maintenance",
						"reserved",
						"restoring-backup",
						"retyping",
						"reverting",
						"uploading",
					),
				},
			},
			"updated_at": schema.StringAttribute{
				Description: "The date and time when the volume was last updated. The value is null if the volume never changed.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"volume_type": schema.StringAttribute{
				Description: "The type of volume storage.",
				Computed:    true,
			},
			"snapshot_ids": schema.ListAttribute{
				Description: "List of snapshot IDs associated with this volume. The value is null if the list did not load the snapshots.",
				Computed:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"volume_image_metadata": schema.MapAttribute{
				Description: "Image metadata for volumes created from an image. The value is null if the volume did not come from an image.",
				Computed:    true,
				CustomType:  customfield.NewMapType[types.String](ctx),
				ElementType: types.StringType,
			},
			"attachments": schema.ListNestedAttribute{
				Description: "List of attachments associated with the volume.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectListType[CloudVolumeAttachmentsModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"attached_at": schema.StringAttribute{
							Description: "The date and time when the attachment was created. The value is null if the volume service does not report it.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"attachment_id": schema.StringAttribute{
							Description: "The unique identifier of the attachment object.",
							Computed:    true,
						},
						"device": schema.StringAttribute{
							Description: "The block device name inside the guest instance. The value is null if the volume service does not report it.",
							Computed:    true,
						},
						"flavor_id": schema.StringAttribute{
							Description: "The flavor ID of the instance. The value is null if the attachment has no instance.",
							Computed:    true,
						},
						"instance_name": schema.StringAttribute{
							Description: "The name of the instance. The value is null if the server name is not known.",
							Computed:    true,
						},
						"server_id": schema.StringAttribute{
							Description: "The unique identifier of the instance. The value is null if the attachment has no instance.",
							Computed:    true,
						},
						"volume_id": schema.StringAttribute{
							Description: "The unique identifier of the attached volume.",
							Computed:    true,
						},
					},
				},
			},
			"limiter_stats": schema.SingleNestedAttribute{
				Description: "Schema representing the Quality of Service (QoS) parameters for a volume.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[CloudVolumeLimiterStatsModel](ctx),
				Attributes: map[string]schema.Attribute{
					"iops_base_limit": schema.Int64Attribute{
						Description: "The sustained IOPS (Input/Output Operations Per Second) limit.",
						Computed:    true,
					},
					"iops_burst_limit": schema.Int64Attribute{
						Description: "The burst IOPS limit.",
						Computed:    true,
					},
					"mbps_base_limit": schema.Int64Attribute{
						Description: "The sustained bandwidth limit in megabytes per second (MBps).",
						Computed:    true,
					},
					"mbps_burst_limit": schema.Int64Attribute{
						Description: "The burst bandwidth limit in megabytes per second (MBps).",
						Computed:    true,
					},
				},
			},
		},
	}
}

func (r *CloudVolumeResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *CloudVolumeResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
