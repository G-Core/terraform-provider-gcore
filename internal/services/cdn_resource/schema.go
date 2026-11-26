// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cdn_resource

import (
	"context"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/G-Core/terraform-provider-gcore/internal/customvalidator"
	"github.com/G-Core/terraform-provider-gcore/internal/planmodifiers"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*CDNResourceResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Description:   "CDN resource ID.",
				Computed:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseNonNullStateForUnknown()},
			},
			"cname": schema.StringAttribute{
				Description:   "Delivery domains that will be used for content delivery through a CDN.\n\nDelivery domains should be added to your DNS settings.\n\nA delivery domain can also be a hostname on a domain the service provides for your account,\nsuch as `my-site.example.net`. You do not add such a hostname to your DNS settings. It is a single label\nin front of the provided domain, and the label:\n- is 5 to 63 characters long;\n- uses only letters, digits and hyphens, without a leading or trailing hyphen;\n- does not start with `xn--`.\n\nSome labels are reserved or not allowed and cannot be used.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"primary_resource": schema.Int64Attribute{
				Description:   "ID of the main CDN resource which has a shared caching zone with a reserve CDN resource.\n\nIf the parameter is not empty, then the current CDN resource is the reserve.\nYou cannot change some options, create rules, set up origin shielding, or use the reserve CDN resource for Streaming.",
				Optional:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"origin_group": schema.Int64Attribute{
				Description: "ID of the origin group with which the CDN resource is associated. Manage the origin group with the `gcore_cdn_origin_group` resource.",
				Required:    true,
			},
			"description": schema.StringAttribute{
				Description:   "Optional comment describing the CDN resource.",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.String{planmodifiers.StringUseStateForUnknownInclNull()},
			},
			"active": schema.BoolAttribute{
				Description: "Enables or disables a CDN resource.\n\nPossible values:\n- **true** - CDN resource is active. Content is being delivered.\n- **false** - CDN resource is deactivated. Content is not being delivered.",
				Computed:    true,
				Optional:    true,
				Default:     booldefault.StaticBool(true),
			},
			"name": schema.StringAttribute{
				Description:   "CDN resource name.",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.String{planmodifiers.StringUseStateForUnknownInclNull()},
			},
			"origin_protocol": schema.StringAttribute{
				Description: "Protocol used by CDN servers to request content from an origin source.\n\nPossible values:\n- **HTTPS** - CDN servers will connect to the origin via HTTPS.\n- **HTTP** - CDN servers will connect to the origin via HTTP.\n- **MATCH** - connection protocol will be chosen automatically (content on the origin source should be available for the CDN both through HTTP and HTTPS).\n\nIf protocol is not specified, HTTP is used to connect to an origin server.\n\nIf an enabled origin in the resource's origin group is bound to a Gcore Object Storage (`s3_type` is `gcore`), the CDN connects to every origin in that group over HTTPS regardless of this setting.\nAvailable values: \"HTTP\", \"HTTPS\", \"MATCH\".",
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"HTTP",
						"HTTPS",
						"MATCH",
					),
				},
				Default: stringdefault.StaticString("HTTP"),
			},
			"proxy_ssl_ca": schema.Int64Attribute{
				Description:   "ID of the trusted CA certificate used to verify an origin.\n\nIt can be used only with `\"proxy_ssl_enabled\": true`.",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.Int64{planmodifiers.Int64UseStateForUnknownInclNull()},
				Validators: []validator.Int64{
					int64validator.AlsoRequires(path.MatchRoot("proxy_ssl_enabled")),
				},
			},
			"proxy_ssl_data": schema.Int64Attribute{
				Description:   "ID of the SSL certificate used to verify an origin.\n\nIt can be used only with `\"proxy_ssl_enabled\": true`.",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.Int64{planmodifiers.Int64UseStateForUnknownInclNull()},
				Validators: []validator.Int64{
					int64validator.AlsoRequires(path.MatchRoot("proxy_ssl_enabled")),
				},
			},
			"proxy_ssl_enabled": schema.BoolAttribute{
				Description: "Enables or disables SSL certificate validation of the origin server before completing any connection.\n\nPossible values:\n- **true** - Origin SSL certificate validation is enabled.\n- **false** - Origin SSL certificate validation is disabled.",
				Computed:    true,
				Optional:    true,
				Default:     booldefault.StaticBool(false),
			},
			"ssl_data": schema.Int64Attribute{
				Description:   "ID of the SSL certificate linked to the CDN resource.\n\nCan be used only with `\"sslEnabled\": true`.\n\nIn responses, the value is `null` when HTTPS uses the certificate of a domain the service provides. That\ncertificate cannot be replaced or removed: for such a resource, omit the field or send `null`.",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.Int64{planmodifiers.Int64UseStateForUnknownInclNull()},
				Validators: []validator.Int64{
					int64validator.AlsoRequires(path.MatchRoot("ssl_enabled")),
				},
			},
			"ssl_enabled": schema.BoolAttribute{
				Description: "Defines whether the HTTPS protocol enabled for content delivery.\n\nPossible values:\n- **true** - HTTPS is enabled.\n- **false** - HTTPS is disabled.\n\nHTTPS cannot be disabled for a resource on a domain the service provides.",
				Computed:    true,
				Optional:    true,
				Default:     booldefault.StaticBool(false),
			},
			"secondary_hostnames": schema.SetAttribute{
				Description:   "Additional delivery domains (CNAMEs) that will be used to deliver content via the CDN.\n\nUp to ten additional CNAMEs are possible.\n\nA resource on a domain the service provides cannot have additional delivery domains. Use aliases instead.",
				Computed:      true,
				Optional:      true,
				CustomType:    customfield.NewSetType[types.String](ctx),
				ElementType:   types.StringType,
				PlanModifiers: []planmodifier.Set{planmodifiers.SetUseStateForUnknownInclNull()},
			},
			"options": schema.SingleNestedAttribute{
				Description:   "List of options that can be configured for the CDN resource.\n\nIn case of `null` value the option is not added to the CDN resource.\nOption may inherit its value from the global account settings.",
				Computed:      true,
				Optional:      true,
				CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsModel](ctx),
				PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
				Attributes: map[string]schema.Attribute{
					"allowed_http_methods": schema.SingleNestedAttribute{
						Description:   "HTTP methods allowed for content requests from the CDN.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsAllowedHTTPMethodsModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.SetAttribute{
								Required:    true,
								CustomType:  customfield.NewSetType[types.String](ctx),
								ElementType: types.StringType,
							},
						},
					},
					"brotli_compression": schema.SingleNestedAttribute{
						Description:   "Compresses content with Brotli on the CDN side. CDN servers will request only uncompressed content from the origin.\n\nNotes:\n\n1. CDN only supports \"Brotli compression\" when the \"origin shielding\" feature is activated.\n2. If a precache server is not active for a CDN resource, no compression occurs, even if the option is enabled.\n3. `brotli_compression` is not supported with `fetch_compressed` or `slice` options enabled.\n4. `fetch_compressed` option in CDN resource settings overrides `brotli_compression` in rules. If you enabled `fetch_compressed` in CDN resource and want to enable `brotli_compression` in a rule, you must specify `fetch_compressed:false` in the rule.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsBrotliCompressionModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.SetAttribute{
								Description: "Allows to select the content types you want to compress.\n\n`text/html` is a mandatory content type.",
								Required:    true,
								CustomType:  customfield.NewSetType[types.String](ctx),
								ElementType: types.StringType,
							},
						},
					},
					"browser_cache_settings": schema.SingleNestedAttribute{
						Description:   "Cache expiration time for users browsers in seconds.\n\nCache expiration time is applied to the following response codes: 200, 201, 204, 206, 301, 302, 303, 304, 307, 308.\n\nResponses with other codes will not be cached.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsBrowserCacheSettingsModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.StringAttribute{
								Description: "Set the cache expiration time to '0s' to disable caching.\n\nThe maximum duration is any equivalent to `1y`.",
								Required:    true,
							},
						},
					},
					"cors": schema.SingleNestedAttribute{
						Description:   "Enables or disables CORS (Cross-Origin Resource Sharing) header support.\n\nCORS header support allows the CDN to add the Access-Control-Allow-Origin header to a response to a browser.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsCorsModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.SetAttribute{
								Description: "Value of the Access-Control-Allow-Origin header.\n\nPossible values:\n- **Adds * as the Access-Control-Allow-Origin header value** - Content will be uploaded for requests from any domain.\n`\"value\": [\"*\"]`\n- **Adds \"$http_origin\" as the Access-Control-Allow-Origin header value if the origin matches one of the listed domains** - Content will be uploaded only for requests from the domains specified in the field.\n`\"value\": [\"example.com\", \"example.org\"]`\n- **Adds \"$http_origin\" as the Access-Control-Allow-Origin header value** - Content will be uploaded for requests from any domain, and the domain from which the request was sent will be added to the \"Access-Control-Allow-Origin\" header in the response.\n`\"value\": [\"$http_origin\"]`",
								Required:    true,
								CustomType:  customfield.NewSetType[types.String](ctx),
								ElementType: types.StringType,
							},
							"always": schema.BoolAttribute{
								Description: "Defines whether the Access-Control-Allow-Origin header should be added to a response from CDN regardless of response code.\n\nPossible values:\n- **true** - Header will be added to a response regardless of response code.\n- **false** - Header will only be added to responses with codes: 200, 201, 204, 206, 301, 302, 303, 304, 307, 308.",
								Computed:    true,
								Optional:    true,
								Default:     booldefault.StaticBool(false),
							},
						},
					},
					"country_acl": schema.SingleNestedAttribute{
						Description:   "Enables control access to content for specified countries.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsCountryACLModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"excepted_values": schema.SetAttribute{
								Description: "List of countries according to ISO-3166-1.\n\nThe meaning of the parameter depends on `policy_type` value:\n- **allow** - List of countries for which access is prohibited.\n- **deny** - List of countries for which access is allowed.",
								Required:    true,
								CustomType:  customfield.NewSetType[types.String](ctx),
								ElementType: types.StringType,
							},
							"policy_type": schema.StringAttribute{
								Description: "Defines the type of CDN resource access policy.\n\nPossible values:\n- **allow** - Access is allowed for all the countries except for those specified in `excepted_values` field.\n- **deny** - Access is denied for all the countries except for those specified in `excepted_values` field.\nAvailable values: \"allow\", \"deny\".",
								Required:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("allow", "deny"),
								},
							},
						},
					},
					"disable_proxy_force_ranges": schema.SingleNestedAttribute{
						Description:   "Allows 206 responses regardless of the settings of an origin source.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsDisableProxyForceRangesModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.BoolAttribute{
								Description: "Possible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
						},
					},
					"edge_cache_settings": schema.SingleNestedAttribute{
						Description:   "Cache expiration time for CDN servers.\n\n`value` and `default` fields cannot be used simultaneously.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsEdgeCacheSettingsModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"custom_values": schema.MapAttribute{
								Description:   "A MAP object representing the caching time for a response with a specific response code.\n\nThese settings have a higher priority than the `value` and `default` fields.\nWith `default`, they apply only if an origin server does not set a caching time with `Cache-Control` or `X-Accel-Expires` headers.\n\n- Use `any` key to specify caching time for response codes not covered by `value`, `default`, or other `custom_values` keys.\n- Use `0s` value to disable caching for a specific response code.",
								Computed:      true,
								Optional:      true,
								CustomType:    customfield.NewMapType[types.String](ctx),
								ElementType:   types.StringType,
								PlanModifiers: []planmodifier.Map{mapplanmodifier.UseStateForUnknown()},
							},
							"default": schema.StringAttribute{
								Description:   "Enables content caching according to the origin cache settings.\n\nThe value is applied to the following response codes 200, 201, 204, 206, 301, 302, 303, 304, 307, 308, if an origin server does not set a caching time with `Cache-Control` or `X-Accel-Expires` headers.\n\nResponses with other codes are cached only if the origin sets a caching time for them with these headers, or their codes (or `any`) are specified in `custom_values`.\n\nUse `0s` to cache only the codes specified in `custom_values` when the origin does not set a caching time.\n\nThe maximum duration is any equivalent to `1y`.",
								Computed:      true,
								Optional:      true,
								PlanModifiers: []planmodifier.String{planmodifiers.UseEmptyStateWhenConfigNull()},
							},
							"value": schema.StringAttribute{
								Description:   "Caching time.\n\nThe value is applied to the following response codes: 200, 206, 301, 302.\nResponses with other codes will not be cached unless their codes (or `any`) are specified in `custom_values`.\n\nUse `0s` to disable caching.\n\nThe maximum duration is any equivalent to `1y`.",
								Computed:      true,
								Optional:      true,
								PlanModifiers: []planmodifier.String{planmodifiers.UseEmptyStateWhenConfigNull()},
							},
						},
					},
					"fastedge": schema.SingleNestedAttribute{
						Description:   "Allows to configure FastEdge app to be called on different request/response stages.\n\nNote: When enabled is true, at least one of `on_request_headers`, `on_request_headers_after_cache`, `on_request_body`, `on_response_headers`, or `on_response_body` must be specified.\n\nOnly one FastEdge application can be attached to each stage. To run more logic on one stage, combine it into one application. The same application can be attached to more than one stage.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsFastedgeModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"on_request_body": schema.SingleNestedAttribute{
								Description:   "Allows to configure FastEdge application that will be called to handle request body as soon as CDN receives incoming HTTP request.",
								Computed:      true,
								Optional:      true,
								CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsFastedgeOnRequestBodyModel](ctx),
								PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
								Attributes: map[string]schema.Attribute{
									"app_id": schema.StringAttribute{
										Description: "The ID of the application in FastEdge.",
										Required:    true,
									},
									"enabled": schema.BoolAttribute{
										Description: "Enables the FastEdge application on this stage.",
										Computed:    true,
										Optional:    true,
										Default:     booldefault.StaticBool(true),
									},
									"execute_on_edge": schema.BoolAttribute{
										Description: "Determines if the request should be executed at the edge nodes.",
										Computed:    true,
										Optional:    true,
										Default:     booldefault.StaticBool(true),
									},
									"execute_on_shield": schema.BoolAttribute{
										Description: "Determines if the request should be executed at the shield nodes.\n\nAt least one of `execute_on_edge` and `execute_on_shield` must be true.",
										Computed:    true,
										Optional:    true,
										Default:     booldefault.StaticBool(false),
									},
									"interrupt_on_error": schema.BoolAttribute{
										Description: "Determines if the request execution should be interrupted when an error occurs.",
										Computed:    true,
										Optional:    true,
										Default:     booldefault.StaticBool(true),
									},
								},
							},
							"on_request_headers": schema.SingleNestedAttribute{
								Description:   "Allows to configure FastEdge application that will be called to handle request headers as soon as CDN receives incoming HTTP request, **before cache**.",
								Computed:      true,
								Optional:      true,
								CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsFastedgeOnRequestHeadersModel](ctx),
								PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
								Attributes: map[string]schema.Attribute{
									"app_id": schema.StringAttribute{
										Description: "The ID of the application in FastEdge.",
										Required:    true,
									},
									"enabled": schema.BoolAttribute{
										Description: "Enables the FastEdge application on this stage.",
										Computed:    true,
										Optional:    true,
										Default:     booldefault.StaticBool(true),
									},
									"execute_on_edge": schema.BoolAttribute{
										Description: "Determines if the request should be executed at the edge nodes.",
										Computed:    true,
										Optional:    true,
										Default:     booldefault.StaticBool(true),
									},
									"execute_on_shield": schema.BoolAttribute{
										Description: "Determines if the request should be executed at the shield nodes.\n\nAt least one of `execute_on_edge` and `execute_on_shield` must be true.",
										Computed:    true,
										Optional:    true,
										Default:     booldefault.StaticBool(false),
									},
									"interrupt_on_error": schema.BoolAttribute{
										Description: "Determines if the request execution should be interrupted when an error occurs.",
										Computed:    true,
										Optional:    true,
										Default:     booldefault.StaticBool(true),
									},
								},
							},
							"on_request_headers_after_cache": schema.SingleNestedAttribute{
								Description:   "Allows to configure FastEdge application that will be called to handle request headers as soon as CDN receives incoming HTTP request, **after cache**.",
								Computed:      true,
								Optional:      true,
								CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsFastedgeOnRequestHeadersAfterCacheModel](ctx),
								PlanModifiers: []planmodifier.Object{planmodifiers.ObjectUseStateForUnknownInclNull()},
								Attributes: map[string]schema.Attribute{
									"app_id": schema.StringAttribute{
										Description: "The ID of the application in FastEdge.",
										Required:    true,
									},
									"enabled": schema.BoolAttribute{
										Description: "Enables the FastEdge application on this stage.",
										Computed:    true,
										Optional:    true,
										Default:     booldefault.StaticBool(true),
									},
									"execute_on_edge": schema.BoolAttribute{
										Description: "Determines if the request should be executed at the edge nodes.",
										Computed:    true,
										Optional:    true,
										Default:     booldefault.StaticBool(true),
									},
									"execute_on_shield": schema.BoolAttribute{
										Description: "Determines if the request should be executed at the shield nodes.\n\nAt least one of `execute_on_edge` and `execute_on_shield` must be true.",
										Computed:    true,
										Optional:    true,
										Default:     booldefault.StaticBool(false),
									},
									"interrupt_on_error": schema.BoolAttribute{
										Description: "Determines if the request execution should be interrupted when an error occurs.",
										Computed:    true,
										Optional:    true,
										Default:     booldefault.StaticBool(true),
									},
								},
							},
							"on_response_body": schema.SingleNestedAttribute{
								Description:   "Allows to configure FastEdge application that will be called to handle response body before CDN sends the HTTP response.",
								Computed:      true,
								Optional:      true,
								CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsFastedgeOnResponseBodyModel](ctx),
								PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
								Attributes: map[string]schema.Attribute{
									"app_id": schema.StringAttribute{
										Description: "The ID of the application in FastEdge.",
										Required:    true,
									},
									"enabled": schema.BoolAttribute{
										Description: "Enables the FastEdge application on this stage.",
										Computed:    true,
										Optional:    true,
										Default:     booldefault.StaticBool(true),
									},
									"execute_on_edge": schema.BoolAttribute{
										Description: "Determines if the request should be executed at the edge nodes.",
										Computed:    true,
										Optional:    true,
										Default:     booldefault.StaticBool(true),
									},
									"execute_on_shield": schema.BoolAttribute{
										Description: "Determines if the request should be executed at the shield nodes.\n\nAt least one of `execute_on_edge` and `execute_on_shield` must be true.",
										Computed:    true,
										Optional:    true,
										Default:     booldefault.StaticBool(false),
									},
									"interrupt_on_error": schema.BoolAttribute{
										Description: "Determines if the request execution should be interrupted when an error occurs.",
										Computed:    true,
										Optional:    true,
										Default:     booldefault.StaticBool(true),
									},
								},
							},
							"on_response_headers": schema.SingleNestedAttribute{
								Description:   "Allows to configure FastEdge application that will be called to handle response headers before CDN sends the HTTP response.",
								Computed:      true,
								Optional:      true,
								CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsFastedgeOnResponseHeadersModel](ctx),
								PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
								Attributes: map[string]schema.Attribute{
									"app_id": schema.StringAttribute{
										Description: "The ID of the application in FastEdge.",
										Required:    true,
									},
									"enabled": schema.BoolAttribute{
										Description: "Enables the FastEdge application on this stage.",
										Computed:    true,
										Optional:    true,
										Default:     booldefault.StaticBool(true),
									},
									"execute_on_edge": schema.BoolAttribute{
										Description: "Determines if the request should be executed at the edge nodes.",
										Computed:    true,
										Optional:    true,
										Default:     booldefault.StaticBool(true),
									},
									"execute_on_shield": schema.BoolAttribute{
										Description: "Determines if the request should be executed at the shield nodes.\n\nAt least one of `execute_on_edge` and `execute_on_shield` must be true.",
										Computed:    true,
										Optional:    true,
										Default:     booldefault.StaticBool(false),
									},
									"interrupt_on_error": schema.BoolAttribute{
										Description: "Determines if the request execution should be interrupted when an error occurs.",
										Computed:    true,
										Optional:    true,
										Default:     booldefault.StaticBool(true),
									},
								},
							},
						},
					},
					"fetch_compressed": schema.SingleNestedAttribute{
						Description:   "Makes the CDN request compressed content from the origin.\n\nThe origin server should support compression. CDN servers will not decompress your content even if a user browser does not accept compression.\n\nNotes:\n\n1. `fetch_compressed` is not supported with `gzipON` or `brotli_compression` or `slice` options enabled.\n2. `fetch_compressed` overrides `gzipON` and `brotli_compression` in rule. If you enable it in CDN resource and want to use `gzipON` and `brotli_compression` in a rule, you have to specify `\"fetch_compressed\": false` in the rule.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsFetchCompressedModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.BoolAttribute{
								Description: "Possible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
						},
					},
					"follow_origin_redirect": schema.SingleNestedAttribute{
						Description:   "Enables redirection from origin.\nIf the origin server returns a redirect, the option allows the CDN to pull the requested content from the origin server that was returned in the redirect.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsFollowOriginRedirectModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"codes": schema.SetAttribute{
								Description: "Redirect status code that the origin server returns.\n\nTo serve up to date content to end users, you will need to purge the cache after managing the option.",
								Required:    true,
								CustomType:  customfield.NewSetType[types.Int64](ctx),
								ElementType: types.Int64Type,
							},
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
						},
					},
					"force_return": schema.SingleNestedAttribute{
						Description:   "Applies custom HTTP response codes for CDN content.\n\nThe following codes are reserved by our system and cannot be specified in this option: 408, 444, 477, 494, 495, 496, 497, 499.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsForceReturnModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"body": schema.StringAttribute{
								Description: "URL for redirection or text.",
								Required:    true,
							},
							"code": schema.Int64Attribute{
								Description: "Status code value.",
								Required:    true,
								Validators: []validator.Int64{
									int64validator.Between(100, 599),
								},
							},
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"time_interval": schema.SingleNestedAttribute{
								Description:   "Controls the time at which a custom HTTP response code should be applied. By default, a custom HTTP response code is applied at any time.",
								Computed:      true,
								Optional:      true,
								CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsForceReturnTimeIntervalModel](ctx),
								PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
								Attributes: map[string]schema.Attribute{
									"end_time": schema.StringAttribute{
										Description: "Time until which a custom HTTP response code should be applied. Indicated in 24-hour format.",
										Required:    true,
									},
									"start_time": schema.StringAttribute{
										Description: "Time from which a custom HTTP response code should be applied. Indicated in 24-hour format.",
										Required:    true,
									},
									"time_zone": schema.StringAttribute{
										Description: "Time zone used to calculate time.",
										Computed:    true,
										Optional:    true,
										Default:     stringdefault.StaticString("UTC"),
									},
								},
							},
						},
					},
					"forward_host_header": schema.SingleNestedAttribute{
						Description:   "Forwards the Host header from a end-user request to an origin server.\n\n`hostHeader` and `forward_host_header` options cannot be enabled simultaneously.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsForwardHostHeaderModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.BoolAttribute{
								Description: "Possible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
						},
					},
					"grpc_passthrough": schema.SingleNestedAttribute{
						Description:   "Enables gRPC pass-through for the CDN resource.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsGrpcPassthroughModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectUseStateForUnknownInclNull()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.BoolAttribute{
								Description: "Possible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
						},
					},
					"gzip_on": schema.SingleNestedAttribute{
						Description:   "Compresses content with gzip on the CDN end. CDN servers will request only uncompressed content from the origin.\n\nNotes:\n\n1. Compression with gzip is not supported with `fetch_compressed` or `slice` options enabled.\n2. `fetch_compressed` option in CDN resource settings overrides `gzipON` in rules. If you enable `fetch_compressed` in CDN resource and want to enable `gzipON` in rules, you need to specify `\"fetch_compressed\":false` for rules.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsGzipOnModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.BoolAttribute{
								Description: "Possible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
						},
					},
					"host_header": schema.SingleNestedAttribute{
						Description:   "Sets the Host header that CDN servers use when request content from an origin server.\nYour server must be able to process requests with the chosen header.\n\nIf the option is `null`, the Host Header value is equal to first CNAME.\n\n`hostHeader` and `forward_host_header` options cannot be enabled simultaneously.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsHostHeaderModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.StringAttribute{
								Description: "Host Header value.",
								Required:    true,
							},
						},
					},
					"http3_enabled": schema.SingleNestedAttribute{
						Description:   "Enables HTTP/3 protocol for content delivery.\n\n`http3_enabled` option works only with `\"sslEnabled\": true`.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsHttp3EnabledModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.BoolAttribute{
								Description: "Possible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
						},
					},
					"ignore_cookie": schema.SingleNestedAttribute{
						Description:   "Defines whether the files with the Set-Cookies header are cached as one file or as different ones.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsIgnoreCookieModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.BoolAttribute{
								Description: "Possible values:\n- **true** - Option is enabled, files with cookies are cached as one file.\n- **false** - Option is disabled, files with cookies are cached as different files.",
								Required:    true,
							},
						},
					},
					"ignore_query_string": schema.SingleNestedAttribute{
						Description:   "How a file with different query strings is cached: either as one object (option is enabled) or as different objects (option is disabled.)\n\n`ignoreQueryString`, `query_params_whitelist` and `query_params_blacklist` options cannot be enabled simultaneously.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsIgnoreQueryStringModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.BoolAttribute{
								Description: "Possible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
						},
					},
					"image_stack": schema.SingleNestedAttribute{
						Description:   "Transforms JPG and PNG images (for example, resize or crop) and automatically converts them to WebP or AVIF format.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsImageStackModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"avif_enabled": schema.BoolAttribute{
								Description: "Enables or disables automatic conversion of JPEG and PNG images to AVI format.",
								Computed:    true,
								Optional:    true,
								Default:     booldefault.StaticBool(false),
							},
							"png_lossless": schema.BoolAttribute{
								Description: "Enables or disables compression without quality loss for PNG format.",
								Computed:    true,
								Optional:    true,
								Default:     booldefault.StaticBool(false),
							},
							"quality": schema.Int64Attribute{
								Description: "Defines quality settings for JPG and PNG images. The higher the value, the better the image quality, and the larger the file size after conversion.",
								Computed:    true,
								Optional:    true,
								Validators: []validator.Int64{
									int64validator.Between(1, 100),
								},
								Default: int64default.StaticInt64(95),
							},
							"webp_enabled": schema.BoolAttribute{
								Description: "Enables or disables automatic conversion of JPEG and PNG images to WebP format.",
								Computed:    true,
								Optional:    true,
								Default:     booldefault.StaticBool(false),
							},
						},
					},
					"ip_address_acl": schema.SingleNestedAttribute{
						Description:   "Controls access to the CDN resource content for specific IP addresses.\n\nIf you want to use IPs from our CDN servers IP list for IP ACL configuration, you have to independently monitor their relevance.\n\nWe recommend you use a script for automatically update IP ACL. [Read more.](/docs/api-reference/cdn/ip-addresses-list/get-cdn-servers-ip-addresses)",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsIPAddressACLModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"excepted_values": schema.SetAttribute{
								Description: "List of IP addresses with a subnet mask.\n\nThe meaning of the parameter depends on `policy_type` value:\n- **allow** - List of IP addresses for which access is prohibited.\n- **deny** - List of IP addresses for which access is allowed.\n\nExamples:\n- `192.0.2.10/32`\n- `2001:db8::8/128`",
								Required:    true,
								CustomType:  customfield.NewSetType[types.String](ctx),
								ElementType: types.StringType,
							},
							"policy_type": schema.StringAttribute{
								Description: "IP access policy type.\n\nPossible values:\n- **allow** - Allow access to all IPs except IPs specified in \"excepted_values\" field.\n- **deny** - Deny access to all IPs except IPs specified in \"excepted_values\" field.\nAvailable values: \"allow\", \"deny\".",
								Required:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("allow", "deny"),
								},
							},
						},
					},
					"limit_bandwidth": schema.SingleNestedAttribute{
						Description:   "Allows to control the download speed per connection.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsLimitBandwidthModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"limit_type": schema.StringAttribute{
								Description: "Method of controlling the download speed per connection.\n\nPossible values:\n- **static** - Use speed and buffer fields to set the download speed limit.\n- **dynamic** - Use query strings **speed** and **buffer** to set the download speed limit.\n\nFor example, when requesting content at the link\n\n```\nhttp://cdn.example.com/video.mp4?speed=50k&buffer=500k\n```\n\nthe download speed will be limited to 50kB/s after 500 kB.\nAvailable values: \"static\", \"dynamic\".",
								Required:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("static", "dynamic"),
								},
							},
							"buffer": schema.Int64Attribute{
								Description: "Amount of downloaded data after which the user will be rate limited.",
								Optional:    true,
								Validators: []validator.Int64{
									int64validator.Between(0, 1000000000),
								},
							},
							"speed": schema.Int64Attribute{
								Description: "Maximum download speed per connection.",
								Optional:    true,
								Validators: []validator.Int64{
									int64validator.Between(1, 1000000000),
								},
							},
						},
					},
					"network_error_logging": schema.SingleNestedAttribute{
						Description:   "Enables Network Error Logging (NEL) for the resource.\n\nWhen enabled, the edge instructs browsers to collect and report network\nerrors (via the `Report-To` and `NEL` response headers), improving\nobservability of connectivity issues for the resource.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsNetworkErrorLoggingModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectUseStateForUnknownInclNull()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.BoolAttribute{
								Description: "Possible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
						},
					},
					"proxy_cache_key": schema.SingleNestedAttribute{
						Description:   "Allows you to modify your cache key. If omitted, the default value is `$request_uri`.\n\nCombine the specified variables to create a key for caching.\n- **$`http_x_cdn_real_host`** — the original `Host` header sent by the client. Useful for splitting cache across multiple aliases served by a single CDN resource.\n- **$`request_uri`** — the full original request URI including the query string (e.g., `/path?id=1`).\n- **$scheme** — the request scheme, either `http` or `https`.\n- **$uri** — the normalized request URI without the query string (e.g., `/path`).\n\n**Warning**: Enabling and changing this option can invalidate your current cache and affect the cache hit ratio. Furthermore, the \"Purge by pattern\" option will not work.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsProxyCacheKeyModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.StringAttribute{
								Description: "Key for caching.",
								Required:    true,
							},
						},
					},
					"proxy_cache_methods_set": schema.SingleNestedAttribute{
						Description:   "Caching for POST requests along with default GET and HEAD.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsProxyCacheMethodsSetModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.BoolAttribute{
								Description: "Possible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
						},
					},
					"proxy_connect_timeout": schema.SingleNestedAttribute{
						Description:   "The time limit for establishing a connection with the origin.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsProxyConnectTimeoutModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.StringAttribute{
								Description: "Timeout value in seconds.\n\nSupported range: **1s - 5s**.",
								Required:    true,
							},
						},
					},
					"proxy_read_timeout": schema.SingleNestedAttribute{
						Description:   "The time limit for receiving a partial response from the origin.\nIf no response is received within this time, the connection will be closed.\n\nWhen the option is not set, the timeout is 30 seconds.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsProxyReadTimeoutModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.StringAttribute{
								Description: "Timeout value in seconds.\n\nSupported range: **1s - 120s**.",
								Required:    true,
							},
						},
					},
					"query_params_blacklist": schema.SingleNestedAttribute{
						Description:   "Files with the specified query parameters are cached as one object, files with other parameters are cached as different objects.\n\n`ignoreQueryString`, `query_params_whitelist` and `query_params_blacklist` options cannot be enabled simultaneously.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsQueryParamsBlacklistModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.SetAttribute{
								Description: "List of query parameters.",
								Required:    true,
								CustomType:  customfield.NewSetType[types.String](ctx),
								ElementType: types.StringType,
							},
						},
					},
					"query_params_whitelist": schema.SingleNestedAttribute{
						Description:   "Files with the specified query parameters are cached as different objects, files with other parameters are cached as one object.\n\n`ignoreQueryString`, `query_params_whitelist` and `query_params_blacklist` options cannot be enabled simultaneously.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsQueryParamsWhitelistModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.SetAttribute{
								Description: "List of query parameters.",
								Required:    true,
								CustomType:  customfield.NewSetType[types.String](ctx),
								ElementType: types.StringType,
							},
						},
					},
					"query_string_forwarding": schema.SingleNestedAttribute{
						Description:   "The Query String Forwarding feature allows for the seamless transfer of parameters embedded in playlist files to the corresponding media chunk files.\nThis functionality ensures that specific attributes, such as authentication tokens or tracking information, are consistently passed along from the playlist manifest to the individual media segments.\nThis is particularly useful for maintaining continuity in security, analytics, and any other parameter-based operations across the entire media delivery workflow.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsQueryStringForwardingModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"forward_from_file_types": schema.SetAttribute{
								Description: "The `forward_from_files_types` field specifies the types of playlist files from which parameters will be extracted and forwarded.\nThis typically includes formats that list multiple media chunk references, such as HLS and DASH playlists.\nParameters associated with these playlist files (like query strings or headers) will be propagated to the chunks they reference.",
								Required:    true,
								CustomType:  customfield.NewSetType[types.String](ctx),
								ElementType: types.StringType,
							},
							"forward_to_file_types": schema.SetAttribute{
								Description: "The field specifies the types of media chunk files to which parameters, extracted from playlist files, will be forwarded.\nThese refer to the actual segments of media content that are delivered to viewers.\nEnsuring the correct parameters are forwarded to these files is crucial for maintaining the integrity of the streaming session.",
								Required:    true,
								CustomType:  customfield.NewSetType[types.String](ctx),
								ElementType: types.StringType,
							},
							"forward_except_keys": schema.SetAttribute{
								Description: "The `forward_except_keys` field provides a mechanism to exclude specific parameters from being forwarded from playlist files to media chunk files.\nBy listing certain keys in this field, you can ensure that these parameters are omitted during the forwarding process.\nThis is particularly useful for preventing sensitive or irrelevant information from being included in requests for media chunks, thereby enhancing security and optimizing performance.",
								Optional:    true,
								CustomType:  customfield.NewSetType[types.String](ctx),
								ElementType: types.StringType,
							},
							"forward_only_keys": schema.SetAttribute{
								Description: "The `forward_only_keys` field allows for granular control over which specific parameters are forwarded from playlist files to media chunk files.\nBy specifying certain keys, only those parameters will be propagated, ensuring that only relevant information is passed along.\nThis is particularly useful for security and performance optimization, as it prevents unnecessary or sensitive data from being included in requests for media chunks.",
								Optional:    true,
								CustomType:  customfield.NewSetType[types.String](ctx),
								ElementType: types.StringType,
							},
						},
					},
					"redirect_http_to_https": schema.SingleNestedAttribute{
						Description:   "Enables redirect from HTTP to HTTPS.\n\n`redirect_http_to_https` and `redirect_https_to_http` options cannot be enabled simultaneously.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsRedirectHTTPToHTTPSModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.BoolAttribute{
								Description: "Possible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
						},
					},
					"redirect_https_to_http": schema.SingleNestedAttribute{
						Description:   "Enables redirect from HTTPS to HTTP.\n\n`redirect_http_to_https` and `redirect_https_to_http` options cannot be enabled simultaneously.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsRedirectHTTPSToHTTPModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.BoolAttribute{
								Description: "Possible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
						},
					},
					"referrer_acl": schema.SingleNestedAttribute{
						Description:   "Controls access to the CDN resource content for specified domain names.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsReferrerACLModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"excepted_values": schema.SetAttribute{
								Description: "List of domain names or wildcard domains (without protocol: `http://` or `https://`.)\n\nThe meaning of the parameter depends on `policy_type` value:\n- **allow** - List of domain names for which access is prohibited.\n- **deny** - List of IP domain names for which access is allowed.\n\nExamples:\n- `example.com`\n- `*.example.com`",
								Required:    true,
								CustomType:  customfield.NewSetType[types.String](ctx),
								ElementType: types.StringType,
							},
							"policy_type": schema.StringAttribute{
								Description: "Policy type.\n\nPossible values:\n- **allow** - Allow access to all domain names except the domain names specified in `excepted_values` field.\n- **deny** - Deny access to all domain names except the domain names specified in `excepted_values` field.\nAvailable values: \"allow\", \"deny\".",
								Required:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("allow", "deny"),
								},
							},
						},
					},
					"response_headers_hiding_policy": schema.SingleNestedAttribute{
						Description:   "Hides HTTP headers from an origin server in the CDN response.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsResponseHeadersHidingPolicyModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Validators: []validator.Object{
							// The API requires excepted, but it is computed here
							// because the API extends the set.
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("excepted")),
						},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"excepted": schema.SetAttribute{
								Description: "List of HTTP headers. Required when `response_headers_hiding_policy` is set. The names are not case-sensitive.\n\nParameter meaning depends on the value of the `mode` field:\n- **show** - List of HTTP headers to hide from response.\n- **hide** - List of HTTP headers to include in response. Other HTTP headers will be hidden.\n\nThe following headers are required and cannot be hidden from response:\n- `Connection`\n- `Content-Length`\n- `Content-Type`\n- `Date`\n- `Server`",
								Computed:    true,
								Optional:    true,
								CustomType:  customfield.NewSetType[types.String](ctx),
								ElementType: types.StringType,
								Validators: []validator.Set{
									setvalidator.SizeAtLeast(1),
								},
								PlanModifiers: []planmodifier.Set{planmodifiers.SetSuppressServerAdditionsIgnoreCase("connection", "content-length", "content-type", "date", "server").UnlessSiblingChanges("mode")},
							},
							"mode": schema.StringAttribute{
								Description: "How HTTP headers are hidden from the response.\n\nPossible values:\n- **show** - Hide only HTTP headers listed in the `excepted` field.\n- **hide** - Hide all HTTP headers except headers listed in the \"excepted\" field.\nAvailable values: \"hide\", \"show\".",
								Required:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("hide", "show"),
								},
							},
						},
					},
					"rewrite": schema.SingleNestedAttribute{
						Description:   "Changes and redirects requests from the CDN to the origin. It operates according to the [Nginx](https://nginx.org/en/docs/http/ngx_http_rewrite_module.html#rewrite) configuration.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsRewriteModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"body": schema.StringAttribute{
								Description: "Path for the Rewrite option.\n\nExample:\n- `/(.*) /media/$1`",
								Required:    true,
							},
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"flag": schema.StringAttribute{
								Description: "Flag for the Rewrite option.\n\nPossible values:\n- **last** - Stop processing the current set of `ngx_http_rewrite_module` directives and start a search for a new location matching changed URI.\n- **break** - Stop processing the current set of the Rewrite option.\n- **redirect** - Return a temporary redirect with the 302 code; used when a replacement string does not start with `http://`, `https://`, or `$scheme`.\n- **permanent** - Return a permanent redirect with the 301 code.\nAvailable values: \"break\", \"last\", \"redirect\", \"permanent\".",
								Computed:    true,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive(
										"break",
										"last",
										"redirect",
										"permanent",
									),
								},
								Default: stringdefault.StaticString("break"),
							},
						},
					},
					"secure_key": schema.SingleNestedAttribute{
						Description:   "Configures access with tokenized URLs. This makes impossible to access content without a valid (unexpired) token.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsSecureKeyModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"key": schema.StringAttribute{
								Description: "Key generated on your side that will be used for URL signing.",
								Required:    true,
							},
							"type": schema.Int64Attribute{
								Description: "Type of URL signing.\n\nPossible types:\n- **Type 0** - Includes end user IP to secure token generation.\n- **Type 2** - Excludes end user IP from secure token generation.\nAvailable values: 0, 2.",
								Computed:    true,
								Optional:    true,
								Validators: []validator.Int64{
									int64validator.OneOf(0, 2),
								},
								Default: int64default.StaticInt64(0),
							},
						},
					},
					"slice": schema.SingleNestedAttribute{
						Description:   "Requests and caches files larger than 10 MB in parts (no larger than 10 MB per part.) This reduces time to first byte.\n\nThe option is based on the [Slice](https://nginx.org/en/docs/http/ngx_http_slice_module.html) module.\n\nNotes:\n\n1. Origin must support HTTP Range requests.\n2. Not supported with `gzipON`, `brotli_compression` or `fetch_compressed` options enabled.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsSliceModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.BoolAttribute{
								Description: "Possible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
						},
					},
					"sni": schema.SingleNestedAttribute{
						Description:   "The hostname that is added to SNI requests from CDN servers to the origin server via HTTPS.\n\nSNI is generally only required if your origin uses shared hosting or does not have a dedicated IP address.\nIf the origin server presents multiple certificates, SNI allows the origin server to know which certificate to use for the connection.\n\nThe option works only if `originProtocol` parameter is `HTTPS` or `MATCH`.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsSniModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"custom_hostname": schema.StringAttribute{
								Description: "Custom SNI hostname.\n\nIt is required if `sni_type` is set to custom.",
								Computed:    true,
								Optional:    true,
								Validators: []validator.String{
									// The API drops the hostname for any other type
									// and reports no error.
									customvalidator.StringEmptyUnlessSibling("sni_type", "custom"),
								},
								// The API rejects the option without this field,
								// and stores "" when the type is dynamic.
								Default: stringdefault.StaticString(""),
							},
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"sni_type": schema.StringAttribute{
								Description: "SNI (Server Name Indication) type.\n\nPossible values:\n- **dynamic** - SNI hostname depends on `hostHeader` and `forward_host_header` options.\nIt has several possible combinations:\n  - If the `hostHeader` option is enabled and specified, SNI hostname matches the Host header.\n  - If the `forward_host_header` option is enabled and has true value, SNI hostname matches the Host header used in the request made to a CDN.\n  - If the `hostHeader` and `forward_host_header` options are disabled, SNI hostname matches the primary CNAME.\n- **custom** - custom SNI hostname is in use.\nAvailable values: \"dynamic\", \"custom\".",
								Computed:    true,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("dynamic", "custom"),
								},
								Default: stringdefault.StaticString("dynamic"),
							},
						},
					},
					"stale": schema.SingleNestedAttribute{
						Description:   "Serves stale cached content in case of origin unavailability.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsStaleModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.SetAttribute{
								Description: `Defines list of errors for which "Always online" option is applied.`,
								Required:    true,
								CustomType:  customfield.NewSetType[types.String](ctx),
								ElementType: types.StringType,
							},
						},
					},
					"static_response_headers": schema.SingleNestedAttribute{
						Description:   "Custom HTTP Headers that a CDN server adds to a response.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsStaticResponseHeadersModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.ListNestedAttribute{
								Required: true,
								NestedObject: schema.NestedAttributeObject{
									Attributes: map[string]schema.Attribute{
										"name": schema.StringAttribute{
											Description: "HTTP Header name.\n\nRestrictions:\n- Maximum 128 symbols.\n- Latin letters (A-Z, a-z,) numbers (0-9,) dashes, and underscores only.",
											Required:    true,
										},
										"value": schema.SetAttribute{
											Description: "Header value.\n\nRestrictions:\n- Maximum 512 symbols.\n- Letters (a-z), numbers (0-9), spaces, and symbols (`~!@#%%^&*()-_=+ /|\\\";:?.,><{}[]).\n- Must start with a letter, number, asterisk or {.\n- Multiple values can be added.",
											Required:    true,
											CustomType:  customfield.NewSetType[types.String](ctx),
											ElementType: types.StringType,
										},
										"always": schema.BoolAttribute{
											Description: "Defines whether the header will be added to a response from CDN regardless of response code.\n\nPossible values:\n- **true** - Header will be added to a response from CDN regardless of response code.\n- **false** - Header will be added only to the following response codes: 200, 201, 204, 206, 301, 302, 303, 304, 307, 308.",
											Computed:    true,
											Optional:    true,
											Default:     booldefault.StaticBool(false),
										},
									},
								},
							},
						},
					},
					"static_request_headers": schema.SingleNestedAttribute{
						Description:   "Custom HTTP Headers for a CDN server to add to request. Up to fifty custom HTTP Headers can be specified.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsStaticRequestHeadersModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.MapAttribute{
								Description: "A MAP for static headers in a format of `header_name: header_value`.\n\nRestrictions:\n- **Header name** - Maximum 255 symbols, may contain Latin letters (A-Z, a-z), numbers (0-9), dashes, and underscores.\n- **Header value** - Maximum 512 symbols, may contain letters (a-z), numbers (0-9), spaces, and symbols (`~!@#%%^&*()-_=+ /|\\\";:?.,><{}[]). Must start with a letter, number, asterisk or {.",
								Required:    true,
								ElementType: types.StringType,
							},
						},
					},
					"tls_ciphers": schema.SingleNestedAttribute{
						Description:   "Cipher suite policy for HTTPS connections from end users to the domain, selected from predefined profiles.\n\nThe exact cipher suites the policy enforces are returned in the `ciphers` field, and each profile defines which TLS versions may be enabled together with it. While the option is active:\n- The `tls_versions` option can include only the versions the profile allows.\n- The `tls_versions` option cannot be deleted or disabled.\n\nThe option is read-only. Contact support to change it.\n\nWhen the option is absent or disabled, the default cipher suites of the CDN are used.",
						Computed:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsTlsCiphersModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Computed:    true,
							},
							"mode": schema.StringAttribute{
								Description: "Name of the cipher profile.\n\nPossible values:\n- **`pci_dss`** - TLS 1.2 cipher suites compliant with PCI DSS. Allows only `TLSv1.2` and `TLSv1.3`; TLS 1.3 connections use the protocol's own standard cipher suites, which are PCI DSS compliant.\nAvailable values: \"pci_dss\".",
								Computed:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("pci_dss"),
								},
							},
							"ciphers": schema.ListAttribute{
								Description: "Cipher suites the profile resolves to, in the server preference order.",
								Computed:    true,
								CustomType:  customfield.NewListType[types.String](ctx),
								ElementType: types.StringType,
							},
						},
					},
					"tls_versions": schema.SingleNestedAttribute{
						Description:   "List of SSL/TLS protocol versions allowed for HTTPS connections from end users to the domain.\n\nWhen the option is disabled, all protocols versions are allowed.\n\nWhile the `tls_ciphers` option is active on the resource, only the TLS versions its cipher profile allows can be enabled, and this option cannot be deleted or disabled.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsTlsVersionsModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.SetAttribute{
								Description: "List of SSL/TLS protocol versions (case sensitive).",
								Required:    true,
								CustomType:  customfield.NewSetType[types.String](ctx),
								ElementType: types.StringType,
							},
						},
					},
					"use_default_le_chain": schema.SingleNestedAttribute{
						Description:   "Let's Encrypt certificate chain.\n\nThe specified chain will be used during the next Let's Encrypt certificate issue or renewal.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsUseDefaultLeChainModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.BoolAttribute{
								Description: "Possible values:\n- **true** - Default Let's Encrypt certificate chain. This is a deprecated version, use it only for compatibilities with Android devices 7.1.1 or lower.\n- **false** - Alternative Let's Encrypt certificate chain.",
								Required:    true,
							},
						},
					},
					"use_dns01_le_challenge": schema.SingleNestedAttribute{
						Description:   "DNS-01 challenge to issue a Let's Encrypt certificate for the resource.\n\nDNS service should be activated to enable this option.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsUseDns01LeChallengeModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.BoolAttribute{
								Description: "Possible values:\n- **true** - DNS-01 challenge is used to issue Let's Encrypt certificate.\n- **false** - HTTP-01 challenge is used to issue Let's Encrypt certificate.",
								Required:    true,
							},
						},
					},
					"use_rsa_le_cert": schema.SingleNestedAttribute{
						Description:   "RSA Let's Encrypt certificate type for the CDN resource.\n\nThe specified value will be used during the next Let's Encrypt certificate issue or renewal.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsUseRsaLeCertModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.BoolAttribute{
								Description: "Possible values:\n- **true** - RSA Let's Encrypt certificate.\n- **false** - ECDSA Let's Encrypt certificate.",
								Required:    true,
							},
						},
					},
					"user_agent_acl": schema.SingleNestedAttribute{
						Description:   "Controls access to the content for specified User-Agents.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsUserAgentACLModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"excepted_values": schema.SetAttribute{
								Description: "List of User-Agents that will be allowed/denied.\n\nThe meaning of the parameter depends on `policy_type`:\n- **allow** - List of User-Agents for which access is prohibited.\n- **deny** - List of User-Agents for which access is allowed.\n\nYou can provide exact User-Agent strings or regular expressions. Regular expressions must start\nwith `~` (case-sensitive) or `~*` (case-insensitive).\n\nUse an empty string `\"\"` to allow/deny access when the User-Agent header is empty.",
								Required:    true,
								CustomType:  customfield.NewSetType[types.String](ctx),
								ElementType: types.StringType,
							},
							"policy_type": schema.StringAttribute{
								Description: "User-Agents policy type.\n\nPossible values:\n- **allow** - Allow access for all User-Agents except specified in `excepted_values` field.\n- **deny** - Deny access for all User-Agents except specified in `excepted_values` field.\nAvailable values: \"allow\", \"deny\".",
								Required:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("allow", "deny"),
								},
							},
						},
					},
					"waap": schema.SingleNestedAttribute{
						Description:   "Allows to enable WAAP (Web Application and API Protection).",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsWaapModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.BoolAttribute{
								Description: "Possible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
						},
					},
					"websockets": schema.SingleNestedAttribute{
						Description:   "Enables or disables WebSockets connections to an origin server.",
						Computed:      true,
						Optional:      true,
						CustomType:    customfield.NewNestedObjectType[CDNResourceOptionsWebsocketsModel](ctx),
						PlanModifiers: []planmodifier.Object{planmodifiers.ObjectPreserveNullState()},
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Description: "Controls the option state.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
							"value": schema.BoolAttribute{
								Description: "Possible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
								Required:    true,
							},
						},
					},
				},
			},
			"can_purge_by_urls": schema.BoolAttribute{
				Description:   "Defines whether the CDN resource can be used for purge by URLs feature.\n\nIt's available only in case the CDN resource has enabled `ignore_vary_header` option.",
				Computed:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"client": schema.Int64Attribute{
				Description:   "ID of an account to which the CDN resource belongs.",
				Computed:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"created": schema.StringAttribute{
				Description:   "Date of CDN resource creation.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"full_custom_enabled": schema.BoolAttribute{
				Description:   "Defines whether the CDN resource has a custom configuration.\n\nPossible values:\n- **true** - CDN resource has a custom configuration. You cannot change resource settings, except for the SSL certificate. To change other settings, contact technical support.\n- **false** - CDN resource has a regular configuration. You can change CDN resource settings.",
				Computed:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"is_primary": schema.BoolAttribute{
				Description:   "Defines whether a CDN resource has a cache zone shared with other CDN resources.\n\nPossible values:\n- **true** - CDN resource is main and has a shared caching zone with other CDN resources, which are called reserve.\n- **false** - CDN resource is reserve and it has a shared caching zone with the main CDN resource. You cannot change some options, create rules, set up origin shielding and use the reserve resource for Streaming.\n- **null** - CDN resource does not have a shared cache zone.\n\nThe main CDN resource is specified in the `primary_resource` field. It cannot be suspended unless all related reserve CDN resources are suspended.",
				Computed:      true,
				PlanModifiers: []planmodifier.Bool{planmodifiers.BoolUseStateForUnknownInclNull()},
			},
			"origin_group_name": schema.StringAttribute{
				Description:   "Origin group name.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{planmodifiers.StringUseStateUnlessAttributesChange("origin_group")},
			},
			"preset_applied": schema.BoolAttribute{
				Description:   "Defines whether the CDN resource has a preset applied.\n\nPossible values:\n- **true** - CDN resource has a preset applied. CDN resource options included in the preset cannot be edited.\n- **false** - CDN resource does not have a preset applied.",
				Computed:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"shield_dc": schema.StringAttribute{
				Description:   "Name of the origin shielding location data center.\n\nParameter returns **null** if origin shielding is disabled.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{planmodifiers.StringUseStateForUnknownInclNull()},
			},
			"shield_enabled": schema.BoolAttribute{
				Description:   "Defines whether origin shield is active and working for the CDN resource.\n\nPossible values:\n- **true** - Origin shield is active.\n- **false** - Origin shield is not active.",
				Computed:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"shield_routing_map": schema.Int64Attribute{
				Description:   "Defines whether the origin shield with a dynamic location is enabled for the CDN resource.\n\nTo manage origin shielding, you must contact customer support.",
				Computed:      true,
				PlanModifiers: []planmodifier.Int64{planmodifiers.Int64UseStateForUnknownInclNull()},
			},
			"shielded": schema.BoolAttribute{
				Description:   "Defines whether origin shielding feature is enabled for the resource.\n\nPossible values:\n- **true** - Origin shielding is enabled.\n- **false** - Origin shielding is disabled.",
				Computed:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"suspend_date": schema.StringAttribute{
				Description:   "Date when the CDN resource was suspended automatically if there is no traffic on it for 90 days.\n\nNot specified if the resource was not stopped due to lack of traffic.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{planmodifiers.StringUseStateForUnknownInclNull()},
			},
			"suspended": schema.BoolAttribute{
				Description:   "Defines whether the CDN resource has been automatically suspended because there was no traffic on it for 90 days.\n\nPossible values:\n- **true** - CDN resource is currently automatically suspended.\n- **false** - CDN resource is not automatically suspended.\n\nYou can enable CDN resource using the `active` field. If there is no traffic on the CDN resource within seven days following activation, it will be suspended again.\n\nTo avoid CDN resource suspension due to no traffic, contact technical support.",
				Computed:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"vp_enabled": schema.BoolAttribute{
				Description:   "Defines whether the CDN resource is integrated with the Streaming Platform.\n\nPossible values:\n- **true** - CDN resource is configured for Streaming Platform. Changing resource settings can affect its operation.\n- **false** - CDN resource is not configured for Streaming Platform.",
				Computed:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"waap_domain_id": schema.StringAttribute{
				Description:   "The ID of the associated WAAP domain.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{planmodifiers.StringUseStateForUnknownInclNull()},
			},
			"rules": schema.ListAttribute{
				Description:   "Rules configured for the CDN resource.",
				Computed:      true,
				CustomType:    customfield.NewListType[jsontypes.Normalized](ctx),
				ElementType:   jsontypes.NormalizedType{},
				PlanModifiers: []planmodifier.List{listplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *CDNResourceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *CDNResourceResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
