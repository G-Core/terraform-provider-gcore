// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_placement_group

import (
	"github.com/G-Core/terraform-provider-gcore/internal/apijson"
	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type CloudPlacementGroupModel struct {
	ID        types.String                                                `tfsdk:"id" json:"id,computed"`
	ProjectID types.Int64                                                 `tfsdk:"project_id" path:"project_id,required"`
	Name      types.String                                                `tfsdk:"name" json:"name,required"`
	Policy    types.String                                                `tfsdk:"policy" json:"policy,required"`
	RegionID  types.Int64                                                 `tfsdk:"region_id" json:"region_id,required"`
	CreatedAt timetypes.RFC3339                                           `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	UpdatedAt timetypes.RFC3339                                           `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	MemberIDs customfield.List[types.String]                              `tfsdk:"member_ids" json:"member_ids,computed"`
	ManagedBy customfield.NestedObject[CloudPlacementGroupManagedByModel] `tfsdk:"managed_by" json:"managed_by,computed"`
}

func (m CloudPlacementGroupModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m CloudPlacementGroupModel) MarshalJSONForUpdate(state CloudPlacementGroupModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}

type CloudPlacementGroupManagedByModel struct {
	Type types.String `tfsdk:"type" json:"type,computed"`
}
