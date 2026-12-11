// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_k8s_version

import (
	"context"

	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/gcore-go/packages/param"
	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type CloudK8SVersionsResultsListDataSourceEnvelope struct {
	Results customfield.NestedObjectList[CloudK8SVersionsItemsDataSourceModel] `json:"results,computed"`
}

type CloudK8SVersionsDataSourceModel struct {
	ProjectID types.Int64                                                        `tfsdk:"project_id" path:"project_id,optional"`
	RegionID  types.Int64                                                        `tfsdk:"region_id" path:"region_id,optional"`
	MaxItems  types.Int64                                                        `tfsdk:"max_items"`
	Items     customfield.NestedObjectList[CloudK8SVersionsItemsDataSourceModel] `tfsdk:"items"`
}

func (m *CloudK8SVersionsDataSourceModel) toListParams(_ context.Context) (params cloud.K8SVersionListParams, diags diag.Diagnostics) {
	params = cloud.K8SVersionListParams{}

	if !m.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(m.ProjectID.ValueInt64())
	}
	if !m.RegionID.IsNull() {
		params.RegionID = param.NewOpt(m.RegionID.ValueInt64())
	}

	return
}

type CloudK8SVersionsItemsDataSourceModel struct {
	Version types.String `tfsdk:"version" json:"version,computed"`
}
