// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_port

import (
	"github.com/G-Core/terraform-provider-gcore/internal/apijson"
	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type CloudPortModel struct {
	ID                  types.String                                                   `tfsdk:"id" json:"id,computed"`
	ProjectID           types.Int64                                                    `tfsdk:"project_id" path:"project_id,required"`
	RegionID            types.Int64                                                    `tfsdk:"region_id" json:"region_id,required"`
	NetworkID           types.String                                                   `tfsdk:"network_id" json:"network_id,computed_optional"`
	PortSecurityEnabled types.Bool                                                     `tfsdk:"port_security_enabled" json:"port_security_enabled,computed_optional"`
	SecurityGroupIDs    customfield.Set[types.String]                                  `tfsdk:"security_group_ids" json:"security_group_ids,computed_optional"`
	Tags                customfield.Map[types.String]                                  `tfsdk:"tags" json:"tags,computed_optional"`
	AllowedAddressPairs customfield.NestedObjectSet[CloudPortAllowedAddressPairsModel] `tfsdk:"allowed_address_pairs" json:"allowed_address_pairs,computed_optional"`
	IPAssignments       customfield.NestedObjectList[CloudPortIPAssignmentsModel]      `tfsdk:"ip_assignments" json:"ip_assignments,computed_optional"`
	CreatedAt           timetypes.RFC3339                                              `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	MacAddress          types.String                                                   `tfsdk:"mac_address" json:"mac_address,computed"`
	UpdatedAt           timetypes.RFC3339                                              `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	SystemTags          customfield.Map[types.String]                                  `tfsdk:"system_tags" json:"system_tags,computed"`
	AttachedTo          customfield.NestedObject[CloudPortAttachedToModel]             `tfsdk:"attached_to" json:"attached_to,computed"`
	Capabilities        customfield.NestedObject[CloudPortCapabilitiesModel]           `tfsdk:"capabilities" json:"capabilities,computed"`
	ManagedBy           customfield.NestedObject[CloudPortManagedByModel]              `tfsdk:"managed_by" json:"managed_by,computed"`
}

func (m CloudPortModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m CloudPortModel) MarshalJSONForUpdate(state CloudPortModel) (data []byte, err error) {
	return apijson.MarshalForPatch(m, state)
}

type CloudPortAllowedAddressPairsModel struct {
	IPAddress types.String `tfsdk:"ip_address" json:"ip_address,computed_optional"`
}

type CloudPortIPAssignmentsModel struct {
	SubnetID  types.String `tfsdk:"subnet_id" json:"subnet_id,computed_optional"`
	IPAddress types.String `tfsdk:"ip_address" json:"ip_address,computed_optional"`
}

type CloudPortAttachedToModel struct {
	ResourceID   types.String                                            `tfsdk:"resource_id" json:"resource_id,computed"`
	ResourceType types.String                                            `tfsdk:"resource_type" json:"resource_type,computed"`
	Trunk        customfield.NestedObject[CloudPortAttachedToTrunkModel] `tfsdk:"trunk" json:"trunk,computed"`
}

type CloudPortAttachedToTrunkModel struct {
	Role         types.String `tfsdk:"role" json:"role,computed"`
	ParentPortID types.String `tfsdk:"parent_port_id" json:"parent_port_id,computed"`
}

type CloudPortCapabilitiesModel struct {
	AllowedAddressPairs types.Bool `tfsdk:"allowed_address_pairs" json:"allowed_address_pairs,computed"`
	PortSecurity        types.Bool `tfsdk:"port_security" json:"port_security,computed"`
	SecurityGroups      types.Bool `tfsdk:"security_groups" json:"security_groups,computed"`
}

type CloudPortManagedByModel struct {
	ResourceID   types.String `tfsdk:"resource_id" json:"resource_id,computed"`
	ResourceName types.String `tfsdk:"resource_name" json:"resource_name,computed"`
	Type         types.String `tfsdk:"type" json:"type,computed"`
}
