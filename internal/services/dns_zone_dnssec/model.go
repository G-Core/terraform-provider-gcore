// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package dns_zone_dnssec

import (
	"github.com/G-Core/terraform-provider-gcore/internal/apijson"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type DNSZoneDnssecModel struct {
	ID              types.String `tfsdk:"id" json:"-,computed"`
	Name            types.String `tfsdk:"name" path:"name,required"`
	Enabled         types.Bool   `tfsdk:"enabled" json:"enabled,required"`
	Algorithm       types.String `tfsdk:"algorithm" json:"algorithm,computed"`
	Digest          types.String `tfsdk:"digest" json:"digest,computed"`
	DigestAlgorithm types.String `tfsdk:"digest_algorithm" json:"digest_algorithm,computed"`
	DigestType      types.String `tfsdk:"digest_type" json:"digest_type,computed"`
	Ds              types.String `tfsdk:"ds" json:"ds,computed"`
	Flags           types.Int64  `tfsdk:"flags" json:"flags,computed"`
	KeyTag          types.Int64  `tfsdk:"key_tag" json:"key_tag,computed"`
	KeyType         types.String `tfsdk:"key_type" json:"key_type,computed"`
	PublicKey       types.String `tfsdk:"public_key" json:"public_key,computed"`
}

func (m DNSZoneDnssecModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m DNSZoneDnssecModel) MarshalJSONForUpdate(state DNSZoneDnssecModel) (data []byte, err error) {
	return apijson.MarshalForPatch(m, state)
}
