// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_instance_flavor

import (
	"context"

	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/gcore-go/packages/param"
	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type CloudInstanceFlavorsResultsListDataSourceEnvelope struct {
	Results customfield.NestedObjectList[CloudInstanceFlavorsItemsDataSourceModel] `json:"results,computed"`
}

type CloudInstanceFlavorsDataSourceModel struct {
	ProjectID                  types.Int64                                                            `tfsdk:"project_id" path:"project_id,optional"`
	Available                  types.Bool                                                             `tfsdk:"available" query:"available,optional"`
	CompatibleWithBootVolumeID types.String                                                           `tfsdk:"compatible_with_boot_volume_id" query:"compatible_with_boot_volume_id,optional"`
	CompatibleWithImageID      types.String                                                           `tfsdk:"compatible_with_image_id" query:"compatible_with_image_id,optional"`
	CompatibleWithSnapshotID   types.String                                                           `tfsdk:"compatible_with_snapshot_id" query:"compatible_with_snapshot_id,optional"`
	Architectures              *[]types.String                                                        `tfsdk:"architectures" query:"architectures,optional"`
	OsTypes                    *[]types.String                                                        `tfsdk:"os_types" query:"os_types,optional"`
	RegionIDs                  *[]types.Int64                                                         `tfsdk:"region_ids" query:"region_ids,optional"`
	Name                       *CloudInstanceFlavorsNameDataSourceModel                               `tfsdk:"name" query:"name,optional"`
	RamMib                     *CloudInstanceFlavorsRamMibDataSourceModel                             `tfsdk:"ram_mib" query:"ram_mib,optional"`
	Vcpus                      *CloudInstanceFlavorsVcpusDataSourceModel                              `tfsdk:"vcpus" query:"vcpus,optional"`
	OrderBy                    types.String                                                           `tfsdk:"order_by" query:"order_by,computed_optional"`
	MaxItems                   types.Int64                                                            `tfsdk:"max_items"`
	Items                      customfield.NestedObjectList[CloudInstanceFlavorsItemsDataSourceModel] `tfsdk:"items"`
}

func (m *CloudInstanceFlavorsDataSourceModel) toListParams(_ context.Context) (params cloud.InstanceFlavorListParams, diags diag.Diagnostics) {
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

	params = cloud.InstanceFlavorListParams{
		Architectures: mArchitectures,
		OsTypes:       mOsTypes,
		RegionIDs:     mRegionIDs,
	}

	if !m.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(m.ProjectID.ValueInt64())
	}
	if !m.Available.IsNull() {
		params.Available = param.NewOpt(m.Available.ValueBool())
	}
	if !m.CompatibleWithBootVolumeID.IsNull() {
		params.CompatibleWithBootVolumeID = param.NewOpt(m.CompatibleWithBootVolumeID.ValueString())
	}
	if !m.CompatibleWithImageID.IsNull() {
		params.CompatibleWithImageID = param.NewOpt(m.CompatibleWithImageID.ValueString())
	}
	if !m.CompatibleWithSnapshotID.IsNull() {
		params.CompatibleWithSnapshotID = param.NewOpt(m.CompatibleWithSnapshotID.ValueString())
	}
	if m.Name != nil {
		paramsName := cloud.InstanceFlavorListParamsName{}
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
		params.OrderBy = cloud.InstanceFlavorListParamsOrderBy(m.OrderBy.ValueString())
	}
	if m.RamMib != nil {
		paramsRamMib := cloud.InstanceFlavorListParamsRamMib{}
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
	if m.Vcpus != nil {
		paramsVcpus := cloud.InstanceFlavorListParamsVcpus{}
		if !m.Vcpus.Gt.IsNull() {
			paramsVcpus.Gt = param.NewOpt(m.Vcpus.Gt.ValueInt64())
		}
		if !m.Vcpus.Gte.IsNull() {
			paramsVcpus.Gte = param.NewOpt(m.Vcpus.Gte.ValueInt64())
		}
		if !m.Vcpus.Lt.IsNull() {
			paramsVcpus.Lt = param.NewOpt(m.Vcpus.Lt.ValueInt64())
		}
		if !m.Vcpus.Lte.IsNull() {
			paramsVcpus.Lte = param.NewOpt(m.Vcpus.Lte.ValueInt64())
		}
		params.Vcpus = paramsVcpus
	}

	return
}

type CloudInstanceFlavorsNameDataSourceModel struct {
	Contains *[]types.String `tfsdk:"contains" json:"contains,optional"`
	Exact    *[]types.String `tfsdk:"exact" json:"exact,optional"`
	Prefix   *[]types.String `tfsdk:"prefix" json:"prefix,optional"`
	Suffix   *[]types.String `tfsdk:"suffix" json:"suffix,optional"`
}

type CloudInstanceFlavorsRamMibDataSourceModel struct {
	Gt  types.Int64 `tfsdk:"gt" json:"gt,optional"`
	Gte types.Int64 `tfsdk:"gte" json:"gte,optional"`
	Lt  types.Int64 `tfsdk:"lt" json:"lt,optional"`
	Lte types.Int64 `tfsdk:"lte" json:"lte,optional"`
}

type CloudInstanceFlavorsVcpusDataSourceModel struct {
	Gt  types.Int64 `tfsdk:"gt" json:"gt,optional"`
	Gte types.Int64 `tfsdk:"gte" json:"gte,optional"`
	Lt  types.Int64 `tfsdk:"lt" json:"lt,optional"`
	Lte types.Int64 `tfsdk:"lte" json:"lte,optional"`
}

type CloudInstanceFlavorsItemsDataSourceModel struct {
	Architecture types.String `tfsdk:"architecture" json:"architecture,computed"`
	Available    types.Bool   `tfsdk:"available" json:"available,computed"`
	Name         types.String `tfsdk:"name" json:"name,computed"`
	OsType       types.String `tfsdk:"os_type" json:"os_type,computed"`
	RamMib       types.Int64  `tfsdk:"ram_mib" json:"ram_mib,computed"`
	RegionID     types.Int64  `tfsdk:"region_id" json:"region_id,computed"`
	Vcpus        types.Int64  `tfsdk:"vcpus" json:"vcpus,computed"`
}
