// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_instance

import (
	"context"

	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/gcore-go/packages/param"
	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type CloudInstanceDataSourceModel struct {
	ID               types.String                                                         `tfsdk:"id" path:"instance_id,computed"`
	InstanceID       types.String                                                         `tfsdk:"instance_id" path:"instance_id,optional"`
	ProjectID        types.Int64                                                          `tfsdk:"project_id" path:"project_id,required"`
	BootVolumeID     types.String                                                         `tfsdk:"boot_volume_id" json:"boot_volume_id,computed"`
	CreatedAt        timetypes.RFC3339                                                    `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	FlavorName       types.String                                                         `tfsdk:"flavor_name" json:"flavor_name,computed"`
	Name             types.String                                                         `tfsdk:"name" json:"name,computed"`
	PlacementGroupID types.String                                                         `tfsdk:"placement_group_id" json:"placement_group_id,computed"`
	RegionID         types.Int64                                                          `tfsdk:"region_id" json:"region_id,computed"`
	SSHKeyID         types.String                                                         `tfsdk:"ssh_key_id" json:"ssh_key_id,computed"`
	Status           types.String                                                         `tfsdk:"status" json:"status,computed"`
	UpdatedAt        timetypes.RFC3339                                                    `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	DataVolumeIDs    customfield.List[types.String]                                       `tfsdk:"data_volume_ids" json:"data_volume_ids,computed"`
	SystemTags       customfield.Map[types.String]                                        `tfsdk:"system_tags" json:"system_tags,computed"`
	Tags             customfield.Map[types.String]                                        `tfsdk:"tags" json:"tags,computed"`
	Interfaces       customfield.NestedObjectList[CloudInstanceInterfacesDataSourceModel] `tfsdk:"interfaces" json:"interfaces,computed"`
	ManagedBy        customfield.NestedObject[CloudInstanceManagedByDataSourceModel]      `tfsdk:"managed_by" json:"managed_by,computed"`
	FindOneBy        *CloudInstanceFindOneByDataSourceModel                               `tfsdk:"find_one_by"`
}

func (m *CloudInstanceDataSourceModel) toReadParams(_ context.Context) (params cloud.InstanceGetParams, diags diag.Diagnostics) {
	params = cloud.InstanceGetParams{}

	if !m.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(m.ProjectID.ValueInt64())
	}

	return
}

func (m *CloudInstanceDataSourceModel) toListParams(_ context.Context) (params cloud.InstanceListParams, diags diag.Diagnostics) {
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
	mFindOneByStatuses := []string{}
	if m.FindOneBy.Statuses != nil {
		for _, item := range *m.FindOneBy.Statuses {
			mFindOneByStatuses = append(mFindOneByStatuses, string(item.ValueString()))
		}
	}
	mFindOneBySubnetIDs := []string{}
	if m.FindOneBy.SubnetIDs != nil {
		for _, item := range *m.FindOneBy.SubnetIDs {
			mFindOneBySubnetIDs = append(mFindOneBySubnetIDs, item.ValueString())
		}
	}

	params = cloud.InstanceListParams{
		IDs:                    mFindOneByIDs,
		ManagedByResourceIDs:   mFindOneByManagedByResourceIDs,
		ManagedByResourceNames: mFindOneByManagedByResourceNames,
		NetworkIDs:             mFindOneByNetworkIDs,
		RegionIDs:              mFindOneByRegionIDs,
		SecurityGroupIDs:       mFindOneBySecurityGroupIDs,
		Statuses:               mFindOneByStatuses,
		SubnetIDs:              mFindOneBySubnetIDs,
	}

	if !m.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(m.ProjectID.ValueInt64())
	}
	if m.FindOneBy.CreatedAt != nil {
		paramsCreatedAt := cloud.InstanceListParamsCreatedAt{}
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
	if m.FindOneBy.FlavorName != nil {
		paramsFlavorName := cloud.InstanceListParamsFlavorName{}
		mFindOneByFlavorNameContains := []string{}
		if m.FindOneBy.FlavorName.Contains != nil {
			for _, item := range *m.FindOneBy.FlavorName.Contains {
				if !item.IsNull() {
					mFindOneByFlavorNameContains = append(mFindOneByFlavorNameContains, item.ValueString())
				}
			}
		}
		paramsFlavorName.Contains = mFindOneByFlavorNameContains
		mFindOneByFlavorNameExact := []string{}
		if m.FindOneBy.FlavorName.Exact != nil {
			for _, item := range *m.FindOneBy.FlavorName.Exact {
				if !item.IsNull() {
					mFindOneByFlavorNameExact = append(mFindOneByFlavorNameExact, item.ValueString())
				}
			}
		}
		paramsFlavorName.Exact = mFindOneByFlavorNameExact
		mFindOneByFlavorNamePrefix := []string{}
		if m.FindOneBy.FlavorName.Prefix != nil {
			for _, item := range *m.FindOneBy.FlavorName.Prefix {
				if !item.IsNull() {
					mFindOneByFlavorNamePrefix = append(mFindOneByFlavorNamePrefix, item.ValueString())
				}
			}
		}
		paramsFlavorName.Prefix = mFindOneByFlavorNamePrefix
		mFindOneByFlavorNameSuffix := []string{}
		if m.FindOneBy.FlavorName.Suffix != nil {
			for _, item := range *m.FindOneBy.FlavorName.Suffix {
				if !item.IsNull() {
					mFindOneByFlavorNameSuffix = append(mFindOneByFlavorNameSuffix, item.ValueString())
				}
			}
		}
		paramsFlavorName.Suffix = mFindOneByFlavorNameSuffix
		params.FlavorName = paramsFlavorName
	}
	if m.FindOneBy.IPAddress != nil {
		paramsIPAddress := cloud.InstanceListParamsIPAddress{}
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
		params.ManagedBy = cloud.InstanceListParamsManagedBy(m.FindOneBy.ManagedBy.ValueString())
	}
	if m.FindOneBy.Name != nil {
		paramsName := cloud.InstanceListParamsName{}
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
		params.OrderBy = cloud.InstanceListParamsOrderBy(m.FindOneBy.OrderBy.ValueString())
	}
	if m.FindOneBy.TagKey != nil {
		paramsTagKey := cloud.InstanceListParamsTagKey{}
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
		paramsTagValue := cloud.InstanceListParamsTagValue{}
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
		paramsUpdatedAt := cloud.InstanceListParamsUpdatedAt{}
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

type CloudInstanceInterfacesDataSourceModel struct {
	IPAssignments customfield.NestedObjectList[CloudInstanceInterfacesIPAssignmentsDataSourceModel] `tfsdk:"ip_assignments" json:"ip_assignments,computed"`
	MacAddress    types.String                                                                      `tfsdk:"mac_address" json:"mac_address,computed"`
	NetworkID     types.String                                                                      `tfsdk:"network_id" json:"network_id,computed"`
	PortID        types.String                                                                      `tfsdk:"port_id" json:"port_id,computed"`
}

type CloudInstanceInterfacesIPAssignmentsDataSourceModel struct {
	FloatingIP customfield.NestedObject[CloudInstanceInterfacesIPAssignmentsFloatingIPDataSourceModel] `tfsdk:"floating_ip" json:"floating_ip,computed"`
	IPAddress  types.String                                                                            `tfsdk:"ip_address" json:"ip_address,computed"`
	SubnetID   types.String                                                                            `tfsdk:"subnet_id" json:"subnet_id,computed"`
}

type CloudInstanceInterfacesIPAssignmentsFloatingIPDataSourceModel struct {
	ID        types.String `tfsdk:"id" json:"id,computed"`
	IPAddress types.String `tfsdk:"ip_address" json:"ip_address,computed"`
}

type CloudInstanceManagedByDataSourceModel struct {
	ResourceID   types.String `tfsdk:"resource_id" json:"resource_id,computed"`
	ResourceName types.String `tfsdk:"resource_name" json:"resource_name,computed"`
	Type         types.String `tfsdk:"type" json:"type,computed"`
}

type CloudInstanceFindOneByDataSourceModel struct {
	CreatedAt              *CloudInstancesCreatedAtDataSourceModel  `tfsdk:"created_at" query:"created_at,optional"`
	FlavorName             *CloudInstancesFlavorNameDataSourceModel `tfsdk:"flavor_name" query:"flavor_name,optional"`
	IDs                    *[]types.String                          `tfsdk:"ids" query:"ids,optional"`
	IPAddress              *CloudInstancesIPAddressDataSourceModel  `tfsdk:"ip_address" query:"ip_address,optional"`
	Managed                types.Bool                               `tfsdk:"managed" query:"managed,optional"`
	ManagedBy              types.String                             `tfsdk:"managed_by" query:"managed_by,optional"`
	ManagedByResourceIDs   *[]types.String                          `tfsdk:"managed_by_resource_ids" query:"managed_by_resource_ids,optional"`
	ManagedByResourceNames *[]types.String                          `tfsdk:"managed_by_resource_names" query:"managed_by_resource_names,optional"`
	Name                   *CloudInstancesNameDataSourceModel       `tfsdk:"name" query:"name,optional"`
	NetworkIDs             *[]types.String                          `tfsdk:"network_ids" query:"network_ids,optional"`
	OrderBy                types.String                             `tfsdk:"order_by" query:"order_by,computed_optional"`
	RegionIDs              *[]types.Int64                           `tfsdk:"region_ids" query:"region_ids,optional"`
	SecurityGroupIDs       *[]types.String                          `tfsdk:"security_group_ids" query:"security_group_ids,optional"`
	Statuses               *[]types.String                          `tfsdk:"statuses" query:"statuses,optional"`
	SubnetIDs              *[]types.String                          `tfsdk:"subnet_ids" query:"subnet_ids,optional"`
	TagKey                 *CloudInstancesTagKeyDataSourceModel     `tfsdk:"tag_key" query:"tag_key,optional"`
	TagValue               *CloudInstancesTagValueDataSourceModel   `tfsdk:"tag_value" query:"tag_value,optional"`
	Tags                   *map[string]*[]types.String              `tfsdk:"tags" query:"tags,optional"`
	UpdatedAt              *CloudInstancesUpdatedAtDataSourceModel  `tfsdk:"updated_at" query:"updated_at,optional"`
}
