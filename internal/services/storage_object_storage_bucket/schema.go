// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package storage_object_storage_bucket

import (
	"context"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*StorageObjectStorageBucketResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Buckets are containers within object storage that hold files (objects) and define their CORS, lifecycle, and access policy configuration.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "Name of the bucket to create",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown(), stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				Description:   "Name of the bucket to create",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown(), stringplanmodifier.RequiresReplace()},
			},
			"storage_id": schema.Int64Attribute{
				Required:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"cors": schema.SingleNestedAttribute{
				Description: "Not supported on S3 Fast storages: any CORS object returns 400, omit it or send null.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					// Computed+Optional with no Default, so the framework plans this
					// attribute as unknown whenever the cors block is present but
					// allowed_origins is omitted. The model field must therefore be
					// able to carry an unknown value; a plain *[]types.String cannot,
					// and Plan.Get fails before the request is ever sent. customfield.Set
					// is what every other computed_optional set in this provider uses.
					// UseStateForUnknown keeps the post-create plan empty by reusing the
					// prior value; on create the state is null, so the attribute stays
					// unknown, is omitted from the request body, and is resolved to null
					// when the response is decoded.
					"allowed_origins": schema.SetAttribute{
						Description: "Web domains allowed to make direct browser requests. Must not be empty. To remove CORS, delete the `cors` block. Not applicable to S3 Fast storages.",
						Optional:    true,
						Computed:    true,
						CustomType:  customfield.NewSetType[types.String](ctx),
						ElementType: types.StringType,
						PlanModifiers: []planmodifier.Set{
							setplanmodifier.UseStateForUnknown(),
						},
					},
				},
			},
			"storage_object_storage_bucket_lifecycle": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"expiration_days": schema.Int64Attribute{
						Description: "Days before objects are automatically deleted. Must be at least 1. To remove the rule, delete the `storage_object_storage_bucket_lifecycle` block.",
						Optional:    true,
					},
				},
			},
			"policy": schema.SingleNestedAttribute{
				Description: "Access policy for the bucket. Removing this block leaves the bucket's current access setting unchanged.",
				Computed:    true,
				Optional:    true,
				CustomType:  customfield.NewNestedObjectType[StorageObjectStorageBucketPolicyModel](ctx),
				// The policy only changes when it is configured, so an update to
				// any other attribute keeps the current value instead of planning
				// it as (known after apply).
				PlanModifiers: []planmodifier.Object{objectplanmodifier.UseStateForUnknown()},
				Attributes: map[string]schema.Attribute{
					"is_public": schema.BoolAttribute{
						Description:   "Set to true to allow unauthenticated object downloads, false to require valid S3 credentials.\nOmit to leave the current policy unchanged.",
						Optional:      true,
						Computed:      true,
						PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
					},
				},
			},
		},
	}
}

func (r *StorageObjectStorageBucketResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *StorageObjectStorageBucketResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
