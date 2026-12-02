package cloud_network_router

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
)

var (
	gatewayPath   = path.Root("external_gateway_info")
	networkIDPath = gatewayPath.AtName("network_id")
)

// validateGatewayPlan rejects a plan that adds an external gateway to an
// existing router without network_id. The platform picks the network only on
// create, and the router PATCH endpoint requires network_id, so the update
// would fail at apply time
func validateGatewayPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	// create can let the platform pick the network, and destroy has no gateway
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}

	replaces, diags := replacesRouter(ctx, req)
	if diags.HasError() || replaces {
		resp.Diagnostics.Append(diags...)
		return
	}

	var configGateway customfield.NestedObject[CloudNetworkRouterExternalGatewayInfoModel]
	var configNetworkID, planNetworkID types.String
	diags.Append(req.Config.GetAttribute(ctx, gatewayPath, &configGateway)...)
	diags.Append(req.Config.GetAttribute(ctx, networkIDPath, &configNetworkID)...)
	diags.Append(req.Plan.GetAttribute(ctx, networkIDPath, &planNetworkID)...)
	if diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}

	// UseStateForUnknown fills an omitted network_id from state. It stays null
	// or unknown only when state has no network, so the plan adds a new gateway
	if configGateway.IsNull() || configGateway.IsUnknown() || !configNetworkID.IsNull() || planNetworkID.ValueString() != "" {
		return
	}
	resp.Diagnostics.AddAttributeError(
		networkIDPath,
		"Missing external network for the router gateway",
		"The platform picks the external network only when it creates a router. "+
			"To add an external gateway to an existing router, set external_gateway_info.network_id. "+
			"To find one, use the gcore_cloud_networks data source with external = true, owned_by = \"any\" and order_by = \"priority.desc\". "+
			"Its first item is the network that the platform picks on create.",
	)
}

// replacesRouter reports whether the plan replaces the router. Terraform then
// plans the new router again as a create, which can let the platform pick the
// network. The resource-level ModifyPlan can't see the RequiresReplace paths of
// attribute plan modifiers, so repeat the RequiresReplaceIfConfigured rule of
// project_id and region_id: a configured value that differs from state
func replacesRouter(ctx context.Context, req resource.ModifyPlanRequest) (bool, diag.Diagnostics) {
	var diags diag.Diagnostics
	for _, attr := range []path.Path{path.Root("project_id"), path.Root("region_id")} {
		var config, plan, state types.Int64
		diags.Append(req.Config.GetAttribute(ctx, attr, &config)...)
		diags.Append(req.Plan.GetAttribute(ctx, attr, &plan)...)
		diags.Append(req.State.GetAttribute(ctx, attr, &state)...)
		if diags.HasError() {
			return false, diags
		}
		if !config.IsNull() && !plan.Equal(state) {
			return true, diags
		}
	}
	return false, diags
}
