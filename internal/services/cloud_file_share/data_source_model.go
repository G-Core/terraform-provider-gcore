// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_file_share

import (
	"context"

	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/gcore-go/packages/param"
	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type CloudFileShareDataSourceModel struct {
	ID               types.String                                                         `tfsdk:"id" path:"file_share_id,computed"`
	FileShareID      types.String                                                         `tfsdk:"file_share_id" path:"file_share_id,optional"`
	ProjectID        types.Int64                                                          `tfsdk:"project_id" path:"project_id,required"`
	RegionID         types.Int64                                                          `tfsdk:"region_id" path:"region_id,required"`
	ConnectionPoint  types.String                                                         `tfsdk:"connection_point" json:"connection_point,computed"`
	CreatedAt        types.String                                                         `tfsdk:"created_at" json:"created_at,computed"`
	CreatorTaskID    types.String                                                         `tfsdk:"creator_task_id" json:"creator_task_id,computed"`
	Name             types.String                                                         `tfsdk:"name" json:"name,computed"`
	NetworkID        types.String                                                         `tfsdk:"network_id" json:"network_id,computed"`
	NetworkName      types.String                                                         `tfsdk:"network_name" json:"network_name,computed"`
	Protocol         types.String                                                         `tfsdk:"protocol" json:"protocol,computed"`
	Region           types.String                                                         `tfsdk:"region" json:"region,computed"`
	ShareNetworkName types.String                                                         `tfsdk:"share_network_name" json:"share_network_name,computed"`
	Size             types.Int64                                                          `tfsdk:"size" json:"size,computed"`
	Status           types.String                                                         `tfsdk:"status" json:"status,computed"`
	SubnetID         types.String                                                         `tfsdk:"subnet_id" json:"subnet_id,computed"`
	SubnetName       types.String                                                         `tfsdk:"subnet_name" json:"subnet_name,computed"`
	TypeName         types.String                                                         `tfsdk:"type_name" json:"type_name,computed"`
	VolumeType       types.String                                                         `tfsdk:"volume_type" json:"volume_type,computed"`
	Network          customfield.NestedObject[CloudFileShareNetworkDataSourceModel]       `tfsdk:"network" json:"network,computed"`
	ShareSettings    customfield.NestedObject[CloudFileShareShareSettingsDataSourceModel] `tfsdk:"share_settings" json:"share_settings,computed"`
	Tags             customfield.NestedObjectList[CloudFileShareTagsDataSourceModel]      `tfsdk:"tags" json:"tags,computed"`
	FindOneBy        *CloudFileShareFindOneByDataSourceModel                              `tfsdk:"find_one_by"`
}

func (m *CloudFileShareDataSourceModel) toReadParams(_ context.Context) (params cloud.FileShareGetParams, diags diag.Diagnostics) {
	params = cloud.FileShareGetParams{}

	if !m.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(m.ProjectID.ValueInt64())
	}
	if !m.RegionID.IsNull() {
		params.RegionID = param.NewOpt(m.RegionID.ValueInt64())
	}

	return
}

func (m *CloudFileShareDataSourceModel) toListParams(_ context.Context) (params cloud.FileShareListParams, diags diag.Diagnostics) {
	params = cloud.FileShareListParams{}

	if !m.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(m.ProjectID.ValueInt64())
	}
	if !m.RegionID.IsNull() {
		params.RegionID = param.NewOpt(m.RegionID.ValueInt64())
	}
	if !m.FindOneBy.Name.IsNull() {
		params.Name = param.NewOpt(m.FindOneBy.Name.ValueString())
	}
	if !m.FindOneBy.TypeName.IsNull() {
		params.TypeName = cloud.FileShareListParamsTypeName(m.FindOneBy.TypeName.ValueString())
	}

	return
}

type CloudFileShareNetworkDataSourceModel struct {
	NetworkID   types.String `tfsdk:"network_id" json:"network_id,computed"`
	NetworkName types.String `tfsdk:"network_name" json:"network_name,computed"`
	SubnetID    types.String `tfsdk:"subnet_id" json:"subnet_id,computed"`
	SubnetName  types.String `tfsdk:"subnet_name" json:"subnet_name,computed"`
}

type CloudFileShareShareSettingsDataSourceModel struct {
	TypeName          types.String                                                              `tfsdk:"type_name" json:"type_name,computed"`
	Gid               types.Int64                                                               `tfsdk:"gid" json:"gid,computed"`
	Projid            types.Int64                                                               `tfsdk:"projid" json:"projid,computed"`
	Uid               types.Int64                                                               `tfsdk:"uid" json:"uid,computed"`
	AllowedCharacters types.String                                                              `tfsdk:"allowed_characters" json:"allowed_characters,computed"`
	PathLength        types.String                                                              `tfsdk:"path_length" json:"path_length,computed"`
	Quota             customfield.NestedObject[CloudFileShareShareSettingsQuotaDataSourceModel] `tfsdk:"quota" json:"quota,computed"`
	RootSquash        types.Bool                                                                `tfsdk:"root_squash" json:"root_squash,computed"`
	TrashAccess       types.Bool                                                                `tfsdk:"trash_access" json:"trash_access,computed"`
}

type CloudFileShareShareSettingsQuotaDataSourceModel struct {
	DefaultGroupQuota customfield.NestedObject[CloudFileShareShareSettingsQuotaDefaultGroupQuotaDataSourceModel] `tfsdk:"default_group_quota" json:"default_group_quota,computed"`
	DefaultUserQuota  customfield.NestedObject[CloudFileShareShareSettingsQuotaDefaultUserQuotaDataSourceModel]  `tfsdk:"default_user_quota" json:"default_user_quota,computed"`
	Overrides         customfield.NestedObjectList[CloudFileShareShareSettingsQuotaOverridesDataSourceModel]     `tfsdk:"overrides" json:"overrides,computed"`
}

type CloudFileShareShareSettingsQuotaDefaultGroupQuotaDataSourceModel struct {
	GracePeriod types.String `tfsdk:"grace_period" json:"grace_period,computed"`
	HardLimit   types.Int64  `tfsdk:"hard_limit" json:"hard_limit,computed"`
	SoftLimit   types.Int64  `tfsdk:"soft_limit" json:"soft_limit,computed"`
}

type CloudFileShareShareSettingsQuotaDefaultUserQuotaDataSourceModel struct {
	GracePeriod types.String `tfsdk:"grace_period" json:"grace_period,computed"`
	HardLimit   types.Int64  `tfsdk:"hard_limit" json:"hard_limit,computed"`
	SoftLimit   types.Int64  `tfsdk:"soft_limit" json:"soft_limit,computed"`
}

type CloudFileShareShareSettingsQuotaOverridesDataSourceModel struct {
	GracePeriod    types.String `tfsdk:"grace_period" json:"grace_period,computed"`
	HardLimit      types.Int64  `tfsdk:"hard_limit" json:"hard_limit,computed"`
	Identifier     types.Int64  `tfsdk:"identifier" json:"identifier,computed"`
	IdentifierType types.String `tfsdk:"identifier_type" json:"identifier_type,computed"`
	SoftLimit      types.Int64  `tfsdk:"soft_limit" json:"soft_limit,computed"`
	State          types.String `tfsdk:"state" json:"state,computed"`
}

type CloudFileShareTagsDataSourceModel struct {
	Key      types.String `tfsdk:"key" json:"key,computed"`
	ReadOnly types.Bool   `tfsdk:"read_only" json:"read_only,computed"`
	Value    types.String `tfsdk:"value" json:"value,computed"`
}

type CloudFileShareFindOneByDataSourceModel struct {
	Name     types.String `tfsdk:"name" query:"name,optional"`
	TypeName types.String `tfsdk:"type_name" query:"type_name,optional"`
}
