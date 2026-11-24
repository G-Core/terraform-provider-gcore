// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_placement_group

import (
	"context"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*CloudPlacementGroupsDataSource)(nil)

func ListDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Placement groups set an affinity or anti-affinity policy for virtual machines, in any region of the project.",
		Attributes: map[string]schema.Attribute{
			"project_id": schema.Int64Attribute{
				Description: "Project ID.",
				Optional:    true,
			},
			"managed": schema.BoolAttribute{
				Description: "Filter placement groups that a service operates (true) or not (false).",
				Optional:    true,
			},
			"managed_by": schema.StringAttribute{
				Description: "Filter by the type of the managing service.\nAvailable values: \"system\".",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("system"),
				},
			},
			"ids": schema.ListAttribute{
				Description: "Filter by one or more placement group IDs (exact match).",
				Optional:    true,
				ElementType: types.StringType,
			},
			"member_ids": schema.ListAttribute{
				Description: "Filter to placement groups containing any of these instance UUIDs.",
				Optional:    true,
				ElementType: types.StringType,
			},
			"policies": schema.ListAttribute{
				Description: "Filter by one or more placement policies.",
				Optional:    true,
				Validators: []validator.List{
					listvalidator.ValueStringsAre(
						stringvalidator.OneOfCaseInsensitive(
							"affinity",
							"anti-affinity",
							"soft-affinity",
							"soft-anti-affinity",
						),
					),
				},
				ElementType: types.StringType,
			},
			"region_ids": schema.ListAttribute{
				Description: "Filter by one or more region IDs. Omit to list across all regions.",
				Optional:    true,
				ElementType: types.Int64Type,
			},
			"name": schema.SingleNestedAttribute{
				Description: "Operator-based name filter, e.g. `name[contains]=web`, `name[prefix]=prod-`. Case-insensitive.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"contains": schema.ListAttribute{
						Description: "Case-insensitive substring, e.g. `[contains]=web`. Repeat the key to match any substring.",
						Optional:    true,
						ElementType: types.StringType,
					},
					"exact": schema.ListAttribute{
						Description: "Case-insensitive exact match, e.g. `[exact]=web-1`. Repeat the key to match any of several.",
						Optional:    true,
						ElementType: types.StringType,
					},
					"prefix": schema.ListAttribute{
						Description: "Case-insensitive starts-with, e.g. `[prefix]=prod-`. Repeat the key to match any prefix.",
						Optional:    true,
						ElementType: types.StringType,
					},
					"suffix": schema.ListAttribute{
						Description: "Case-insensitive ends-with, e.g. `[suffix]=-db`. Repeat the key to match any suffix.",
						Optional:    true,
						ElementType: types.StringType,
					},
				},
			},
			"order_by": schema.StringAttribute{
				Description: "Sort field and direction.\nAvailable values: \"created_at.asc\", \"created_at.desc\", \"name.asc\", \"name.desc\", \"region_id.asc\", \"region_id.desc\", \"updated_at.asc\", \"updated_at.desc\".",
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"created_at.asc",
						"created_at.desc",
						"name.asc",
						"name.desc",
						"region_id.asc",
						"region_id.desc",
						"updated_at.asc",
						"updated_at.desc",
					),
				},
			},
			"max_items": schema.Int64Attribute{
				Description: "Max items to fetch, default: 1000",
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
				},
			},
			"items": schema.ListNestedAttribute{
				Description: "The items returned by the data source",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectListType[CloudPlacementGroupsItemsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: "Placement group ID.",
							Computed:    true,
						},
						"created_at": schema.StringAttribute{
							Description: "Datetime when the placement group was first seen.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
						"managed_by": schema.SingleNestedAttribute{
							Description: "Service that operates this placement group. A managed group is read-only and you cannot delete it. Null when you operate the group.",
							Computed:    true,
							CustomType:  customfield.NewNestedObjectType[CloudPlacementGroupsManagedByDataSourceModel](ctx),
							Attributes: map[string]schema.Attribute{
								"type": schema.StringAttribute{
									Description: "Type of the managing service.\nAvailable values: \"system\".",
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive("system"),
									},
								},
							},
						},
						"member_ids": schema.ListAttribute{
							Description: "UUIDs of the instances that are members of this placement group, sorted ascending.",
							Computed:    true,
							CustomType:  customfield.NewListType[types.String](ctx),
							ElementType: types.StringType,
						},
						"name": schema.StringAttribute{
							Description: "Placement group name.",
							Computed:    true,
						},
						"policy": schema.StringAttribute{
							Description: "Placement policy: affinity, anti-affinity, soft-affinity, or soft-anti-affinity.\nAvailable values: \"affinity\", \"anti-affinity\", \"soft-affinity\", \"soft-anti-affinity\".",
							Computed:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"affinity",
									"anti-affinity",
									"soft-affinity",
									"soft-anti-affinity",
								),
							},
						},
						"region_id": schema.Int64Attribute{
							Description: "Region ID.",
							Computed:    true,
						},
						"updated_at": schema.StringAttribute{
							Description: "Datetime when the placement group last changed.",
							Computed:    true,
							CustomType:  timetypes.RFC3339Type{},
						},
					},
				},
			},
		},
	}
}

func (d *CloudPlacementGroupsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = ListDataSourceSchema(ctx)
}

func (d *CloudPlacementGroupsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
