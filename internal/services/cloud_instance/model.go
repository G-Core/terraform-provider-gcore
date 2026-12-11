// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_instance

import (
	"github.com/G-Core/terraform-provider-gcore/internal/apijson"
	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type CloudInstanceModel struct {
	ID                types.String                                          `tfsdk:"id" json:"id,computed"`
	ProjectID         types.Int64                                           `tfsdk:"project_id" path:"project_id,required"`
	BootVolumeID      types.String                                          `tfsdk:"boot_volume_id" json:"boot_volume_id,required"`
	RegionID          types.Int64                                           `tfsdk:"region_id" json:"region_id,required"`
	Password          types.String                                          `tfsdk:"password_wo" json:"password,optional,no_refresh"`
	PasswordWoVersion types.Int64                                           `tfsdk:"password_wo_version"`
	SSHKeyID          types.String                                          `tfsdk:"ssh_key_id" json:"ssh_key_id,optional"`
	UserData          types.String                                          `tfsdk:"user_data" json:"user_data,optional,no_refresh"`
	FlavorName        types.String                                          `tfsdk:"flavor_name" json:"flavor_name,required"`
	Interfaces        *[]*CloudInstanceInterfacesModel                      `tfsdk:"interfaces" json:"interfaces,required"`
	PlacementGroupID  types.String                                          `tfsdk:"placement_group_id" json:"placement_group_id,optional"`
	Name              types.String                                          `tfsdk:"name" json:"name,computed_optional"`
	DataVolumeIDs     customfield.List[types.String]                        `tfsdk:"data_volume_ids" json:"data_volume_ids,computed_optional"`
	Tags              customfield.Map[types.String]                         `tfsdk:"tags" json:"tags,computed_optional"`
	CreatedAt         timetypes.RFC3339                                     `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Status            types.String                                          `tfsdk:"status" json:"status,computed"`
	UpdatedAt         timetypes.RFC3339                                     `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	SystemTags        customfield.Map[types.String]                         `tfsdk:"system_tags" json:"system_tags,computed"`
	ManagedBy         customfield.NestedObject[CloudInstanceManagedByModel] `tfsdk:"managed_by" json:"managed_by,computed"`
}

func (m CloudInstanceModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m CloudInstanceModel) MarshalJSONForUpdate(state CloudInstanceModel) (data []byte, err error) {
	return apijson.MarshalForPatch(m, state)
}

type CloudInstanceInterfacesModel struct {
	PortID types.String `tfsdk:"port_id" json:"port_id,required"`
}

type CloudInstanceManagedByModel struct {
	ResourceID   types.String `tfsdk:"resource_id" json:"resource_id,computed"`
	ResourceName types.String `tfsdk:"resource_name" json:"resource_name,computed"`
	Type         types.String `tfsdk:"type" json:"type,computed"`
}
