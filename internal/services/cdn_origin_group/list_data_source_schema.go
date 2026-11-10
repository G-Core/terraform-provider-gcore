// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cdn_origin_group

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

var _ datasource.DataSourceWithConfigValidators = (*CDNOriginGroupsDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "CDN origin groups aggregate one or more origin servers with failover and load balancing for content delivery.",
		Attributes: map[string]schema.Attribute{
			"has_related_resources": schema.BoolAttribute{
				Description: "Defines whether the origin group has related CDN resources.\n\nPossible values:\n- **true** – Origin group has related CDN resources.\n- **false** – Origin group does not have related CDN resources.",
				Optional:    true,
			},
			"name": schema.StringAttribute{
				Description: "Origin group name.",
				Optional:    true,
			},
			"sources": schema.StringAttribute{
				Description: "Origin sources (IP addresses or domains) in the origin group.",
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
				CustomType:  customfield.NewNestedObjectListType[CDNOriginGroupsItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.Int64Attribute{
							Description: "Origin group ID.",
							Computed:    true,
						},
						"name": schema.StringAttribute{
							Description: "Origin group name.",
							Computed:    true,
						},
						"sources": schema.SetNestedAttribute{
							Description: "List of origin sources in the origin group. Each entry can be a host origin or an S3 origin.\n\nHost origins have a `source` field with the hostname or IP. S3 origins have `origin_type: s3`\nand a `config` object with S3 credentials or a Gcore Object Storage binding. Both types can\nbe mixed in the same origin group.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectSetType[CDNOriginGroupsSourcesDataSourceModel](ctx),
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"source": schema.StringAttribute{
										Description: "IP address or domain name of the origin and the port, if custom port is used.",
										Computed:    true,
									},
									"backup": schema.BoolAttribute{
										Description: "Defines whether the origin is a backup, meaning that it will not be used until one of active origins become unavailable.\n\nPossible values:\n- **true** - Origin is a backup.\n- **false** - Origin is not a backup.",
										Computed:    true,
									},
									"enabled": schema.BoolAttribute{
										Description: "Enables or disables an origin source in the origin group.\n\nPossible values:\n- **true** - Origin is enabled and the CDN uses it to pull content.\n- **false** - Origin is disabled and the CDN does not use it to pull content.\n\nOrigin group must contain at least one enabled origin.",
										Computed:    true,
									},
									"host_header_override": schema.StringAttribute{
										Description: "Per-origin Host header override. When set, the CDN sends this value as the Host header when\nrequesting content from this origin instead of the default.\n\nNot accepted for an origin bound to a Gcore Object Storage (`s3_type` is `gcore`): any\nnon-null value is rejected, and the field is returned as `null` for such origins.",
										Computed:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "S3 storage configuration. Required when `origin_type` is `s3`.\n\nTo use your Gcore Object Storage as the origin, set `s3_type` to `gcore` and send only\n`storage_id` and `s3_bucket_name`. The CDN configures the connection for you, and the\nresponse returns only `s3_type`, `storage_id`, `s3_bucket_name` and `s3_auth_type`. For\nsuch an origin:\n- The CDN pulls content over HTTPS, regardless of the resource's `originProtocol`.\n- The CDN has read-only access to the bucket.\n- The CDN manages the Host header sent to the storage, so `host_header_override` is not\n  accepted and is returned as `null`.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectType[CDNOriginGroupsSourcesConfigDataSourceModel](ctx),
										Attributes: map[string]schema.Attribute{
											"s3_bucket_name": schema.StringAttribute{
												Description: "S3 bucket name.\n\nRestrictions:\n- If `s3_type` is `amazon`: from 3 to 63 lowercase Latin letters (a-z), numbers (0-9),\n  dots and dashes; must start and end with a letter or number, must not contain two\n  dots in a row, and must not be formatted as an IP address.\n- If `s3_type` is `other`: Latin letters (A-Z, a-z), numbers (0-9), dots, dashes,\n  underscores and colons.\n- If `s3_type` is `gcore`: Latin letters (A-Z, a-z), numbers (0-9), dots, dashes and\n  underscores. The bucket must exist in the selected storage.",
												Computed:    true,
											},
											"s3_type": schema.StringAttribute{
												Description: "Storage type compatible with S3.\n\nPossible values:\n- **amazon** - AWS S3 storage.\n- **other** - Other (not AWS) S3 compatible storage.\n- **gcore** - Your Gcore Object Storage. Select the storage and bucket, and the CDN\n  configures the connection.\nAvailable values: \"amazon\", \"other\", \"gcore\".",
												Computed:    true,
												Validators: []validator.String{
													stringvalidator.OneOfCaseInsensitive(
														"amazon",
														"other",
														"gcore",
													),
												},
											},
											"s3_access_key_id": schema.StringAttribute{
												Description: "Access key ID for the S3 account. Masked as `SECRET_VALUE` in responses.\n\nThe parameter is required if `s3_type` is `amazon` or `other`. Not allowed if\n`s3_type` is `gcore`: the CDN fills it and does not return it.\n\nRestrictions:\n- Latin letters (A-Z, a-z), numbers (0-9), colon, dash, and underscore.\n- From 4 to 255 characters.",
												Computed:    true,
											},
											"s3_auth_type": schema.StringAttribute{
												Description: "S3 authentication type.",
												Computed:    true,
											},
											"s3_region": schema.StringAttribute{
												Description: "S3 storage region.\n\nThe parameter is required if `s3_type` is `amazon`. Not allowed if `s3_type` is\n`gcore`: the CDN fills it and does not return it.",
												Computed:    true,
											},
											"s3_secret_access_key": schema.StringAttribute{
												Description: "Secret access key for the S3 account. Masked as `SECRET_VALUE` in responses.\n\nThe parameter is required if `s3_type` is `amazon` or `other`. Not allowed if\n`s3_type` is `gcore`: the CDN fills it and does not return it.\n\nRestrictions:\n- Latin letters (A-Z, a-z), numbers (0-9), pluses, slashes, dashes, colons and underscores.\n- From 16 to 255 characters.",
												Computed:    true,
											},
											"s3_storage_hostname": schema.StringAttribute{
												Description: "S3 storage hostname.\n\nThe parameter is required if `s3_type` is `other`. Not allowed if `s3_type` is\n`gcore`: the CDN fills it and does not return it.\n\nA hostname or an IPv4 address, optionally followed by a colon and a port from 1 to\n65535. IPv6 addresses are not supported.\n\nMust be a public address: private and reserved IP addresses, `localhost`, and hostnames that resolve to them are rejected.",
												Computed:    true,
											},
											"storage_id": schema.Int64Attribute{
												Description: "ID of your Gcore Object Storage.\n\nThe parameter is required if `s3_type` is `gcore`, and not allowed otherwise. The\nstorage must be active and of the Standard type.",
												Computed:    true,
												Validators: []validator.Int64{
													int64validator.AtLeast(1),
												},
											},
											"app_id": schema.StringAttribute{
												Description: "ID of the FastEdge application served as origin (string, matching the existing\nfastedge option's convention). The CDN dispatches requests to the local FastEdge runtime\non the edge node using this identifier. The application must be in your account, be\nenabled, and have `wasi-http` API type.",
												Computed:    true,
											},
										},
									},
									"origin_type": schema.StringAttribute{
										Description: "Origin type. Present in responses for S3 and FastEdge sources.\n\nPossible values:\n- **host** - A source server or endpoint from which content is fetched.\n- **s3** - S3 storage with either AWS v4 authentication or public access.\n- **fastedge** - A FastEdge application served directly from the local FastEdge runtime on the edge node, identified by `app_id`.\nAvailable values: \"host\", \"s3\", \"fastedge\".",
										Computed:    true,
										Validators: []validator.String{
											stringvalidator.OneOfCaseInsensitive(
												"host",
												"s3",
												"fastedge",
											),
										},
									},
								},
							},
						},
						"auth_type": schema.StringAttribute{
							Description:        "**Deprecated.** No longer necessary. Defaults to `none`.\n\nOrigin authentication type.\n\nPossible values:\n- **none** - Used for public origins.\n- **awsSignatureV4** - Used for S3 storage.",
							Computed:           true,
							DeprecationMessage: "This attribute is deprecated.",
						},
						"has_related_resources": schema.BoolAttribute{
							Description: "Defines whether the origin group has related CDN resources.\n\nPossible values:\n- **true** - Origin group has related CDN resources.\n- **false** - Origin group does not have related CDN resources.",
							Computed:    true,
						},
						"path": schema.StringAttribute{
							Description:        "**Deprecated.** No longer necessary. Omit this field and the default origin path behavior will be used.\n\nOrigin path prefix.",
							Computed:           true,
							DeprecationMessage: "This attribute is deprecated.",
						},
						"proxy_next_upstream": schema.ListAttribute{
							Description: "Defines cases when the request should be passed on to the next origin.\n\nPossible values:\n- **error** - an error occurred while establishing a connection with the origin, passing a request to it, or reading the response header\n- **timeout** - a timeout has occurred while establishing a connection with the origin, passing a request to it, or reading the response header\n- **`invalid_header`** - a origin returned an empty or invalid response\n- **`http_403`** - a origin returned a response with the code 403\n- **`http_404`** - a origin returned a response with the code 404\n- **`http_429`** - a origin returned a response with the code 429\n- **`http_500`** - a origin returned a response with the code 500\n- **`http_502`** - a origin returned a response with the code 502\n- **`http_503`** - a origin returned a response with the code 503\n- **`http_504`** - a origin returned a response with the code 504",
							Computed:    true,
							CustomType:  customfield.NewListType[types.String](ctx),
							ElementType: types.StringType,
						},
						"use_next": schema.BoolAttribute{
							Description: "Defines whether to use the next origin from the origin group if origin responds with the cases specified in `proxy_next_upstream`.\nIf you enable it, you must specify cases in `proxy_next_upstream`.\n\nPossible values:\n- **true** - Option is enabled.\n- **false** - Option is disabled.",
							Computed:    true,
						},
						"auth": schema.SingleNestedAttribute{
							Description:        "**Deprecated.** To create S3 origins, configure them directly in sources with `origin_type` and `config` instead.\n\nCredentials to access the private bucket.",
							Computed:           true,
							DeprecationMessage: "This attribute is deprecated.",
							CustomType:         customfield.NewNestedObjectType[CDNOriginGroupsAuthDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"s3_access_key_id": schema.StringAttribute{
									Description: "Access key ID for the S3 account.\n\nRestrictions:\n- Latin letters (A-Z, a-z), numbers (0-9), colon, dash, and underscore.\n- From 4 to 255 characters.",
									Computed:    true,
								},
								"s3_bucket_name": schema.StringAttribute{
									Description: "S3 bucket name.\n\nRestrictions:\n- If \"s3_type\": amazon, from 3 to 63 lowercase Latin letters (a-z), numbers (0-9), dots\n  and dashes; must start and end with a letter or number, must not contain two dots in\n  a row, and must not be formatted as an IP address.\n- If \"s3_type\": other, Latin letters (A-Z, a-z), numbers (0-9), dots, dashes,\n  underscores and colons.",
									Computed:    true,
								},
								"s3_secret_access_key": schema.StringAttribute{
									Description: "Secret access key for the S3 account.\n\nRestrictions:\n- Latin letters (A-Z, a-z), numbers (0-9), pluses, slashes, dashes, colons and underscores.\n- From 16 to 255 characters.",
									Computed:    true,
								},
								"s3_type": schema.StringAttribute{
									Description: "Storage type compatible with S3.\n\nPossible values:\n- **amazon** – AWS S3 storage.\n- **other** – Other (not AWS) S3 compatible storage.",
									Computed:    true,
								},
								"s3_region": schema.StringAttribute{
									Description: "S3 storage region.\n\nThe parameter is required, if \"s3_type\": amazon.",
									Computed:    true,
								},
								"s3_storage_hostname": schema.StringAttribute{
									Description: "S3 storage hostname.\n\nThe parameter is required, if \"s3_type\": other.\n\nA hostname or an IPv4 address, optionally followed by a colon and a port from 1 to\n65535. IPv6 addresses are not supported.\n\nMust be a public address: private and reserved IP addresses, `localhost`, and hostnames that resolve to them are rejected.",
									Computed:    true,
								},
							},
						},
					},
				},
			},
		},
	}
}

func (d *CDNOriginGroupsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *CDNOriginGroupsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
