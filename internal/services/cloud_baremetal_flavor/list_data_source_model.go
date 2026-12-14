// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_baremetal_flavor

import (
	"context"

	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/gcore-go/packages/param"
	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type CloudBaremetalFlavorsResultsListDataSourceEnvelope struct {
	Results customfield.NestedObjectList[CloudBaremetalFlavorsItemsDataSourceModel] `json:"results,computed"`
}

type CloudBaremetalFlavorsDataSourceModel struct {
	ProjectID             types.Int64                                                             `tfsdk:"project_id" path:"project_id,required"`
	CompatibleWithImageID types.String                                                            `tfsdk:"compatible_with_image_id" query:"compatible_with_image_id,optional"`
	Architectures         *[]types.String                                                         `tfsdk:"architectures" query:"architectures,optional"`
	OsTypes               *[]types.String                                                         `tfsdk:"os_types" query:"os_types,optional"`
	RegionIDs             *[]types.Int64                                                          `tfsdk:"region_ids" query:"region_ids,optional"`
	CPUThreads            *CloudBaremetalFlavorsCPUThreadsDataSourceModel                         `tfsdk:"cpu_threads" query:"cpu_threads,optional"`
	Name                  *CloudBaremetalFlavorsNameDataSourceModel                               `tfsdk:"name" query:"name,optional"`
	RamMib                *CloudBaremetalFlavorsRamMibDataSourceModel                             `tfsdk:"ram_mib" query:"ram_mib,optional"`
	OrderBy               types.String                                                            `tfsdk:"order_by" query:"order_by,computed_optional"`
	MaxItems              types.Int64                                                             `tfsdk:"max_items"`
	Items                 customfield.NestedObjectList[CloudBaremetalFlavorsItemsDataSourceModel] `tfsdk:"items"`
}

func (m *CloudBaremetalFlavorsDataSourceModel) toListParams(_ context.Context) (params cloud.BaremetalFlavorListParams, diags diag.Diagnostics) {
	mArchitectures := []string{}
	if m.Architectures != nil {
		for _, item := range *m.Architectures {
			mArchitectures = append(mArchitectures, string(item.ValueString()))
		}
	}
	mOsTypes := []string{}
	if m.OsTypes != nil {
		for _, item := range *m.OsTypes {
			mOsTypes = append(mOsTypes, string(item.ValueString()))
		}
	}
	mRegionIDs := []int64{}
	if m.RegionIDs != nil {
		for _, item := range *m.RegionIDs {
			mRegionIDs = append(mRegionIDs, item.ValueInt64())
		}
	}

	params = cloud.BaremetalFlavorListParams{
		Architectures: mArchitectures,
		OsTypes:       mOsTypes,
		RegionIDs:     mRegionIDs,
	}

	if !m.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(m.ProjectID.ValueInt64())
	}
	if !m.CompatibleWithImageID.IsNull() {
		params.CompatibleWithImageID = param.NewOpt(m.CompatibleWithImageID.ValueString())
	}
	if m.CPUThreads != nil {
		paramsCPUThreads := cloud.BaremetalFlavorListParamsCPUThreads{}
		if !m.CPUThreads.Gt.IsNull() {
			paramsCPUThreads.Gt = param.NewOpt(m.CPUThreads.Gt.ValueInt64())
		}
		if !m.CPUThreads.Gte.IsNull() {
			paramsCPUThreads.Gte = param.NewOpt(m.CPUThreads.Gte.ValueInt64())
		}
		if !m.CPUThreads.Lt.IsNull() {
			paramsCPUThreads.Lt = param.NewOpt(m.CPUThreads.Lt.ValueInt64())
		}
		if !m.CPUThreads.Lte.IsNull() {
			paramsCPUThreads.Lte = param.NewOpt(m.CPUThreads.Lte.ValueInt64())
		}
		params.CPUThreads = paramsCPUThreads
	}
	if m.Name != nil {
		paramsName := cloud.BaremetalFlavorListParamsName{}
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
		params.OrderBy = cloud.BaremetalFlavorListParamsOrderBy(m.OrderBy.ValueString())
	}
	if m.RamMib != nil {
		paramsRamMib := cloud.BaremetalFlavorListParamsRamMib{}
		if !m.RamMib.Gt.IsNull() {
			paramsRamMib.Gt = param.NewOpt(m.RamMib.Gt.ValueInt64())
		}
		if !m.RamMib.Gte.IsNull() {
			paramsRamMib.Gte = param.NewOpt(m.RamMib.Gte.ValueInt64())
		}
		if !m.RamMib.Lt.IsNull() {
			paramsRamMib.Lt = param.NewOpt(m.RamMib.Lt.ValueInt64())
		}
		if !m.RamMib.Lte.IsNull() {
			paramsRamMib.Lte = param.NewOpt(m.RamMib.Lte.ValueInt64())
		}
		params.RamMib = paramsRamMib
	}

	return
}

type CloudBaremetalFlavorsCPUThreadsDataSourceModel struct {
	Gt  types.Int64 `tfsdk:"gt" json:"gt,optional"`
	Gte types.Int64 `tfsdk:"gte" json:"gte,optional"`
	Lt  types.Int64 `tfsdk:"lt" json:"lt,optional"`
	Lte types.Int64 `tfsdk:"lte" json:"lte,optional"`
}

type CloudBaremetalFlavorsNameDataSourceModel struct {
	Contains *[]types.String `tfsdk:"contains" json:"contains,optional"`
	Exact    *[]types.String `tfsdk:"exact" json:"exact,optional"`
	Prefix   *[]types.String `tfsdk:"prefix" json:"prefix,optional"`
	Suffix   *[]types.String `tfsdk:"suffix" json:"suffix,optional"`
}

type CloudBaremetalFlavorsRamMibDataSourceModel struct {
	Gt  types.Int64 `tfsdk:"gt" json:"gt,optional"`
	Gte types.Int64 `tfsdk:"gte" json:"gte,optional"`
	Lt  types.Int64 `tfsdk:"lt" json:"lt,optional"`
	Lte types.Int64 `tfsdk:"lte" json:"lte,optional"`
}

type CloudBaremetalFlavorsItemsDataSourceModel struct {
	Architecture           types.String                                                                         `tfsdk:"architecture" json:"architecture,computed"`
	Capacity               types.Int64                                                                          `tfsdk:"capacity" json:"capacity,computed"`
	CPUThreads             types.Int64                                                                          `tfsdk:"cpu_threads" json:"cpu_threads,computed"`
	HardwareDescription    customfield.NestedObject[CloudBaremetalFlavorsHardwareDescriptionDataSourceModel]    `tfsdk:"hardware_description" json:"hardware_description,computed"`
	Name                   types.String                                                                         `tfsdk:"name" json:"name,computed"`
	NetworkingCapabilities customfield.NestedObject[CloudBaremetalFlavorsNetworkingCapabilitiesDataSourceModel] `tfsdk:"networking_capabilities" json:"networking_capabilities,computed"`
	OsType                 types.String                                                                         `tfsdk:"os_type" json:"os_type,computed"`
	RamMib                 types.Int64                                                                          `tfsdk:"ram_mib" json:"ram_mib,computed"`
	RegionID               types.Int64                                                                          `tfsdk:"region_id" json:"region_id,computed"`
	ReservedCapacity       types.Int64                                                                          `tfsdk:"reserved_capacity" json:"reserved_capacity,computed"`
	ResourceClass          types.String                                                                         `tfsdk:"resource_class" json:"resource_class,computed"`
}

type CloudBaremetalFlavorsHardwareDescriptionDataSourceModel struct {
	CPU     types.String `tfsdk:"cpu" json:"cpu,computed"`
	Disk    types.String `tfsdk:"disk" json:"disk,computed"`
	License types.String `tfsdk:"license" json:"license,computed"`
	Network types.String `tfsdk:"network" json:"network,computed"`
	Ram     types.String `tfsdk:"ram" json:"ram,computed"`
}

type CloudBaremetalFlavorsNetworkingCapabilitiesDataSourceModel struct {
	AllowedAddressPairs types.Bool `tfsdk:"allowed_address_pairs" json:"allowed_address_pairs,computed"`
	PortSecurity        types.Bool `tfsdk:"port_security" json:"port_security,computed"`
	SecurityGroups      types.Bool `tfsdk:"security_groups" json:"security_groups,computed"`
}
