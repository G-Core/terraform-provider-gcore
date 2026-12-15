// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package waap_domain_policy

import (
	"context"

	"github.com/G-Core/gcore-go/packages/param"
	"github.com/G-Core/gcore-go/waap"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type WaapDomainPolicyDataSourceModel struct {
	ID        types.String                              `tfsdk:"id" path:"policy_id,computed"`
	PolicyID  types.String                              `tfsdk:"policy_id" path:"policy_id,optional"`
	DomainID  types.Int64                               `tfsdk:"domain_id" path:"domain_id,required"`
	Mode      types.Bool                                `tfsdk:"mode" json:"mode,computed"`
	FindOneBy *WaapDomainPolicyFindOneByDataSourceModel `tfsdk:"find_one_by"`
}

func (m *WaapDomainPolicyDataSourceModel) toReadParams(_ context.Context) (params waap.DomainPolicyGetParams, diags diag.Diagnostics) {
	params = waap.DomainPolicyGetParams{
		DomainID: m.DomainID.ValueInt64(),
	}

	return
}

func (m *WaapDomainPolicyDataSourceModel) toListParams(_ context.Context) (params waap.DomainPolicyListParams, diags diag.Diagnostics) {
	params = waap.DomainPolicyListParams{}

	if !m.FindOneBy.RuleSetID.IsNull() {
		params.RuleSetID = param.NewOpt(m.FindOneBy.RuleSetID.ValueInt64())
	}

	return
}

type WaapDomainPolicyFindOneByDataSourceModel struct {
	RuleSetID types.Int64 `tfsdk:"rule_set_id" query:"rule_set_id,optional"`
}
