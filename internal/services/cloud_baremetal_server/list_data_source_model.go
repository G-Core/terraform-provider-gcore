// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_baremetal_server

import (
	"context"

	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/gcore-go/packages/param"
	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type CloudBaremetalServersResultsListDataSourceEnvelope struct {
	Results customfield.NestedObjectList[CloudBaremetalServersItemsDataSourceModel] `json:"results,computed"`
}

type CloudBaremetalServersDataSourceModel struct {
	ProjectID              types.Int64                                                             `tfsdk:"project_id" path:"project_id,required"`
	Managed                types.Bool                                                              `tfsdk:"managed" query:"managed,optional"`
	ManagedBy              types.String                                                            `tfsdk:"managed_by" query:"managed_by,optional"`
	IDs                    *[]types.String                                                         `tfsdk:"ids" query:"ids,optional"`
	ManagedByResourceIDs   *[]types.String                                                         `tfsdk:"managed_by_resource_ids" query:"managed_by_resource_ids,optional"`
	ManagedByResourceNames *[]types.String                                                         `tfsdk:"managed_by_resource_names" query:"managed_by_resource_names,optional"`
	NetworkIDs             *[]types.String                                                         `tfsdk:"network_ids" query:"network_ids,optional"`
	RegionIDs              *[]types.Int64                                                          `tfsdk:"region_ids" query:"region_ids,optional"`
	Statuses               *[]types.String                                                         `tfsdk:"statuses" query:"statuses,optional"`
	SubnetIDs              *[]types.String                                                         `tfsdk:"subnet_ids" query:"subnet_ids,optional"`
	Tags                   *map[string]*[]types.String                                             `tfsdk:"tags" query:"tags,optional"`
	CreatedAt              *CloudBaremetalServersCreatedAtDataSourceModel                          `tfsdk:"created_at" query:"created_at,optional"`
	FlavorName             *CloudBaremetalServersFlavorNameDataSourceModel                         `tfsdk:"flavor_name" query:"flavor_name,optional"`
	IPAddress              *CloudBaremetalServersIPAddressDataSourceModel                          `tfsdk:"ip_address" query:"ip_address,optional"`
	Name                   *CloudBaremetalServersNameDataSourceModel                               `tfsdk:"name" query:"name,optional"`
	TagKey                 *CloudBaremetalServersTagKeyDataSourceModel                             `tfsdk:"tag_key" query:"tag_key,optional"`
	TagValue               *CloudBaremetalServersTagValueDataSourceModel                           `tfsdk:"tag_value" query:"tag_value,optional"`
	UpdatedAt              *CloudBaremetalServersUpdatedAtDataSourceModel                          `tfsdk:"updated_at" query:"updated_at,optional"`
	OrderBy                types.String                                                            `tfsdk:"order_by" query:"order_by,computed_optional"`
	MaxItems               types.Int64                                                             `tfsdk:"max_items"`
	Items                  customfield.NestedObjectList[CloudBaremetalServersItemsDataSourceModel] `tfsdk:"items"`
}

func (m *CloudBaremetalServersDataSourceModel) toListParams(_ context.Context) (params cloud.BaremetalServerListParams, diags diag.Diagnostics) {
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
	mStatuses := []string{}
	if m.Statuses != nil {
		for _, item := range *m.Statuses {
			mStatuses = append(mStatuses, string(item.ValueString()))
		}
	}
	mSubnetIDs := []string{}
	if m.SubnetIDs != nil {
		for _, item := range *m.SubnetIDs {
			mSubnetIDs = append(mSubnetIDs, item.ValueString())
		}
	}

	params = cloud.BaremetalServerListParams{
		IDs:                    mIDs,
		ManagedByResourceIDs:   mManagedByResourceIDs,
		ManagedByResourceNames: mManagedByResourceNames,
		NetworkIDs:             mNetworkIDs,
		RegionIDs:              mRegionIDs,
		Statuses:               mStatuses,
		SubnetIDs:              mSubnetIDs,
	}

	if !m.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(m.ProjectID.ValueInt64())
	}
	if m.CreatedAt != nil {
		paramsCreatedAt := cloud.BaremetalServerListParamsCreatedAt{}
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
	if m.FlavorName != nil {
		paramsFlavorName := cloud.BaremetalServerListParamsFlavorName{}
		mFlavorNameContains := []string{}
		if m.FlavorName.Contains != nil {
			for _, item := range *m.FlavorName.Contains {
				if !item.IsNull() {
					mFlavorNameContains = append(mFlavorNameContains, item.ValueString())
				}
			}
		}
		paramsFlavorName.Contains = mFlavorNameContains
		mFlavorNameExact := []string{}
		if m.FlavorName.Exact != nil {
			for _, item := range *m.FlavorName.Exact {
				if !item.IsNull() {
					mFlavorNameExact = append(mFlavorNameExact, item.ValueString())
				}
			}
		}
		paramsFlavorName.Exact = mFlavorNameExact
		mFlavorNamePrefix := []string{}
		if m.FlavorName.Prefix != nil {
			for _, item := range *m.FlavorName.Prefix {
				if !item.IsNull() {
					mFlavorNamePrefix = append(mFlavorNamePrefix, item.ValueString())
				}
			}
		}
		paramsFlavorName.Prefix = mFlavorNamePrefix
		mFlavorNameSuffix := []string{}
		if m.FlavorName.Suffix != nil {
			for _, item := range *m.FlavorName.Suffix {
				if !item.IsNull() {
					mFlavorNameSuffix = append(mFlavorNameSuffix, item.ValueString())
				}
			}
		}
		paramsFlavorName.Suffix = mFlavorNameSuffix
		params.FlavorName = paramsFlavorName
	}
	if m.IPAddress != nil {
		paramsIPAddress := cloud.BaremetalServerListParamsIPAddress{}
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
		params.ManagedBy = cloud.BaremetalServerListParamsManagedBy(m.ManagedBy.ValueString())
	}
	if m.Name != nil {
		paramsName := cloud.BaremetalServerListParamsName{}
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
		params.OrderBy = cloud.BaremetalServerListParamsOrderBy(m.OrderBy.ValueString())
	}
	if m.TagKey != nil {
		paramsTagKey := cloud.BaremetalServerListParamsTagKey{}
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
		paramsTagValue := cloud.BaremetalServerListParamsTagValue{}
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
		paramsUpdatedAt := cloud.BaremetalServerListParamsUpdatedAt{}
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

type CloudBaremetalServersCreatedAtDataSourceModel struct {
	Gt  timetypes.RFC3339 `tfsdk:"gt" json:"gt,optional" format:"date-time"`
	Gte timetypes.RFC3339 `tfsdk:"gte" json:"gte,optional" format:"date-time"`
	Lt  timetypes.RFC3339 `tfsdk:"lt" json:"lt,optional" format:"date-time"`
	Lte timetypes.RFC3339 `tfsdk:"lte" json:"lte,optional" format:"date-time"`
}

type CloudBaremetalServersFlavorNameDataSourceModel struct {
	Contains *[]types.String `tfsdk:"contains" json:"contains,optional"`
	Exact    *[]types.String `tfsdk:"exact" json:"exact,optional"`
	Prefix   *[]types.String `tfsdk:"prefix" json:"prefix,optional"`
	Suffix   *[]types.String `tfsdk:"suffix" json:"suffix,optional"`
}

type CloudBaremetalServersIPAddressDataSourceModel struct {
	Contains *[]types.String `tfsdk:"contains" json:"contains,optional"`
	Exact    *[]types.String `tfsdk:"exact" json:"exact,optional"`
}

type CloudBaremetalServersNameDataSourceModel struct {
	Contains *[]types.String `tfsdk:"contains" json:"contains,optional"`
	Exact    *[]types.String `tfsdk:"exact" json:"exact,optional"`
	Prefix   *[]types.String `tfsdk:"prefix" json:"prefix,optional"`
	Suffix   *[]types.String `tfsdk:"suffix" json:"suffix,optional"`
}

type CloudBaremetalServersTagKeyDataSourceModel struct {
	Contains *[]types.String `tfsdk:"contains" json:"contains,optional"`
	Exact    *[]types.String `tfsdk:"exact" json:"exact,optional"`
	Prefix   *[]types.String `tfsdk:"prefix" json:"prefix,optional"`
	Suffix   *[]types.String `tfsdk:"suffix" json:"suffix,optional"`
}

type CloudBaremetalServersTagValueDataSourceModel struct {
	Contains *[]types.String `tfsdk:"contains" json:"contains,optional"`
	Exact    *[]types.String `tfsdk:"exact" json:"exact,optional"`
	Prefix   *[]types.String `tfsdk:"prefix" json:"prefix,optional"`
	Suffix   *[]types.String `tfsdk:"suffix" json:"suffix,optional"`
}

type CloudBaremetalServersUpdatedAtDataSourceModel struct {
	Gt  timetypes.RFC3339 `tfsdk:"gt" json:"gt,optional" format:"date-time"`
	Gte timetypes.RFC3339 `tfsdk:"gte" json:"gte,optional" format:"date-time"`
	Lt  timetypes.RFC3339 `tfsdk:"lt" json:"lt,optional" format:"date-time"`
	Lte timetypes.RFC3339 `tfsdk:"lte" json:"lte,optional" format:"date-time"`
}

type CloudBaremetalServersItemsDataSourceModel struct {
	ID         types.String                                                                 `tfsdk:"id" json:"id,computed"`
	CreatedAt  timetypes.RFC3339                                                            `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	FlavorName types.String                                                                 `tfsdk:"flavor_name" json:"flavor_name,computed"`
	ImageID    types.String                                                                 `tfsdk:"image_id" json:"image_id,computed"`
	Interfaces customfield.NestedObjectList[CloudBaremetalServersInterfacesDataSourceModel] `tfsdk:"interfaces" json:"interfaces,computed"`
	ManagedBy  customfield.NestedObject[CloudBaremetalServersManagedByDataSourceModel]      `tfsdk:"managed_by" json:"managed_by,computed"`
	Name       types.String                                                                 `tfsdk:"name" json:"name,computed"`
	RegionID   types.Int64                                                                  `tfsdk:"region_id" json:"region_id,computed"`
	SSHKeyID   types.String                                                                 `tfsdk:"ssh_key_id" json:"ssh_key_id,computed"`
	Status     types.String                                                                 `tfsdk:"status" json:"status,computed"`
	SystemTags customfield.Map[types.String]                                                `tfsdk:"system_tags" json:"system_tags,computed"`
	Tags       customfield.Map[types.String]                                                `tfsdk:"tags" json:"tags,computed"`
	UpdatedAt  timetypes.RFC3339                                                            `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
}

type CloudBaremetalServersInterfacesDataSourceModel struct {
	IPAssignments customfield.NestedObjectList[CloudBaremetalServersInterfacesIPAssignmentsDataSourceModel] `tfsdk:"ip_assignments" json:"ip_assignments,computed"`
	MacAddress    types.String                                                                              `tfsdk:"mac_address" json:"mac_address,computed"`
	NetworkID     types.String                                                                              `tfsdk:"network_id" json:"network_id,computed"`
	PortGroup     types.Int64                                                                               `tfsdk:"port_group" json:"port_group,computed"`
	PortID        types.String                                                                              `tfsdk:"port_id" json:"port_id,computed"`
	Trunk         customfield.NestedObject[CloudBaremetalServersInterfacesTrunkDataSourceModel]             `tfsdk:"trunk" json:"trunk,computed"`
}

type CloudBaremetalServersInterfacesIPAssignmentsDataSourceModel struct {
	FloatingIP customfield.NestedObject[CloudBaremetalServersInterfacesIPAssignmentsFloatingIPDataSourceModel] `tfsdk:"floating_ip" json:"floating_ip,computed"`
	IPAddress  types.String                                                                                    `tfsdk:"ip_address" json:"ip_address,computed"`
	SubnetID   types.String                                                                                    `tfsdk:"subnet_id" json:"subnet_id,computed"`
}

type CloudBaremetalServersInterfacesIPAssignmentsFloatingIPDataSourceModel struct {
	ID        types.String `tfsdk:"id" json:"id,computed"`
	IPAddress types.String `tfsdk:"ip_address" json:"ip_address,computed"`
}

type CloudBaremetalServersInterfacesTrunkDataSourceModel struct {
	Role         types.String `tfsdk:"role" json:"role,computed"`
	ParentPortID types.String `tfsdk:"parent_port_id" json:"parent_port_id,computed"`
}

type CloudBaremetalServersManagedByDataSourceModel struct {
	ResourceID   types.String `tfsdk:"resource_id" json:"resource_id,computed"`
	ResourceName types.String `tfsdk:"resource_name" json:"resource_name,computed"`
	Type         types.String `tfsdk:"type" json:"type,computed"`
}
