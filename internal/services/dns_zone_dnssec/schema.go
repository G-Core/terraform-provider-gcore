// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package dns_zone_dnssec

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

var _ resource.ResourceWithConfigValidators = (*DNSZoneDnssecResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "DNSSEC signs a zone's records. Turning it on creates the signing keys and the DS record to publish at the registrar.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown(), stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown(), stringplanmodifier.RequiresReplace()},
			},
			"enabled": schema.BoolAttribute{
				Description: "Whether DNSSEC is turned on for the zone.",
				Required:    true,
			},
			"algorithm": schema.StringAttribute{
				Description: "Specifies the algorithm used for the key.",
				Computed:    true,
			},
			"digest": schema.StringAttribute{
				Description: "Represents the hashed value of the DS record.",
				Computed:    true,
			},
			"digest_algorithm": schema.StringAttribute{
				Description: "Specifies the algorithm used to generate the digest.",
				Computed:    true,
			},
			"digest_type": schema.StringAttribute{
				Description: "Specifies the type of the digest algorithm used.",
				Computed:    true,
			},
			"ds": schema.StringAttribute{
				Description: "Represents the complete DS record.",
				Computed:    true,
			},
			"flags": schema.Int64Attribute{
				Description: "Represents the flag for DNSSEC record.",
				Computed:    true,
			},
			"key_tag": schema.Int64Attribute{
				Description: "Represents the identifier of the DNSKEY record.",
				Computed:    true,
			},
			"key_type": schema.StringAttribute{
				Description: "Specifies the type of the key used in the algorithm.",
				Computed:    true,
			},
			"public_key": schema.StringAttribute{
				Description: "Represents the public key used in the DS record.",
				Computed:    true,
			},
		},
	}
}

func (r *DNSZoneDnssecResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *DNSZoneDnssecResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
