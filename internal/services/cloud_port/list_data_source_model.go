// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_port

import (
	"context"

	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/gcore-go/packages/param"
	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type CloudPortsResultsListDataSourceEnvelope struct {
	Results customfield.NestedObjectList[CloudPortsItemsDataSourceModel] `json:"results,computed"`
}

type CloudPortsDataSourceModel struct {
	ProjectID               types.Int64                                                  `tfsdk:"project_id" path:"project_id,required"`
	Attached                types.Bool                                                   `tfsdk:"attached" query:"attached,optional"`
	Managed                 types.Bool                                                   `tfsdk:"managed" query:"managed,optional"`
	ManagedBy               types.String                                                 `tfsdk:"managed_by" query:"managed_by,optional"`
	Public                  types.Bool                                                   `tfsdk:"public" query:"public,optional"`
	AttachedToResourceIDs   *[]types.String                                              `tfsdk:"attached_to_resource_ids" query:"attached_to_resource_ids,optional"`
	AttachedToResourceTypes *[]types.String                                              `tfsdk:"attached_to_resource_types" query:"attached_to_resource_types,optional"`
	IDs                     *[]types.String                                              `tfsdk:"ids" query:"ids,optional"`
	ManagedByResourceIDs    *[]types.String                                              `tfsdk:"managed_by_resource_ids" query:"managed_by_resource_ids,optional"`
	ManagedByResourceNames  *[]types.String                                              `tfsdk:"managed_by_resource_names" query:"managed_by_resource_names,optional"`
	NetworkIDs              *[]types.String                                              `tfsdk:"network_ids" query:"network_ids,optional"`
	RegionIDs               *[]types.Int64                                               `tfsdk:"region_ids" query:"region_ids,optional"`
	SecurityGroupIDs        *[]types.String                                              `tfsdk:"security_group_ids" query:"security_group_ids,optional"`
	SubnetIDs               *[]types.String                                              `tfsdk:"subnet_ids" query:"subnet_ids,optional"`
	Tags                    *map[string]*[]types.String                                  `tfsdk:"tags" query:"tags,optional"`
	CreatedAt               *CloudPortsCreatedAtDataSourceModel                          `tfsdk:"created_at" query:"created_at,optional"`
	IPAddress               *CloudPortsIPAddressDataSourceModel                          `tfsdk:"ip_address" query:"ip_address,optional"`
	TagKey                  *CloudPortsTagKeyDataSourceModel                             `tfsdk:"tag_key" query:"tag_key,optional"`
	TagValue                *CloudPortsTagValueDataSourceModel                           `tfsdk:"tag_value" query:"tag_value,optional"`
	UpdatedAt               *CloudPortsUpdatedAtDataSourceModel                          `tfsdk:"updated_at" query:"updated_at,optional"`
	OrderBy                 types.String                                                 `tfsdk:"order_by" query:"order_by,computed_optional"`
	MaxItems                types.Int64                                                  `tfsdk:"max_items"`
	Items                   customfield.NestedObjectList[CloudPortsItemsDataSourceModel] `tfsdk:"items"`
}

func (m *CloudPortsDataSourceModel) toListParams(_ context.Context) (params cloud.PortListParams, diags diag.Diagnostics) {
	mAttachedToResourceIDs := []string{}
	if m.AttachedToResourceIDs != nil {
		for _, item := range *m.AttachedToResourceIDs {
			mAttachedToResourceIDs = append(mAttachedToResourceIDs, item.ValueString())
		}
	}
	mAttachedToResourceTypes := []string{}
	if m.AttachedToResourceTypes != nil {
		for _, item := range *m.AttachedToResourceTypes {
			mAttachedToResourceTypes = append(mAttachedToResourceTypes, string(item.ValueString()))
		}
	}
	mIDs := []string{}
	if m.IDs != nil {
		for _, item := range *m.IDs {
			mIDs = append(mIDs, item.ValueString())
		}
	}
	mManagedByResourceIDs := []string{}
	if m.ManagedByResourceIDs != nil {
		for _, item := range *m.ManagedByResourceIDs {
			mManagedByResourceIDs = append(mManagedByResourceIDs, item.ValueString())
		}
	}
	mManagedByResourceNames := []string{}
	if m.ManagedByResourceNames != nil {
		for _, item := range *m.ManagedByResourceNames {
			mManagedByResourceNames = append(mManagedByResourceNames, item.ValueString())
		}
	}
	mNetworkIDs := []string{}
	if m.NetworkIDs != nil {
		for _, item := range *m.NetworkIDs {
			mNetworkIDs = append(mNetworkIDs, item.ValueString())
		}
	}
	mRegionIDs := []int64{}
	if m.RegionIDs != nil {
		for _, item := range *m.RegionIDs {
			mRegionIDs = append(mRegionIDs, item.ValueInt64())
		}
	}
	mSecurityGroupIDs := []string{}
	if m.SecurityGroupIDs != nil {
		for _, item := range *m.SecurityGroupIDs {
			mSecurityGroupIDs = append(mSecurityGroupIDs, item.ValueString())
		}
	}
	mSubnetIDs := []string{}
	if m.SubnetIDs != nil {
		for _, item := range *m.SubnetIDs {
			mSubnetIDs = append(mSubnetIDs, item.ValueString())
		}
	}

	params = cloud.PortListParams{
		AttachedToResourceIDs:   mAttachedToResourceIDs,
		AttachedToResourceTypes: mAttachedToResourceTypes,
		IDs:                     mIDs,
		ManagedByResourceIDs:    mManagedByResourceIDs,
		ManagedByResourceNames:  mManagedByResourceNames,
		NetworkIDs:              mNetworkIDs,
		RegionIDs:               mRegionIDs,
		SecurityGroupIDs:        mSecurityGroupIDs,
		SubnetIDs:               mSubnetIDs,
	}

	if !m.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(m.ProjectID.ValueInt64())
	}
	if !m.Attached.IsNull() {
		params.Attached = param.NewOpt(m.Attached.ValueBool())
	}
	if m.CreatedAt != nil {
		paramsCreatedAt := cloud.PortListParamsCreatedAt{}
		if !m.CreatedAt.Gt.IsNull() {
			mCreatedAtGt, errs := m.CreatedAt.Gt.ValueRFC3339Time()
			diags.Append(errs...)
			paramsCreatedAt.Gt = param.NewOpt(mCreatedAtGt)
		}
		if !m.CreatedAt.Gte.IsNull() {
			mCreatedAtGte, errs := m.CreatedAt.Gte.ValueRFC3339Time()
			diags.Append(errs...)
			paramsCreatedAt.Gte = param.NewOpt(mCreatedAtGte)
		}
		if !m.CreatedAt.Lt.IsNull() {
			mCreatedAtLt, errs := m.CreatedAt.Lt.ValueRFC3339Time()
			diags.Append(errs...)
			paramsCreatedAt.Lt = param.NewOpt(mCreatedAtLt)
		}
		if !m.CreatedAt.Lte.IsNull() {
			mCreatedAtLte, errs := m.CreatedAt.Lte.ValueRFC3339Time()
			diags.Append(errs...)
			paramsCreatedAt.Lte = param.NewOpt(mCreatedAtLte)
		}
		params.CreatedAt = paramsCreatedAt
	}
	if m.IPAddress != nil {
		paramsIPAddress := cloud.PortListParamsIPAddress{}
		mIPAddressContains := []string{}
		if m.IPAddress.Contains != nil {
			for _, item := range *m.IPAddress.Contains {
				if !item.IsNull() {
					mIPAddressContains = append(mIPAddressContains, item.ValueString())
				}
			}
		}
		paramsIPAddress.Contains = mIPAddressContains
		mIPAddressExact := []string{}
		if m.IPAddress.Exact != nil {
			for _, item := range *m.IPAddress.Exact {
				if !item.IsNull() {
					mIPAddressExact = append(mIPAddressExact, item.ValueString())
				}
			}
		}
		paramsIPAddress.Exact = mIPAddressExact
		params.IPAddress = paramsIPAddress
	}
	if !m.Managed.IsNull() {
		params.Managed = param.NewOpt(m.Managed.ValueBool())
	}
	if !m.ManagedBy.IsNull() {
		params.ManagedBy = cloud.PortListParamsManagedBy(m.ManagedBy.ValueString())
	}
	if !m.OrderBy.IsNull() {
		params.OrderBy = cloud.PortListParamsOrderBy(m.OrderBy.ValueString())
	}
	if !m.Public.IsNull() {
		params.Public = param.NewOpt(m.Public.ValueBool())
	}
	if m.TagKey != nil {
		paramsTagKey := cloud.PortListParamsTagKey{}
		mTagKeyContains := []string{}
		if m.TagKey.Contains != nil {
			for _, item := range *m.TagKey.Contains {
				if !item.IsNull() {
					mTagKeyContains = append(mTagKeyContains, item.ValueString())
				}
			}
		}
		paramsTagKey.Contains = mTagKeyContains
		mTagKeyExact := []string{}
		if m.TagKey.Exact != nil {
			for _, item := range *m.TagKey.Exact {
				if !item.IsNull() {
					mTagKeyExact = append(mTagKeyExact, item.ValueString())
				}
			}
		}
		paramsTagKey.Exact = mTagKeyExact
		mTagKeyPrefix := []string{}
		if m.TagKey.Prefix != nil {
			for _, item := range *m.TagKey.Prefix {
				if !item.IsNull() {
					mTagKeyPrefix = append(mTagKeyPrefix, item.ValueString())
				}
			}
		}
		paramsTagKey.Prefix = mTagKeyPrefix
		mTagKeySuffix := []string{}
		if m.TagKey.Suffix != nil {
			for _, item := range *m.TagKey.Suffix {
				if !item.IsNull() {
					mTagKeySuffix = append(mTagKeySuffix, item.ValueString())
				}
			}
		}
		paramsTagKey.Suffix = mTagKeySuffix
		params.TagKey = paramsTagKey
	}
	if m.TagValue != nil {
		paramsTagValue := cloud.PortListParamsTagValue{}
		mTagValueContains := []string{}
		if m.TagValue.Contains != nil {
			for _, item := range *m.TagValue.Contains {
				if !item.IsNull() {
					mTagValueContains = append(mTagValueContains, item.ValueString())
				}
			}
		}
		paramsTagValue.Contains = mTagValueContains
		mTagValueExact := []string{}
		if m.TagValue.Exact != nil {
			for _, item := range *m.TagValue.Exact {
				if !item.IsNull() {
					mTagValueExact = append(mTagValueExact, item.ValueString())
				}
			}
		}
		paramsTagValue.Exact = mTagValueExact
		mTagValuePrefix := []string{}
		if m.TagValue.Prefix != nil {
			for _, item := range *m.TagValue.Prefix {
				if !item.IsNull() {
					mTagValuePrefix = append(mTagValuePrefix, item.ValueString())
				}
			}
		}
		paramsTagValue.Prefix = mTagValuePrefix
		mTagValueSuffix := []string{}
		if m.TagValue.Suffix != nil {
			for _, item := range *m.TagValue.Suffix {
				if !item.IsNull() {
					mTagValueSuffix = append(mTagValueSuffix, item.ValueString())
				}
			}
		}
		paramsTagValue.Suffix = mTagValueSuffix
		params.TagValue = paramsTagValue
	}
	if m.Tags != nil {
		mTags := map[string][]string{}
		for key, value := range *m.Tags {
			paramsValue := []string{}
			if value != nil {
				for _, item := range *value {
					if !item.IsNull() {
						paramsValue = append(paramsValue, item.ValueString())
					}
				}
			}
			mTags[key] = paramsValue
		}
		params.Tags = mTags
	}
	if m.UpdatedAt != nil {
		paramsUpdatedAt := cloud.PortListParamsUpdatedAt{}
		if !m.UpdatedAt.Gt.IsNull() {
			mUpdatedAtGt, errs := m.UpdatedAt.Gt.ValueRFC3339Time()
			diags.Append(errs...)
			paramsUpdatedAt.Gt = param.NewOpt(mUpdatedAtGt)
		}
		if !m.UpdatedAt.Gte.IsNull() {
			mUpdatedAtGte, errs := m.UpdatedAt.Gte.ValueRFC3339Time()
			diags.Append(errs...)
			paramsUpdatedAt.Gte = param.NewOpt(mUpdatedAtGte)
		}
		if !m.UpdatedAt.Lt.IsNull() {
			mUpdatedAtLt, errs := m.UpdatedAt.Lt.ValueRFC3339Time()
			diags.Append(errs...)
			paramsUpdatedAt.Lt = param.NewOpt(mUpdatedAtLt)
		}
		if !m.UpdatedAt.Lte.IsNull() {
			mUpdatedAtLte, errs := m.UpdatedAt.Lte.ValueRFC3339Time()
			diags.Append(errs...)
			paramsUpdatedAt.Lte = param.NewOpt(mUpdatedAtLte)
		}
		params.UpdatedAt = paramsUpdatedAt
	}

	return
}

type CloudPortsCreatedAtDataSourceModel struct {
	Gt  timetypes.RFC3339 `tfsdk:"gt" json:"gt,optional" format:"date-time"`
	Gte timetypes.RFC3339 `tfsdk:"gte" json:"gte,optional" format:"date-time"`
	Lt  timetypes.RFC3339 `tfsdk:"lt" json:"lt,optional" format:"date-time"`
	Lte timetypes.RFC3339 `tfsdk:"lte" json:"lte,optional" format:"date-time"`
}

type CloudPortsIPAddressDataSourceModel struct {
	Contains *[]types.String `tfsdk:"contains" json:"contains,optional"`
	Exact    *[]types.String `tfsdk:"exact" json:"exact,optional"`
}

type CloudPortsTagKeyDataSourceModel struct {
	Contains *[]types.String `tfsdk:"contains" json:"contains,optional"`
	Exact    *[]types.String `tfsdk:"exact" json:"exact,optional"`
	Prefix   *[]types.String `tfsdk:"prefix" json:"prefix,optional"`
	Suffix   *[]types.String `tfsdk:"suffix" json:"suffix,optional"`
}

type CloudPortsTagValueDataSourceModel struct {
	Contains *[]types.String `tfsdk:"contains" json:"contains,optional"`
	Exact    *[]types.String `tfsdk:"exact" json:"exact,optional"`
	Prefix   *[]types.String `tfsdk:"prefix" json:"prefix,optional"`
	Suffix   *[]types.String `tfsdk:"suffix" json:"suffix,optional"`
}

type CloudPortsUpdatedAtDataSourceModel struct {
	Gt  timetypes.RFC3339 `tfsdk:"gt" json:"gt,optional" format:"date-time"`
	Gte timetypes.RFC3339 `tfsdk:"gte" json:"gte,optional" format:"date-time"`
	Lt  timetypes.RFC3339 `tfsdk:"lt" json:"lt,optional" format:"date-time"`
	Lte timetypes.RFC3339 `tfsdk:"lte" json:"lte,optional" format:"date-time"`
}

type CloudPortsItemsDataSourceModel struct {
	ID                  types.String                                                              `tfsdk:"id" json:"id,computed"`
	AllowedAddressPairs customfield.NestedObjectSet[CloudPortsAllowedAddressPairsDataSourceModel] `tfsdk:"allowed_address_pairs" json:"allowed_address_pairs,computed"`
	AttachedTo          customfield.NestedObject[CloudPortsAttachedToDataSourceModel]             `tfsdk:"attached_to" json:"attached_to,computed"`
	Capabilities        customfield.NestedObject[CloudPortsCapabilitiesDataSourceModel]           `tfsdk:"capabilities" json:"capabilities,computed"`
	CreatedAt           timetypes.RFC3339                                                         `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	IPAssignments       customfield.NestedObjectList[CloudPortsIPAssignmentsDataSourceModel]      `tfsdk:"ip_assignments" json:"ip_assignments,computed"`
	MacAddress          types.String                                                              `tfsdk:"mac_address" json:"mac_address,computed"`
	ManagedBy           customfield.NestedObject[CloudPortsManagedByDataSourceModel]              `tfsdk:"managed_by" json:"managed_by,computed"`
	NetworkID           types.String                                                              `tfsdk:"network_id" json:"network_id,computed"`
	PortSecurityEnabled types.Bool                                                                `tfsdk:"port_security_enabled" json:"port_security_enabled,computed"`
	RegionID            types.Int64                                                               `tfsdk:"region_id" json:"region_id,computed"`
	SecurityGroupIDs    customfield.Set[types.String]                                             `tfsdk:"security_group_ids" json:"security_group_ids,computed"`
	SystemTags          customfield.Map[types.String]                                             `tfsdk:"system_tags" json:"system_tags,computed"`
	Tags                customfield.Map[types.String]                                             `tfsdk:"tags" json:"tags,computed"`
	UpdatedAt           timetypes.RFC3339                                                         `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
}

type CloudPortsAllowedAddressPairsDataSourceModel struct {
	IPAddress types.String `tfsdk:"ip_address" json:"ip_address,computed"`
}

type CloudPortsAttachedToDataSourceModel struct {
	ResourceID   types.String                                                       `tfsdk:"resource_id" json:"resource_id,computed"`
	ResourceType types.String                                                       `tfsdk:"resource_type" json:"resource_type,computed"`
	Trunk        customfield.NestedObject[CloudPortsAttachedToTrunkDataSourceModel] `tfsdk:"trunk" json:"trunk,computed"`
}

type CloudPortsAttachedToTrunkDataSourceModel struct {
	Role         types.String `tfsdk:"role" json:"role,computed"`
	ParentPortID types.String `tfsdk:"parent_port_id" json:"parent_port_id,computed"`
}

type CloudPortsCapabilitiesDataSourceModel struct {
	AllowedAddressPairs types.Bool `tfsdk:"allowed_address_pairs" json:"allowed_address_pairs,computed"`
	PortSecurity        types.Bool `tfsdk:"port_security" json:"port_security,computed"`
	SecurityGroups      types.Bool `tfsdk:"security_groups" json:"security_groups,computed"`
}

type CloudPortsIPAssignmentsDataSourceModel struct {
	IPAddress types.String `tfsdk:"ip_address" json:"ip_address,computed"`
	SubnetID  types.String `tfsdk:"subnet_id" json:"subnet_id,computed"`
}

type CloudPortsManagedByDataSourceModel struct {
	ResourceID   types.String `tfsdk:"resource_id" json:"resource_id,computed"`
	ResourceName types.String `tfsdk:"resource_name" json:"resource_name,computed"`
	Type         types.String `tfsdk:"type" json:"type,computed"`
}
