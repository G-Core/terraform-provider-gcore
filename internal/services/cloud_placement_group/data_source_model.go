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

type CloudPlacementGroupDataSourceModel struct {
	ID               types.String                                                          `tfsdk:"id" path:"placement_group_id,computed"`
	PlacementGroupID types.String                                                          `tfsdk:"placement_group_id" path:"placement_group_id,optional"`
	ProjectID        types.Int64                                                           `tfsdk:"project_id" path:"project_id,required"`
	CreatedAt        timetypes.RFC3339                                                     `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Name             types.String                                                          `tfsdk:"name" json:"name,computed"`
	Policy           types.String                                                          `tfsdk:"policy" json:"policy,computed"`
	RegionID         types.Int64                                                           `tfsdk:"region_id" json:"region_id,computed"`
	UpdatedAt        timetypes.RFC3339                                                     `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	MemberIDs        customfield.List[types.String]                                        `tfsdk:"member_ids" json:"member_ids,computed"`
	ManagedBy        customfield.NestedObject[CloudPlacementGroupManagedByDataSourceModel] `tfsdk:"managed_by" json:"managed_by,computed"`
	FindOneBy        *CloudPlacementGroupFindOneByDataSourceModel                          `tfsdk:"find_one_by"`
}

func (m *CloudPlacementGroupDataSourceModel) toReadParams(_ context.Context) (params cloud.PlacementGroupGetParams, diags diag.Diagnostics) {
	params = cloud.PlacementGroupGetParams{}

	if !m.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(m.ProjectID.ValueInt64())
	}

	return
}

func (m *CloudPlacementGroupDataSourceModel) toListParams(_ context.Context) (params cloud.PlacementGroupListParams, diags diag.Diagnostics) {
	mFindOneByIDs := []string{}
	if m.FindOneBy.IDs != nil {
		for _, item := range *m.FindOneBy.IDs {
			mFindOneByIDs = append(mFindOneByIDs, item.ValueString())
		}
	}
	mFindOneByMemberIDs := []string{}
	if m.FindOneBy.MemberIDs != nil {
		for _, item := range *m.FindOneBy.MemberIDs {
			mFindOneByMemberIDs = append(mFindOneByMemberIDs, item.ValueString())
		}
	}
	mFindOneByPolicies := []string{}
	if m.FindOneBy.Policies != nil {
		for _, item := range *m.FindOneBy.Policies {
			mFindOneByPolicies = append(mFindOneByPolicies, string(item.ValueString()))
		}
	}
	mFindOneByRegionIDs := []int64{}
	if m.FindOneBy.RegionIDs != nil {
		for _, item := range *m.FindOneBy.RegionIDs {
			mFindOneByRegionIDs = append(mFindOneByRegionIDs, item.ValueInt64())
		}
	}

	params = cloud.PlacementGroupListParams{
		IDs:       mFindOneByIDs,
		MemberIDs: mFindOneByMemberIDs,
		Policies:  mFindOneByPolicies,
		RegionIDs: mFindOneByRegionIDs,
	}

	if !m.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(m.ProjectID.ValueInt64())
	}
	if !m.FindOneBy.Managed.IsNull() {
		params.Managed = param.NewOpt(m.FindOneBy.Managed.ValueBool())
	}
	if !m.FindOneBy.ManagedBy.IsNull() {
		params.ManagedBy = cloud.PlacementGroupListParamsManagedBy(m.FindOneBy.ManagedBy.ValueString())
	}
	if m.FindOneBy.Name != nil {
		paramsName := cloud.PlacementGroupListParamsName{}
		mFindOneByNameContains := []string{}
		if m.FindOneBy.Name.Contains != nil {
			for _, item := range *m.FindOneBy.Name.Contains {
				if !item.IsNull() {
					mFindOneByNameContains = append(mFindOneByNameContains, item.ValueString())
				}
			}
		}
		paramsName.Contains = mFindOneByNameContains
		mFindOneByNameExact := []string{}
		if m.FindOneBy.Name.Exact != nil {
			for _, item := range *m.FindOneBy.Name.Exact {
				if !item.IsNull() {
					mFindOneByNameExact = append(mFindOneByNameExact, item.ValueString())
				}
			}
		}
		paramsName.Exact = mFindOneByNameExact
		mFindOneByNamePrefix := []string{}
		if m.FindOneBy.Name.Prefix != nil {
			for _, item := range *m.FindOneBy.Name.Prefix {
				if !item.IsNull() {
					mFindOneByNamePrefix = append(mFindOneByNamePrefix, item.ValueString())
				}
			}
		}
		paramsName.Prefix = mFindOneByNamePrefix
		mFindOneByNameSuffix := []string{}
		if m.FindOneBy.Name.Suffix != nil {
			for _, item := range *m.FindOneBy.Name.Suffix {
				if !item.IsNull() {
					mFindOneByNameSuffix = append(mFindOneByNameSuffix, item.ValueString())
				}
			}
		}
		paramsName.Suffix = mFindOneByNameSuffix
		params.Name = paramsName
	}
	if !m.FindOneBy.OrderBy.IsNull() {
		params.OrderBy = cloud.PlacementGroupListParamsOrderBy(m.FindOneBy.OrderBy.ValueString())
	}

	return
}

type CloudPlacementGroupManagedByDataSourceModel struct {
	Type types.String `tfsdk:"type" json:"type,computed"`
}

type CloudPlacementGroupFindOneByDataSourceModel struct {
	IDs       *[]types.String                          `tfsdk:"ids" query:"ids,optional"`
	Managed   types.Bool                               `tfsdk:"managed" query:"managed,optional"`
	ManagedBy types.String                             `tfsdk:"managed_by" query:"managed_by,optional"`
	MemberIDs *[]types.String                          `tfsdk:"member_ids" query:"member_ids,optional"`
	Name      *CloudPlacementGroupsNameDataSourceModel `tfsdk:"name" query:"name,optional"`
	OrderBy   types.String                             `tfsdk:"order_by" query:"order_by,computed_optional"`
	Policies  *[]types.String                          `tfsdk:"policies" query:"policies,optional"`
	RegionIDs *[]types.Int64                           `tfsdk:"region_ids" query:"region_ids,optional"`
}
