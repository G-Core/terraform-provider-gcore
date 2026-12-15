// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cdn_certificate

import (
	"github.com/G-Core/terraform-provider-gcore/internal/apijson"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type CDNCertificateModel struct {
	SslID                 types.Int64       `tfsdk:"ssl_id" path:"ssl_id,computed"`
	Name                  types.String      `tfsdk:"name" json:"name,required"`
	Automated             types.Bool        `tfsdk:"automated" json:"automated,computed_optional"`
	SslCertificate        types.String      `tfsdk:"ssl_certificate_wo" json:"sslCertificate,optional,no_refresh"`
	SslPrivateKey         types.String      `tfsdk:"ssl_private_key_wo" json:"sslPrivateKey,optional,no_refresh"`
	SslCertificateVersion types.Int64       `tfsdk:"ssl_certificate_wo_version"`
	ValidateRootCa        types.Bool        `tfsdk:"validate_root_ca" json:"validate_root_ca,computed_optional,no_refresh"`
	CertIssuer            types.String      `tfsdk:"cert_issuer" json:"cert_issuer,computed"`
	CertSubjectAlt        types.String      `tfsdk:"cert_subject_alt" json:"cert_subject_alt,computed"`
	CertSubjectCn         types.String      `tfsdk:"cert_subject_cn" json:"cert_subject_cn,computed"`
	Deleted               types.Bool        `tfsdk:"deleted" json:"deleted,computed"`
	HasRelatedResources   types.Bool        `tfsdk:"has_related_resources" json:"hasRelatedResources,computed"`
	ID                    types.Int64       `tfsdk:"id" json:"id,computed"`
	SslCertificateChain   types.String      `tfsdk:"ssl_certificate_chain" json:"sslCertificateChain,computed"`
	ValidityNotAfter      timetypes.RFC3339 `tfsdk:"validity_not_after" json:"validity_not_after,computed" format:"date-time"`
	ValidityNotBefore     timetypes.RFC3339 `tfsdk:"validity_not_before" json:"validity_not_before,computed" format:"date-time"`
}

func (m CDNCertificateModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m CDNCertificateModel) MarshalJSONForUpdate(state CDNCertificateModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}
