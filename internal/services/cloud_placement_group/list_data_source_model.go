// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_placement_group

import (
	"context"

	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/gcore-go/packages/param"
	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type CloudPlacementGroupsResultsListDataSourceEnvelope struct {
	Results customfield.NestedObjectList[CloudPlacementGroupsItemsDataSourceModel] `json:"results,computed"`
}

type CloudPlacementGroupsDataSourceModel struct {
	ProjectID types.Int64                                                            `tfsdk:"project_id" path:"project_id,optional"`
	Managed   types.Bool                                                             `tfsdk:"managed" query:"managed,optional"`
	ManagedBy types.String                                                           `tfsdk:"managed_by" query:"managed_by,optional"`
	IDs       *[]types.String                                                        `tfsdk:"ids" query:"ids,optional"`
	MemberIDs *[]types.String                                                        `tfsdk:"member_ids" query:"member_ids,optional"`
	Policies  *[]types.String                                                        `tfsdk:"policies" query:"policies,optional"`
	RegionIDs *[]types.Int64                                                         `tfsdk:"region_ids" query:"region_ids,optional"`
	Name      *CloudPlacementGroupsNameDataSourceModel                               `tfsdk:"name" query:"name,optional"`
	OrderBy   types.String                                                           `tfsdk:"order_by" query:"order_by,computed_optional"`
	MaxItems  types.Int64                                                            `tfsdk:"max_items"`
	Items     customfield.NestedObjectList[CloudPlacementGroupsItemsDataSourceModel] `tfsdk:"items"`
}

func (m *CloudPlacementGroupsDataSourceModel) toListParams(_ context.Context) (params cloud.PlacementGroupListParams, diags diag.Diagnostics) {
	mIDs := []string{}
	if m.IDs != nil {
		for _, item := range *m.IDs {
			mIDs = append(mIDs, item.ValueString())
		}
	}
	mMemberIDs := []string{}
	if m.MemberIDs != nil {
		for _, item := range *m.MemberIDs {
			mMemberIDs = append(mMemberIDs, item.ValueString())
		}
	}
	mPolicies := []string{}
	if m.Policies != nil {
		for _, item := range *m.Policies {
			mPolicies = append(mPolicies, string(item.ValueString()))
		}
	}
	mRegionIDs := []int64{}
	if m.RegionIDs != nil {
		for _, item := range *m.RegionIDs {
			mRegionIDs = append(mRegionIDs, item.ValueInt64())
		}
	}

	params = cloud.PlacementGroupListParams{
		IDs:       mIDs,
		MemberIDs: mMemberIDs,
		Policies:  mPolicies,
		RegionIDs: mRegionIDs,
	}

	if !m.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(m.ProjectID.ValueInt64())
	}
	if !m.Managed.IsNull() {
		params.Managed = param.NewOpt(m.Managed.ValueBool())
	}
	if !m.ManagedBy.IsNull() {
		params.ManagedBy = cloud.PlacementGroupListParamsManagedBy(m.ManagedBy.ValueString())
	}
	if m.Name != nil {
		paramsName := cloud.PlacementGroupListParamsName{}
		mNameContains := []string{}
		if m.Name.Contains != nil {
			for _, item := range *m.Name.Contains {
				if !item.IsNull() {
					mNameContains = append(mNameContains, item.ValueString())
				}
			}
		}
		paramsName.Contains = mNameContains
		mNameExact := []string{}
		if m.Name.Exact != nil {
			for _, item := range *m.Name.Exact {
				if !item.IsNull() {
					mNameExact = append(mNameExact, item.ValueString())
				}
			}
		}
		paramsName.Exact = mNameExact
		mNamePrefix := []string{}
		if m.Name.Prefix != nil {
			for _, item := range *m.Name.Prefix {
				if !item.IsNull() {
					mNamePrefix = append(mNamePrefix, item.ValueString())
				}
			}
		}
		paramsName.Prefix = mNamePrefix
		mNameSuffix := []string{}
		if m.Name.Suffix != nil {
			for _, item := range *m.Name.Suffix {
				if !item.IsNull() {
					mNameSuffix = append(mNameSuffix, item.ValueString())
				}
			}
		}
		paramsName.Suffix = mNameSuffix
		params.Name = paramsName
	}
	if !m.OrderBy.IsNull() {
		params.OrderBy = cloud.PlacementGroupListParamsOrderBy(m.OrderBy.ValueString())
	}

	return
}

type CloudPlacementGroupsNameDataSourceModel struct {
	Contains *[]types.String `tfsdk:"contains" json:"contains,optional"`
	Exact    *[]types.String `tfsdk:"exact" json:"exact,optional"`
	Prefix   *[]types.String `tfsdk:"prefix" json:"prefix,optional"`
	Suffix   *[]types.String `tfsdk:"suffix" json:"suffix,optional"`
}

type CloudPlacementGroupsItemsDataSourceModel struct {
	ID        types.String                                                           `tfsdk:"id" json:"id,computed"`
	CreatedAt timetypes.RFC3339                                                      `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	ManagedBy customfield.NestedObject[CloudPlacementGroupsManagedByDataSourceModel] `tfsdk:"managed_by" json:"managed_by,computed"`
	MemberIDs customfield.List[types.String]                                         `tfsdk:"member_ids" json:"member_ids,computed"`
	Name      types.String                                                           `tfsdk:"name" json:"name,computed"`
	Policy    types.String                                                           `tfsdk:"policy" json:"policy,computed"`
	RegionID  types.Int64                                                            `tfsdk:"region_id" json:"region_id,computed"`
	UpdatedAt timetypes.RFC3339                                                      `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
}

type CloudPlacementGroupsManagedByDataSourceModel struct {
	Type types.String `tfsdk:"type" json:"type,computed"`
}
