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

type CloudPortDataSourceModel struct {
	ID                  types.String                                                             `tfsdk:"id" path:"port_id,computed"`
	PortID              types.String                                                             `tfsdk:"port_id" path:"port_id,optional"`
	ProjectID           types.Int64                                                              `tfsdk:"project_id" path:"project_id,required"`
	CreatedAt           timetypes.RFC3339                                                        `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	MacAddress          types.String                                                             `tfsdk:"mac_address" json:"mac_address,computed"`
	NetworkID           types.String                                                             `tfsdk:"network_id" json:"network_id,computed"`
	PortSecurityEnabled types.Bool                                                               `tfsdk:"port_security_enabled" json:"port_security_enabled,computed"`
	RegionID            types.Int64                                                              `tfsdk:"region_id" json:"region_id,computed"`
	UpdatedAt           timetypes.RFC3339                                                        `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	SecurityGroupIDs    customfield.Set[types.String]                                            `tfsdk:"security_group_ids" json:"security_group_ids,computed"`
	SystemTags          customfield.Map[types.String]                                            `tfsdk:"system_tags" json:"system_tags,computed"`
	Tags                customfield.Map[types.String]                                            `tfsdk:"tags" json:"tags,computed"`
	AllowedAddressPairs customfield.NestedObjectSet[CloudPortAllowedAddressPairsDataSourceModel] `tfsdk:"allowed_address_pairs" json:"allowed_address_pairs,computed"`
	AttachedTo          customfield.NestedObject[CloudPortAttachedToDataSourceModel]             `tfsdk:"attached_to" json:"attached_to,computed"`
	Capabilities        customfield.NestedObject[CloudPortCapabilitiesDataSourceModel]           `tfsdk:"capabilities" json:"capabilities,computed"`
	IPAssignments       customfield.NestedObjectList[CloudPortIPAssignmentsDataSourceModel]      `tfsdk:"ip_assignments" json:"ip_assignments,computed"`
	ManagedBy           customfield.NestedObject[CloudPortManagedByDataSourceModel]              `tfsdk:"managed_by" json:"managed_by,computed"`
	FindOneBy           *CloudPortFindOneByDataSourceModel                                       `tfsdk:"find_one_by"`
}

func (m *CloudPortDataSourceModel) toReadParams(_ context.Context) (params cloud.PortGetParams, diags diag.Diagnostics) {
	params = cloud.PortGetParams{}

	if !m.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(m.ProjectID.ValueInt64())
	}

	return
}

func (m *CloudPortDataSourceModel) toListParams(_ context.Context) (params cloud.PortListParams, diags diag.Diagnostics) {
	mFindOneByAttachedToResourceIDs := []string{}
	if m.FindOneBy.AttachedToResourceIDs != nil {
		for _, item := range *m.FindOneBy.AttachedToResourceIDs {
			mFindOneByAttachedToResourceIDs = append(mFindOneByAttachedToResourceIDs, item.ValueString())
		}
	}
	mFindOneByAttachedToResourceTypes := []string{}
	if m.FindOneBy.AttachedToResourceTypes != nil {
		for _, item := range *m.FindOneBy.AttachedToResourceTypes {
			mFindOneByAttachedToResourceTypes = append(mFindOneByAttachedToResourceTypes, string(item.ValueString()))
		}
	}
	mFindOneByIDs := []string{}
	if m.FindOneBy.IDs != nil {
		for _, item := range *m.FindOneBy.IDs {
			mFindOneByIDs = append(mFindOneByIDs, item.ValueString())
		}
	}
	mFindOneByManagedByResourceIDs := []string{}
	if m.FindOneBy.ManagedByResourceIDs != nil {
		for _, item := range *m.FindOneBy.ManagedByResourceIDs {
			mFindOneByManagedByResourceIDs = append(mFindOneByManagedByResourceIDs, item.ValueString())
		}
	}
	mFindOneByManagedByResourceNames := []string{}
	if m.FindOneBy.ManagedByResourceNames != nil {
		for _, item := range *m.FindOneBy.ManagedByResourceNames {
			mFindOneByManagedByResourceNames = append(mFindOneByManagedByResourceNames, item.ValueString())
		}
	}
	mFindOneByNetworkIDs := []string{}
	if m.FindOneBy.NetworkIDs != nil {
		for _, item := range *m.FindOneBy.NetworkIDs {
			mFindOneByNetworkIDs = append(mFindOneByNetworkIDs, item.ValueString())
		}
	}
	mFindOneByRegionIDs := []int64{}
	if m.FindOneBy.RegionIDs != nil {
		for _, item := range *m.FindOneBy.RegionIDs {
			mFindOneByRegionIDs = append(mFindOneByRegionIDs, item.ValueInt64())
		}
	}
	mFindOneBySecurityGroupIDs := []string{}
	if m.FindOneBy.SecurityGroupIDs != nil {
		for _, item := range *m.FindOneBy.SecurityGroupIDs {
			mFindOneBySecurityGroupIDs = append(mFindOneBySecurityGroupIDs, item.ValueString())
		}
	}
	mFindOneBySubnetIDs := []string{}
	if m.FindOneBy.SubnetIDs != nil {
		for _, item := range *m.FindOneBy.SubnetIDs {
			mFindOneBySubnetIDs = append(mFindOneBySubnetIDs, item.ValueString())
		}
	}

	params = cloud.PortListParams{
		AttachedToResourceIDs:   mFindOneByAttachedToResourceIDs,
		AttachedToResourceTypes: mFindOneByAttachedToResourceTypes,
		IDs:                     mFindOneByIDs,
		ManagedByResourceIDs:    mFindOneByManagedByResourceIDs,
		ManagedByResourceNames:  mFindOneByManagedByResourceNames,
		NetworkIDs:              mFindOneByNetworkIDs,
		RegionIDs:               mFindOneByRegionIDs,
		SecurityGroupIDs:        mFindOneBySecurityGroupIDs,
		SubnetIDs:               mFindOneBySubnetIDs,
	}

	if !m.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(m.ProjectID.ValueInt64())
	}
	if !m.FindOneBy.Attached.IsNull() {
		params.Attached = param.NewOpt(m.FindOneBy.Attached.ValueBool())
	}
	if m.FindOneBy.CreatedAt != nil {
		paramsCreatedAt := cloud.PortListParamsCreatedAt{}
		if !m.FindOneBy.CreatedAt.Gt.IsNull() {
			mFindOneByCreatedAtGt, errs := m.FindOneBy.CreatedAt.Gt.ValueRFC3339Time()
			diags.Append(errs...)
			paramsCreatedAt.Gt = param.NewOpt(mFindOneByCreatedAtGt)
		}
		if !m.FindOneBy.CreatedAt.Gte.IsNull() {
			mFindOneByCreatedAtGte, errs := m.FindOneBy.CreatedAt.Gte.ValueRFC3339Time()
			diags.Append(errs...)
			paramsCreatedAt.Gte = param.NewOpt(mFindOneByCreatedAtGte)
		}
		if !m.FindOneBy.CreatedAt.Lt.IsNull() {
			mFindOneByCreatedAtLt, errs := m.FindOneBy.CreatedAt.Lt.ValueRFC3339Time()
			diags.Append(errs...)
			paramsCreatedAt.Lt = param.NewOpt(mFindOneByCreatedAtLt)
		}
		if !m.FindOneBy.CreatedAt.Lte.IsNull() {
			mFindOneByCreatedAtLte, errs := m.FindOneBy.CreatedAt.Lte.ValueRFC3339Time()
			diags.Append(errs...)
			paramsCreatedAt.Lte = param.NewOpt(mFindOneByCreatedAtLte)
		}
		params.CreatedAt = paramsCreatedAt
	}
	if m.FindOneBy.IPAddress != nil {
		paramsIPAddress := cloud.PortListParamsIPAddress{}
		mFindOneByIPAddressContains := []string{}
		if m.FindOneBy.IPAddress.Contains != nil {
			for _, item := range *m.FindOneBy.IPAddress.Contains {
				if !item.IsNull() {
					mFindOneByIPAddressContains = append(mFindOneByIPAddressContains, item.ValueString())
				}
			}
		}
		paramsIPAddress.Contains = mFindOneByIPAddressContains
		mFindOneByIPAddressExact := []string{}
		if m.FindOneBy.IPAddress.Exact != nil {
			for _, item := range *m.FindOneBy.IPAddress.Exact {
				if !item.IsNull() {
					mFindOneByIPAddressExact = append(mFindOneByIPAddressExact, item.ValueString())
				}
			}
		}
		paramsIPAddress.Exact = mFindOneByIPAddressExact
		params.IPAddress = paramsIPAddress
	}
	if !m.FindOneBy.Managed.IsNull() {
		params.Managed = param.NewOpt(m.FindOneBy.Managed.ValueBool())
	}
	if !m.FindOneBy.ManagedBy.IsNull() {
		params.ManagedBy = cloud.PortListParamsManagedBy(m.FindOneBy.ManagedBy.ValueString())
	}
	if !m.FindOneBy.OrderBy.IsNull() {
		params.OrderBy = cloud.PortListParamsOrderBy(m.FindOneBy.OrderBy.ValueString())
	}
	if !m.FindOneBy.Public.IsNull() {
		params.Public = param.NewOpt(m.FindOneBy.Public.ValueBool())
	}
	if m.FindOneBy.TagKey != nil {
		paramsTagKey := cloud.PortListParamsTagKey{}
		mFindOneByTagKeyContains := []string{}
		if m.FindOneBy.TagKey.Contains != nil {
			for _, item := range *m.FindOneBy.TagKey.Contains {
				if !item.IsNull() {
					mFindOneByTagKeyContains = append(mFindOneByTagKeyContains, item.ValueString())
				}
			}
		}
		paramsTagKey.Contains = mFindOneByTagKeyContains
		mFindOneByTagKeyExact := []string{}
		if m.FindOneBy.TagKey.Exact != nil {
			for _, item := range *m.FindOneBy.TagKey.Exact {
				if !item.IsNull() {
					mFindOneByTagKeyExact = append(mFindOneByTagKeyExact, item.ValueString())
				}
			}
		}
		paramsTagKey.Exact = mFindOneByTagKeyExact
		mFindOneByTagKeyPrefix := []string{}
		if m.FindOneBy.TagKey.Prefix != nil {
			for _, item := range *m.FindOneBy.TagKey.Prefix {
				if !item.IsNull() {
					mFindOneByTagKeyPrefix = append(mFindOneByTagKeyPrefix, item.ValueString())
				}
			}
		}
		paramsTagKey.Prefix = mFindOneByTagKeyPrefix
		mFindOneByTagKeySuffix := []string{}
		if m.FindOneBy.TagKey.Suffix != nil {
			for _, item := range *m.FindOneBy.TagKey.Suffix {
				if !item.IsNull() {
					mFindOneByTagKeySuffix = append(mFindOneByTagKeySuffix, item.ValueString())
				}
			}
		}
		paramsTagKey.Suffix = mFindOneByTagKeySuffix
		params.TagKey = paramsTagKey
	}
	if m.FindOneBy.TagValue != nil {
		paramsTagValue := cloud.PortListParamsTagValue{}
		mFindOneByTagValueContains := []string{}
		if m.FindOneBy.TagValue.Contains != nil {
			for _, item := range *m.FindOneBy.TagValue.Contains {
				if !item.IsNull() {
					mFindOneByTagValueContains = append(mFindOneByTagValueContains, item.ValueString())
				}
			}
		}
		paramsTagValue.Contains = mFindOneByTagValueContains
		mFindOneByTagValueExact := []string{}
		if m.FindOneBy.TagValue.Exact != nil {
			for _, item := range *m.FindOneBy.TagValue.Exact {
				if !item.IsNull() {
					mFindOneByTagValueExact = append(mFindOneByTagValueExact, item.ValueString())
				}
			}
		}
		paramsTagValue.Exact = mFindOneByTagValueExact
		mFindOneByTagValuePrefix := []string{}
		if m.FindOneBy.TagValue.Prefix != nil {
			for _, item := range *m.FindOneBy.TagValue.Prefix {
				if !item.IsNull() {
					mFindOneByTagValuePrefix = append(mFindOneByTagValuePrefix, item.ValueString())
				}
			}
		}
		paramsTagValue.Prefix = mFindOneByTagValuePrefix
		mFindOneByTagValueSuffix := []string{}
		if m.FindOneBy.TagValue.Suffix != nil {
			for _, item := range *m.FindOneBy.TagValue.Suffix {
				if !item.IsNull() {
					mFindOneByTagValueSuffix = append(mFindOneByTagValueSuffix, item.ValueString())
				}
			}
		}
		paramsTagValue.Suffix = mFindOneByTagValueSuffix
		params.TagValue = paramsTagValue
	}
	if m.FindOneBy.Tags != nil {
		mFindOneByTags := map[string][]string{}
		for key, value := range *m.FindOneBy.Tags {
			paramsValue := []string{}
			if value != nil {
				for _, item := range *value {
					if !item.IsNull() {
						paramsValue = append(paramsValue, item.ValueString())
					}
				}
			}
			mFindOneByTags[key] = paramsValue
		}
		params.Tags = mFindOneByTags
	}
	if m.FindOneBy.UpdatedAt != nil {
		paramsUpdatedAt := cloud.PortListParamsUpdatedAt{}
		if !m.FindOneBy.UpdatedAt.Gt.IsNull() {
			mFindOneByUpdatedAtGt, errs := m.FindOneBy.UpdatedAt.Gt.ValueRFC3339Time()
			diags.Append(errs...)
			paramsUpdatedAt.Gt = param.NewOpt(mFindOneByUpdatedAtGt)
		}
		if !m.FindOneBy.UpdatedAt.Gte.IsNull() {
			mFindOneByUpdatedAtGte, errs := m.FindOneBy.UpdatedAt.Gte.ValueRFC3339Time()
			diags.Append(errs...)
			paramsUpdatedAt.Gte = param.NewOpt(mFindOneByUpdatedAtGte)
		}
		if !m.FindOneBy.UpdatedAt.Lt.IsNull() {
			mFindOneByUpdatedAtLt, errs := m.FindOneBy.UpdatedAt.Lt.ValueRFC3339Time()
			diags.Append(errs...)
			paramsUpdatedAt.Lt = param.NewOpt(mFindOneByUpdatedAtLt)
		}
		if !m.FindOneBy.UpdatedAt.Lte.IsNull() {
			mFindOneByUpdatedAtLte, errs := m.FindOneBy.UpdatedAt.Lte.ValueRFC3339Time()
			diags.Append(errs...)
			paramsUpdatedAt.Lte = param.NewOpt(mFindOneByUpdatedAtLte)
		}
		params.UpdatedAt = paramsUpdatedAt
	}

	return
}

type CloudPortAllowedAddressPairsDataSourceModel struct {
	IPAddress types.String `tfsdk:"ip_address" json:"ip_address,computed"`
}

type CloudPortAttachedToDataSourceModel struct {
	ResourceID   types.String                                                      `tfsdk:"resource_id" json:"resource_id,computed"`
	ResourceType types.String                                                      `tfsdk:"resource_type" json:"resource_type,computed"`
	Trunk        customfield.NestedObject[CloudPortAttachedToTrunkDataSourceModel] `tfsdk:"trunk" json:"trunk,computed"`
}

type CloudPortAttachedToTrunkDataSourceModel struct {
	Role         types.String `tfsdk:"role" json:"role,computed"`
	ParentPortID types.String `tfsdk:"parent_port_id" json:"parent_port_id,computed"`
}

type CloudPortCapabilitiesDataSourceModel struct {
	AllowedAddressPairs types.Bool `tfsdk:"allowed_address_pairs" json:"allowed_address_pairs,computed"`
	PortSecurity        types.Bool `tfsdk:"port_security" json:"port_security,computed"`
	SecurityGroups      types.Bool `tfsdk:"security_groups" json:"security_groups,computed"`
}

type CloudPortIPAssignmentsDataSourceModel struct {
	IPAddress types.String `tfsdk:"ip_address" json:"ip_address,computed"`
	SubnetID  types.String `tfsdk:"subnet_id" json:"subnet_id,computed"`
}

type CloudPortManagedByDataSourceModel struct {
	ResourceID   types.String `tfsdk:"resource_id" json:"resource_id,computed"`
	ResourceName types.String `tfsdk:"resource_name" json:"resource_name,computed"`
	Type         types.String `tfsdk:"type" json:"type,computed"`
}

type CloudPortFindOneByDataSourceModel struct {
	Attached                types.Bool                          `tfsdk:"attached" query:"attached,optional"`
	AttachedToResourceIDs   *[]types.String                     `tfsdk:"attached_to_resource_ids" query:"attached_to_resource_ids,optional"`
	AttachedToResourceTypes *[]types.String                     `tfsdk:"attached_to_resource_types" query:"attached_to_resource_types,optional"`
	CreatedAt               *CloudPortsCreatedAtDataSourceModel `tfsdk:"created_at" query:"created_at,optional"`
	IDs                     *[]types.String                     `tfsdk:"ids" query:"ids,optional"`
	IPAddress               *CloudPortsIPAddressDataSourceModel `tfsdk:"ip_address" query:"ip_address,optional"`
	Managed                 types.Bool                          `tfsdk:"managed" query:"managed,optional"`
	ManagedBy               types.String                        `tfsdk:"managed_by" query:"managed_by,optional"`
	ManagedByResourceIDs    *[]types.String                     `tfsdk:"managed_by_resource_ids" query:"managed_by_resource_ids,optional"`
	ManagedByResourceNames  *[]types.String                     `tfsdk:"managed_by_resource_names" query:"managed_by_resource_names,optional"`
	NetworkIDs              *[]types.String                     `tfsdk:"network_ids" query:"network_ids,optional"`
	OrderBy                 types.String                        `tfsdk:"order_by" query:"order_by,computed_optional"`
	Public                  types.Bool                          `tfsdk:"public" query:"public,optional"`
	RegionIDs               *[]types.Int64                      `tfsdk:"region_ids" query:"region_ids,optional"`
	SecurityGroupIDs        *[]types.String                     `tfsdk:"security_group_ids" query:"security_group_ids,optional"`
	SubnetIDs               *[]types.String                     `tfsdk:"subnet_ids" query:"subnet_ids,optional"`
	TagKey                  *CloudPortsTagKeyDataSourceModel    `tfsdk:"tag_key" query:"tag_key,optional"`
	TagValue                *CloudPortsTagValueDataSourceModel  `tfsdk:"tag_value" query:"tag_value,optional"`
	Tags                    *map[string]*[]types.String         `tfsdk:"tags" query:"tags,optional"`
	UpdatedAt               *CloudPortsUpdatedAtDataSourceModel `tfsdk:"updated_at" query:"updated_at,optional"`
}
