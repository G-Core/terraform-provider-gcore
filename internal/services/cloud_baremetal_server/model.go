// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_baremetal_server

import (
	"github.com/G-Core/terraform-provider-gcore/internal/apijson"
	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type CloudBaremetalServerModel struct {
	ID                types.String                                                 `tfsdk:"id" json:"id,computed"`
	ProjectID         types.Int64                                                  `tfsdk:"project_id" path:"project_id,required"`
	FlavorName        types.String                                                 `tfsdk:"flavor_name" json:"flavor_name,required"`
	ImageID           types.String                                                 `tfsdk:"image_id" json:"image_id,required"`
	RegionID          types.Int64                                                  `tfsdk:"region_id" json:"region_id,required"`
	Password          types.String                                                 `tfsdk:"password_wo" json:"password,optional,no_refresh"`
	PasswordWoVersion types.Int64                                                  `tfsdk:"password_wo_version"`
	SSHKeyID          types.String                                                 `tfsdk:"ssh_key_id" json:"ssh_key_id,optional"`
	UserData          types.String                                                 `tfsdk:"user_data" json:"user_data,optional,no_refresh"`
	Interfaces        *[]*CloudBaremetalServerInterfacesModel                      `tfsdk:"interfaces" json:"interfaces,required"`
	Name              types.String                                                 `tfsdk:"name" json:"name,computed_optional"`
	Tags              customfield.Map[types.String]                                `tfsdk:"tags" json:"tags,computed_optional"`
	CreatedAt         timetypes.RFC3339                                            `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Status            types.String                                                 `tfsdk:"status" json:"status,computed"`
	UpdatedAt         timetypes.RFC3339                                            `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	SystemTags        customfield.Map[types.String]                                `tfsdk:"system_tags" json:"system_tags,computed"`
	ManagedBy         customfield.NestedObject[CloudBaremetalServerManagedByModel] `tfsdk:"managed_by" json:"managed_by,computed"`
}

func (m CloudBaremetalServerModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m CloudBaremetalServerModel) MarshalJSONForUpdate(state CloudBaremetalServerModel) (data []byte, err error) {
	return apijson.MarshalForPatch(m, state)
}

type CloudBaremetalServerInterfacesModel struct {
	PortID    types.String `tfsdk:"port_id" json:"port_id,required"`
	PortGroup types.Int64  `tfsdk:"port_group" json:"port_group,computed_optional"`
}

type CloudBaremetalServerManagedByModel struct {
	ResourceID   types.String `tfsdk:"resource_id" json:"resource_id,computed"`
	ResourceName types.String `tfsdk:"resource_name" json:"resource_name,computed"`
	Type         types.String `tfsdk:"type" json:"type,computed"`
}
