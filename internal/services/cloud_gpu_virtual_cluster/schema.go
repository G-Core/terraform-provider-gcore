// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_gpu_virtual_cluster

import (
	"context"
	"regexp"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/G-Core/terraform-provider-gcore/internal/customvalidator"
	"github.com/G-Core/terraform-provider-gcore/internal/planmodifiers"
	"github.com/G-Core/terraform-provider-gcore/internal/userdata"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*CloudGPUVirtualClusterResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "GPU virtual clusters provide managed virtual GPU servers with auto-scaling for parallel computation workloads.",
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
			"flavor": schema.StringAttribute{
				Description:   "Cluster flavor ID",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"servers_count": schema.Int64Attribute{
				Description: "Number of servers in the cluster",
				Required:    true,
			},
			"name": schema.StringAttribute{
				Description: "Cluster name",
				Required:    true,
			},
			"servers_settings": schema.SingleNestedAttribute{
				Description: "Configuration settings for the servers in the cluster",
				Required:    true,
				Attributes: map[string]schema.Attribute{
					"interfaces": schema.ListNestedAttribute{
						Description: "Subnet IPs and floating IPs",
						Required:    true,
						Validators: []validator.List{
							customvalidator.GPUClusterInterfaceVariantValidator{},
						},
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"type": schema.StringAttribute{
									Description: `Available values: "external", "subnet", "any_subnet".`,
									Required:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive(
											"external",
											"subnet",
											"any_subnet",
										),
									},
								},
								"ip_family": schema.StringAttribute{
									Description: "Which subnets should be selected: IPv4, IPv6, or use dual stack.\nOnly applies when `type` is \"external\" or \"any_subnet\". Must not be set when `type` is \"subnet\", where the IP family is determined by the referenced subnet.\nAvailable values: \"dual\", \"ipv4\", \"ipv6\".",
									Computed:    true,
									Optional:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive(
											"dual",
											"ipv4",
											"ipv6",
										),
									},
									// The API does not return ip_family for "subnet" interfaces, so state
									// is null there. The built-in UseStateForUnknown bails out on a null
									// state, leaving the plan permanently unknown; this preserves null.
									PlanModifiers: []planmodifier.String{planmodifiers.StringUseStateForUnknownInclNull()},
								},
								"name": schema.StringAttribute{
									Description: "Interface name",
									Computed:    true,
									// The API never honours a requested name (external interfaces get the
									// external network's name), so the attribute is read-only. Keep the state
									// value across plans: the servers_settings replace modifier fires on any
									// unknown inside the object.
									PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
								},
								"port_security_enabled": schema.BoolAttribute{
									Description: "Controls port security for this interface. When omitted, the default applies (port security enabled, default security group attached). When false, the port is created with port security off and no security group attached; `security_groups` must not be set in that case. Not allowed for interfaces on a public network, nor for bare metal servers without a DPU (their ports cannot enforce port security). `false` is also not allowed on a network of another project that other clients share.",
									Optional:    true,
								},
								"security_groups": schema.ListNestedAttribute{
									Description:   "Security group UUIDs applied to this interface. If omitted (or empty), the top-level `security_groups` value applies; if both are omitted, the project's default security group is applied.",
									Computed:      true,
									Optional:      true,
									CustomType:    customfield.NewNestedObjectListType[CloudGPUVirtualClusterServersSettingsInterfacesSecurityGroupsModel](ctx),
									PlanModifiers: []planmodifier.List{listplanmodifier.UseStateForUnknown()},
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"id": schema.StringAttribute{
												Description: "Resource ID",
												Required:    true,
											},
										},
									},
								},
								"network_id": schema.StringAttribute{
									Description: "Network ID the subnet belongs to. Port will be plugged in this network. Required when `type` is \"subnet\" or \"any_subnet\"; must not be set when `type` is \"external\".",
									Optional:    true,
								},
								"subnet_id": schema.StringAttribute{
									Description: "Port is assigned an IP address from this subnet. Required when `type` is \"subnet\"; must not be set for any other interface type.",
									Optional:    true,
								},
								"floating_ip": schema.SingleNestedAttribute{
									Description: "Floating IP config for this subnet attachment. Only applies when `type` is \"subnet\" or \"any_subnet\".",
									Optional:    true,
									Attributes: map[string]schema.Attribute{
										"source": schema.StringAttribute{
											Description: `Available values: "new".`,
											Required:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive("new"),
											},
										},
									},
								},
							},
						},
					},
					"volumes": schema.ListNestedAttribute{
						Description: "List of volumes",
						Required:    true,
						Validators: []validator.List{
							volumeImageSourceValidator{},
						},
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"boot_index": schema.Int64Attribute{
									Description: "Boot index of the volume",
									Required:    true,
									Validators: []validator.Int64{
										int64validator.AtLeast(0),
									},
								},
								"name": schema.StringAttribute{
									Description: "Volume name",
									Required:    true,
								},
								"size": schema.Int64Attribute{
									Description: "Volume size in GiB",
									Required:    true,
								},
								"source": schema.StringAttribute{
									Description: `Available values: "new", "image".`,
									Required:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive("new", "image"),
									},
								},
								"type": schema.StringAttribute{
									Description: "Volume type\nAvailable values: \"cold\", \"ssd_hiiops\", \"ssd_local\", \"ssd_lowlatency\", \"standard\", \"ultra\".",
									Required:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive(
											"cold",
											"ssd_hiiops",
											"ssd_local",
											"ssd_lowlatency",
											"standard",
											"ultra",
										),
									},
								},
								"delete_on_termination": schema.BoolAttribute{
									Description: "Flag indicating whether the volume is deleted on instance termination",
									Computed:    true,
									Optional:    true,
									Default:     booldefault.StaticBool(false),
								},
								"tags": schema.MapAttribute{
									Description: "Tags associated with the volume. Tag keys and values cannot contain characters from U+0080 to U+00FF or above U+FFFF.",
									Optional:    true,
									ElementType: types.StringType,
								},
								"image_id": schema.StringAttribute{
									Description: "Image ID for the volume (required if source is 'image')",
									Optional:    true,
								},
							},
						},
					},
					"credentials": schema.SingleNestedAttribute{
						Description: "Optional server access credentials",
						Optional:    true,
						Validators: []validator.Object{
							customvalidator.CredentialsValidator{},
						},
						Attributes: map[string]schema.Attribute{
							"password_wo": schema.StringAttribute{
								Description: "Used to set the password for the specified 'username' on Linux instances. If 'username' is not provided, the password is applied to the default user of the image. Mutually exclusive with '`user_data`' - only one can be specified.",
								Optional:    true,
								WriteOnly:   true,
							},
							"ssh_key_name": schema.StringAttribute{
								Description: "Specifies the name of the SSH keypair, created via the\n[/v1/`ssh_keys` endpoint](/docs/api-reference/cloud/ssh-keys/add-or-generate-ssh-key).",
								Optional:    true,
							},
							"username": schema.StringAttribute{
								Description: "The 'username' and 'password' fields create a new user on the system",
								Optional:    true,
							},
							"password_wo_version": schema.Int64Attribute{
								Description: "Version of the password write-only field. Increment this value to trigger an update when changing the password.",
								Optional:    true,
							},
						},
					},
					"file_shares": schema.ListNestedAttribute{
						Description:   "List of file shares to be mounted across the cluster.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectListType[CloudGPUVirtualClusterServersSettingsFileSharesModel](ctx),
						PlanModifiers: []planmodifier.List{listplanmodifier.UseStateForUnknown()},
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"id": schema.StringAttribute{
									Description: "Unique identifier of the file share in UUID format.",
									Required:    true,
									Validators: []validator.String{
										stringvalidator.RegexMatches(
											regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`),
											"must be a file share UUID in lowercase",
										),
									},
								},
								"mount_path": schema.StringAttribute{
									Description: "Absolute mount path inside the system where the file share will be mounted.",
									Required:    true,
									// The API rejects an empty or relative path. A trailing slash is accepted
									// and stored as written, so it stays valid here.
									Validators: []validator.String{
										stringvalidator.RegexMatches(
											regexp.MustCompile(`^/`),
											`must be an absolute path, such as "/mnt/data"`,
										),
									},
								},
							},
						},
					},
					"security_groups": schema.ListNestedAttribute{
						Description:        "Deprecated. Use per-interface `security_groups` inside `interfaces[]` instead. Cannot be combined with per-interface `security_groups`. If omitted everywhere, the project's default security group is applied.",
						Computed:           true,
						Optional:           true,
						DeprecationMessage: "This attribute is deprecated.",
						CustomType:         customfield.NewNestedObjectListType[CloudGPUVirtualClusterServersSettingsSecurityGroupsModel](ctx),
						PlanModifiers:      []planmodifier.List{listplanmodifier.UseStateForUnknown()},
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"id": schema.StringAttribute{
									Description: "Resource ID",
									Required:    true,
								},
							},
						},
					},
					"user_data": schema.StringAttribute{
						Description:   "Cloud-init user data as plain text; the provider base64-encodes it for the API. A base64-encoded value is still accepted but deprecated.",
						Sensitive:     true,
						Computed:      true,
						Optional:      true,
						PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown(), userdata.KeepPriorIfEquivalent(), stringplanmodifier.RequiresReplace()},
					},
				},
				PlanModifiers: []planmodifier.Object{planmodifiers.RequiresReplaceOnConfigChange("credentials.password_wo", "user_data")},
			},
			"tags": schema.MapAttribute{
				Description:   "Key-value tags to associate with the resource. A tag is a key-value pair that can be associated with a resource, enabling efficient filtering and grouping for better organization and management. Both tag keys and values have a maximum length of 255 characters. Tag keys and values cannot contain characters from U+0080 to U+00FF or above U+FFFF. Some tags are read-only and cannot be modified by the user. Tags are also integrated with cost reports, allowing cost data to be filtered based on tag keys or values.",
				Computed:      true,
				Optional:      true,
				CustomType:    customfield.NewMapType[types.String](ctx),
				ElementType:   types.StringType,
				PlanModifiers: []planmodifier.Map{mapplanmodifier.UseStateForUnknown()},
			},
			"created_at": schema.StringAttribute{
				Description:   "Cluster creation date time",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"has_pending_changes": schema.BoolAttribute{
				Description:   "True if any server in the cluster has pending (not yet applied) settings changes",
				Computed:      true,
				PlanModifiers: []planmodifier.Bool{planmodifiers.BoolUseStateUnlessAttributesChange("name", "tags", "servers_count")},
			},
			"managed_by": schema.StringAttribute{
				Description: "User type managing the resource\nAvailable values: \"k8s\", \"user\".",
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("k8s", "user"),
				},
				// Set when the cluster is created and never changes. Without the
				// modifier it plans as (known after apply) whenever the plan differs
				// from state, which for this resource is every plan.
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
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
				PlanModifiers: []planmodifier.String{planmodifiers.StringUseStateUnlessAttributesChange("name", "tags", "servers_count")},
			},
			"updated_at": schema.StringAttribute{
				Description:   "Cluster update date time. The value is null if the cluster was never updated.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{planmodifiers.StringUseStateUnlessAttributesChange("name", "tags", "servers_count")},
			},
			"servers_ids": schema.ListAttribute{
				Description:   "List of cluster nodes",
				Computed:      true,
				CustomType:    customfield.NewListType[types.String](ctx),
				ElementType:   types.StringType,
				PlanModifiers: []planmodifier.List{planmodifiers.UseStateUnlessCountChanges("servers_count")},
			},
		},
	}
}

func (r *CloudGPUVirtualClusterResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *CloudGPUVirtualClusterResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}

type volumeImageSourceValidator struct{}

func (v volumeImageSourceValidator) Description(_ context.Context) string {
	return "validates that image_id is provided when source is 'image'"
}

func (v volumeImageSourceValidator) MarkdownDescription(_ context.Context) string {
	return "validates that image_id is provided when source is 'image'"
}

func (v volumeImageSourceValidator) ValidateList(ctx context.Context, req validator.ListRequest, resp *validator.ListResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	var volumes []CloudGPUVirtualClusterServersSettingsVolumesModel

	resp.Diagnostics.Append(req.ConfigValue.ElementsAs(ctx, &volumes, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	for i, vol := range volumes {
		if !vol.Source.IsNull() && !vol.Source.IsUnknown() &&
			vol.Source.ValueString() == "image" &&
			!vol.ImageID.IsUnknown() && (vol.ImageID.IsNull() || vol.ImageID.ValueString() == "") {
			resp.Diagnostics.AddAttributeError(
				req.Path.AtListIndex(i).AtName("image_id"),
				"Missing required attribute",
				"image_id must be specified when source is 'image'",
			)
		}
	}
}
