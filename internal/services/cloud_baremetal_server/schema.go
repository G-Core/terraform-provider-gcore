// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_baremetal_server

import (
	"context"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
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

var _ resource.ResourceWithConfigValidators = (*CloudBaremetalServerResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Bare metal servers are dedicated physical machines that boot an OS image from a local disk and connect to networks through ports, in any region of the project.",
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
			"flavor_name": schema.StringAttribute{
				Description:   "Name of a bare metal flavor. The flavor sets the CPU, the memory, the disks and the network cards of the server. `GET /v1/projects/{project_id}/baremetal/flavors` lists the flavors.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"image_id": schema.StringAttribute{
				Description: "OS image to write to the server's local disk. A change rebuilds the server in place, which erases the local disk.",
				Required:    true,
			},
			"region_id": schema.Int64Attribute{
				Description:   "Region to provision the server in.",
				Required:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"password_wo": schema.StringAttribute{
				Description: "Password of the default user. No response returns it. A Windows image needs a password. For a Windows image, the create checks these rules: the password has a minimum of 6 characters, it contains no word 'admin', and it contains 3 of these character types: digits, lowercase letters, uppercase letters, other characters. For a Linux image, the password enables SSH login with a password. Send `password` or `user_data`, not both.",
				Optional:    true,
				Sensitive:   true,
				WriteOnly:   true,
			},
			"password_wo_version": schema.Int64Attribute{
				Description: "Version of the write-only password. Terraform does not store `password_wo`, so a new password alone plans no change. Increment this value to rebuild the server with the new password, which erases the local disk.",
				Optional:    true,
			},
			"ssh_key_id": schema.StringAttribute{
				Description:   "ID of the SSH key to add to the default user. A change rebuilds the server in place, which erases the local disk. Removing the value replaces the server.",
				Optional:      true,
				PlanModifiers: []planmodifier.String{replaceWhenRemoved()},
			},
			"user_data": schema.StringAttribute{
				Description:   "cloud-init user data (raw or base64). Windows: may be combined with password (password sets the Administrator account). Linux: mutually exclusive with password. A change rebuilds the server in place, which erases the local disk. Removing the value replaces the server.",
				Optional:      true,
				Sensitive:     true,
				PlanModifiers: []planmodifier.String{replaceWhenRemoved()},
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
						"port_group": schema.Int64Attribute{
							Description: "0-based bond/trunk group, dense across all interfaces. Omitted defaults to group 0. Must be omitted on DPU/SmartNIC flavors.",
							Computed:    true,
							Optional:    true,
							Validators: []validator.Int64{
								int64validator.Between(0, 3),
							},
						},
					},
				},
			},
			"name": schema.StringAttribute{
				Description: "Server name. Auto-generated if omitted.",
				Computed:    true,
				Optional:    true,
			},
			"tags": schema.MapAttribute{
				Description: "Key-value tags to associate with the resource. A tag is a key-value pair that can be associated with a resource, enabling efficient filtering and grouping for better organization and management. Both tag keys and values have a maximum length of 255 characters. Tag keys and values cannot contain characters from U+0080 to U+00FF. Some tags are read-only and cannot be modified by the user. Tags are also integrated with cost reports, allowing cost data to be filtered based on tag keys or values.",
				Computed:    true,
				Optional:    true,
				CustomType:  customfield.NewMapType[types.String](ctx),
				ElementType: types.StringType,
			},
			"created_at": schema.StringAttribute{
				Description: "Datetime when the server was created.",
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
				Description: "Datetime when the server was last updated.",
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
				Description: "Service managing this server, or null if customer-operated.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[CloudBaremetalServerManagedByModel](ctx),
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

func (r *CloudBaremetalServerResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *CloudBaremetalServerResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
