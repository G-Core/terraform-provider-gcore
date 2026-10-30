// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cdn_certificate

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
)

var _ datasource.DataSourceWithConfigValidators = (*CDNCertificateDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "CDN SSL certificates enable HTTPS content delivery, supporting both uploaded certificates and automated Let's Encrypt provisioning.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Computed: true,
			},
			"ssl_id": schema.Int64Attribute{
				Optional: true,
			},
			"automated": schema.BoolAttribute{
				Description: "How the SSL certificate was issued.\n\nPossible values:\n- **true** - Certificate was issued automatically.\n- **false** - Certificate was added by a user.",
				Computed:    true,
			},
			"cert_issuer": schema.StringAttribute{
				Description: "Name of the certification center issued the SSL certificate.",
				Computed:    true,
			},
			"cert_subject_alt": schema.StringAttribute{
				Description: "Alternative domain names that the SSL certificate secures.",
				Computed:    true,
			},
			"cert_subject_cn": schema.StringAttribute{
				Description: "Domain name that the SSL certificate secures.",
				Computed:    true,
			},
			"deleted": schema.BoolAttribute{
				Description:        "Defines whether the certificate has been deleted.\n\nPossible values:\n- **true** - Certificate has been deleted.\n- **false** - Certificate has not been deleted.",
				Computed:           true,
				DeprecationMessage: "This attribute is deprecated.",
			},
			"has_related_resources": schema.BoolAttribute{
				Description: "Defines whether the SSL certificate is used by a CDN resource or an alias.\n\nPossible values:\n- **true** - Certificate is used by a CDN resource or an alias.\n- **false** - Certificate is not used by a CDN resource or an alias.",
				Computed:    true,
			},
			"name": schema.StringAttribute{
				Description: "SSL certificate name.",
				Computed:    true,
			},
			"ssl_certificate_chain": schema.StringAttribute{
				Description: "Parameter is **deprecated**.",
				Computed:    true,
			},
			"validity_not_after": schema.StringAttribute{
				Description: "Date when certificate become untrusted (ISO 8601/RFC 3339 format, UTC.)",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"validity_not_before": schema.StringAttribute{
				Description: "Date when certificate become valid (ISO 8601/RFC 3339 format, UTC.)",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"find_one_by": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"automated": schema.BoolAttribute{
						Description: "How the SSL certificate was issued.\n\nPossible values:\n- **true** – Certificate was issued automatically.\n- **false** – Certificate was added by a user.",
						Optional:    true,
					},
					"resource_id": schema.Int64Attribute{
						Description: "CDN resource ID for which certificates are requested.",
						Optional:    true,
					},
					"validity_not_after_lte": schema.StringAttribute{
						Description: "Date and time when the certificate become untrusted (ISO 8601/RFC 3339 format, UTC.)\n\nResponse will contain only certificates valid until the specified time.",
						Optional:    true,
						CustomType:  timetypes.RFC3339Type{},
					},
				},
			},
		},
	}
}

func (d *CDNCertificateDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *CDNCertificateDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(path.MatchRoot("ssl_id"), path.MatchRoot("find_one_by")),
	}
}
