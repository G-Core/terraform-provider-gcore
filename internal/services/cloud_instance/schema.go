// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_instance

import (
	"context"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*CloudInstanceResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Instances are cloud virtual machines that boot from a volume and connect to networks through ports, in any region of the project.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"project_id": schema.Int64Attribute{
				Description:   "Project ID.",
				Required:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"boot_volume_id": schema.StringAttribute{
				Description:   "Pre-created boot volume UUID.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"region_id": schema.Int64Attribute{
				Description:   "Region to provision the instance in.",
				Required:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"password_wo": schema.StringAttribute{
				Description:   "Password of the default user. No response returns it. A Windows image needs a password. For a Windows image, the create checks these rules: the password has a minimum of 6 characters, it contains no word 'admin', and it contains 3 of these character types: digits, lowercase letters, uppercase letters, other characters. For a Linux image, the password enables SSH login with a password. Send `password` or `user_data`, not both.",
				Optional:      true,
				Sensitive:     true,
				WriteOnly:     true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"password_wo_version": schema.Int64Attribute{
				Description: "Instance password write-only version. Used to trigger updates of the " +
					"write-only password field.",
				Optional:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"ssh_key_id": schema.StringAttribute{
				Description:   "ID of the SSH key to add to the default user.",
				Optional:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"user_data": schema.StringAttribute{
				Description:   "cloud-init user data, raw or base64. Up to 65535 bytes once decoded.",
				Optional:      true,
				Sensitive:     true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"flavor_name": schema.StringAttribute{
				Description: "Name of an instance flavor with no GPU. Use `GET /v1/projects/{project_id}/instances/flavors` to list them.",
				Required:    true,
			},
			"interfaces": schema.ListNestedAttribute{
				Description: "Pre-created ports to attach, in NIC/boot order.",
				Required:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"port_id": schema.StringAttribute{
							Description: "Existing port to attach. Array order is the NIC/boot order.",
							Required:    true,
						},
					},
				},
			},
			"placement_group_id": schema.StringAttribute{
				Description: "Pre-created placement group UUID for affinity/anti-affinity.",
				Optional:    true,
			},
			"name": schema.StringAttribute{
				Description: "Instance name. If you omit it, the name template of the account gives the name. Without a template, the name is generated. The account can forbid custom names. Then the name must be equal to the name that the template gives.",
				Computed:    true,
				Optional:    true,
			},
			"data_volume_ids": schema.ListAttribute{
				Description: "Pre-created data volume UUIDs to attach.",
				Computed:    true,
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"tags": schema.MapAttribute{
				Description: "Customer-owned key-value tags.",
				Computed:    true,
				Optional:    true,
				CustomType:  customfield.NewMapType[types.String](ctx),
				ElementType: types.StringType,
			},
			"created_at": schema.StringAttribute{
				Description: "Datetime when the instance was created.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"status": schema.StringAttribute{
				Description: "Canonical lifecycle status.\nAvailable values: \"active\", \"deleted\", \"deleting\", \"error\", \"provisioning\", \"rebooting\", \"rebuilding\", \"resizing\", \"stopped\", \"unknown\", \"updating\".",
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"active",
						"deleted",
						"deleting",
						"error",
						"provisioning",
						"rebooting",
						"rebuilding",
						"resizing",
						"stopped",
						"unknown",
						"updating",
					),
				},
			},
			"updated_at": schema.StringAttribute{
				Description: "Datetime when the instance was last updated.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"system_tags": schema.MapAttribute{
				Description: "Read-only key-value tags set by the platform.",
				Computed:    true,
				CustomType:  customfield.NewMapType[types.String](ctx),
				ElementType: types.StringType,
			},
			"managed_by": schema.SingleNestedAttribute{
				Description: "Service managing this instance, or null if customer-operated.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[CloudInstanceManagedByModel](ctx),
				Attributes: map[string]schema.Attribute{
					"resource_id": schema.StringAttribute{
						Description: "ID of the managing resource. Null when it is not known.",
						Computed:    true,
					},
					"resource_name": schema.StringAttribute{
						Description: "Name of the managing resource.",
						Computed:    true,
					},
					"type": schema.StringAttribute{
						Description: "Type of the managing service.\nAvailable values: \"k8s_cluster\".",
						Computed:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("k8s_cluster"),
						},
					},
				},
			},
		},
	}
}

func (r *CloudInstanceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *CloudInstanceResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
