// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_baremetal_server

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/G-Core/gcore-go"
	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/gcore-go/option"
	"github.com/G-Core/gcore-go/packages/param"
	"github.com/G-Core/terraform-provider-gcore/internal/apijson"
	"github.com/G-Core/terraform-provider-gcore/internal/importpath"
	"github.com/G-Core/terraform-provider-gcore/internal/logging"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.ResourceWithConfigure = (*CloudBaremetalServerResource)(nil)
var _ resource.ResourceWithModifyPlan = (*CloudBaremetalServerResource)(nil)
var _ resource.ResourceWithImportState = (*CloudBaremetalServerResource)(nil)

func NewResource() resource.Resource {
	return &CloudBaremetalServerResource{}
}

// CloudBaremetalServerResource defines the resource implementation.
type CloudBaremetalServerResource struct {
	client *gcore.Client
}

func (r *CloudBaremetalServerResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_cloud_baremetal_server"
}

func (r *CloudBaremetalServerResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*gcore.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"unexpected resource configure type",
			fmt.Sprintf("Expected *gcore.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.client = client
}

func (r *CloudBaremetalServerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *CloudBaremetalServerModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Terraform keeps a write-only value only in the configuration.
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("password_wo"), &data.Password)...)
	if resp.Diagnostics.HasError() {
		return
	}

	params := cloud.BaremetalServerNewParams{}

	if !data.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(data.ProjectID.ValueInt64())
	}

	dataBytes, err := data.MarshalJSON()
	if err != nil {
		resp.Diagnostics.AddError("failed to serialize http request", err.Error())
		return
	}
	res := new(http.Response)
	// The create returns tasks. NewAndPoll waits for them and reads the new server.
	_, err = r.client.Cloud.Baremetal.Servers.NewAndPoll(
		ctx,
		params,
		option.WithRequestBody("application/json", dataBytes),
		option.WithResponseBodyInto(&res),
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if err != nil {
		resp.Diagnostics.AddError("failed to make http request", err.Error())
		return
	}
	bytes, _ := io.ReadAll(res.Body)
	err = apijson.UnmarshalComputed(bytes, &data)
	if err != nil {
		resp.Diagnostics.AddError("failed to deserialize http request", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *CloudBaremetalServerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *CloudBaremetalServerModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	var state *CloudBaremetalServerModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	params := cloud.BaremetalServerUpdateParams{}

	if !data.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(data.ProjectID.ValueInt64())
	}

	// A rebuild applies image_id, ssh_key_id, user_data and the password. The PATCH takes none of them.
	patch := *data
	patch.ImageID, patch.SSHKeyID, patch.UserData, patch.Password = state.ImageID, state.SSHKeyID, state.UserData, state.Password
	dataBytes, err := patch.MarshalJSONForUpdate(*state)
	if err != nil {
		resp.Diagnostics.AddError("failed to serialize http request", err.Error())
		return
	}
	res := new(http.Response)
	rebuild := len(rebuildReasons(*data, *state)) > 0
	// A change of only the rebuild fields leaves the PATCH empty.
	if !rebuild || !isEmptyPatch(dataBytes) {
		// The update returns tasks. UpdateAndPoll waits for them and reads the server.
		_, err = r.client.Cloud.Baremetal.Servers.UpdateAndPoll(
			ctx,
			data.ID.ValueString(),
			params,
			option.WithRequestBody("application/json", dataBytes),
			option.WithResponseBodyInto(&res),
			option.WithMiddleware(logging.Middleware(ctx)),
		)
		if err != nil {
			resp.Diagnostics.AddError("failed to make http request", err.Error())
			return
		}
	}
	if rebuild {
		// Terraform keeps a write-only value only in the configuration.
		var password types.String
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("password_wo"), &password)...)
		if resp.Diagnostics.HasError() {
			return
		}
		// The rebuild returns tasks. RebuildAndPoll waits for them and reads the server.
		_, err = r.client.Cloud.Baremetal.Servers.RebuildAndPoll(
			ctx,
			data.ID.ValueString(),
			rebuildParams(*data, password, params.ProjectID),
			option.WithResponseBodyInto(&res),
			option.WithMiddleware(logging.Middleware(ctx)),
		)
		if err != nil {
			resp.Diagnostics.AddError("failed to make http request", err.Error())
			return
		}
	}
	bytes, _ := io.ReadAll(res.Body)
	err = apijson.UnmarshalComputed(bytes, &data)
	if err != nil {
		resp.Diagnostics.AddError("failed to deserialize http request", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *CloudBaremetalServerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *CloudBaremetalServerModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	params := cloud.BaremetalServerGetParams{}

	if !data.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(data.ProjectID.ValueInt64())
	}

	res := new(http.Response)
	_, err := r.client.Cloud.Baremetal.Servers.Get(
		ctx,
		data.ID.ValueString(),
		params,
		option.WithResponseBodyInto(&res),
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if res != nil && res.StatusCode == 404 {
		resp.Diagnostics.AddWarning("Resource not found", "The resource was not found on the server and will be removed from state.")
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("failed to make http request", err.Error())
		return
	}
	bytes, _ := io.ReadAll(res.Body)
	err = apijson.Unmarshal(bytes, &data)
	if err != nil {
		resp.Diagnostics.AddError("failed to deserialize http request", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *CloudBaremetalServerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *CloudBaremetalServerModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	params := cloud.BaremetalServerDeleteParams{}

	if !data.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(data.ProjectID.ValueInt64())
	}

	// The delete returns tasks, and keeps the ports and the floating IPs of the server.
	err := r.client.Cloud.Baremetal.Servers.DeleteAndPoll(
		ctx,
		data.ID.ValueString(),
		params,
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if err != nil {
		resp.Diagnostics.AddError("failed to make http request", err.Error())
		return
	}
}

func (r *CloudBaremetalServerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	var data = new(CloudBaremetalServerModel)

	path_project_id := int64(0)
	path_server_id := ""
	diags := importpath.ParseImportID(
		req.ID,
		"<project_id>/<server_id>",
		&path_project_id,
		&path_server_id,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.ProjectID = types.Int64Value(path_project_id)
	data.ID = types.StringValue(path_server_id)

	res := new(http.Response)
	_, err := r.client.Cloud.Baremetal.Servers.Get(
		ctx,
		path_server_id,
		cloud.BaremetalServerGetParams{
			ProjectID: param.NewOpt(path_project_id),
		},
		option.WithResponseBodyInto(&res),
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if err != nil {
		resp.Diagnostics.AddError("failed to make http request", err.Error())
		return
	}
	bytes, _ := io.ReadAll(res.Body)
	err = apijson.Unmarshal(bytes, &data)
	if err != nil {
		resp.Diagnostics.AddError("failed to deserialize http request", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// ModifyPlan keeps the port group of each interface that stays on the server. Without it every
// update plans the group as unknown and sends the interfaces again.
func (r *CloudBaremetalServerResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}

	var plan, state *CloudBaremetalServerModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() || plan.Interfaces == nil || state.Interfaces == nil {
		return
	}

	if keepPortGroups(*plan.Interfaces, *state.Interfaces) {
		resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("interfaces"), plan.Interfaces)...)
	}

	if reasons := rebuildReasons(*plan, *state); len(reasons) > 0 {
		resp.Diagnostics.AddWarning(
			"Applying this change erases the local disk of the server",
			fmt.Sprintf("A change of %s rebuilds or replaces the server, and both write the OS image to the local disk again: "+
				"all data on the disk is lost.", strings.Join(reasons, ", ")),
		)
	}

	// The API accepts a new group for an attached port and changes nothing, so the next plan
	// shows the same change again. Stop at plan time instead.
	for _, portID := range movedPortGroups(*plan.Interfaces, *state.Interfaces) {
		resp.Diagnostics.AddAttributeError(
			path.Root("interfaces"),
			"Port group of an attached port cannot change",
			fmt.Sprintf("The port %s is attached to the server, and the API does not move an attached port to another port group. "+
				"Remove the interface, apply, then add it again with the new port_group.", portID),
		)
	}
}

// movedPortGroups returns the ports that are in the state and in the plan with different known groups.
func movedPortGroups(plan, state []*CloudBaremetalServerInterfacesModel) (moved []string) {
	groups := make(map[string]types.Int64, len(state))
	for _, iface := range state {
		if iface != nil && !iface.PortID.IsNull() && !iface.PortID.IsUnknown() {
			groups[iface.PortID.ValueString()] = iface.PortGroup
		}
	}
	for _, iface := range plan {
		if iface == nil || iface.PortID.IsUnknown() || iface.PortGroup.IsUnknown() || iface.PortGroup.IsNull() {
			continue
		}
		group, ok := groups[iface.PortID.ValueString()]
		if ok && !group.IsNull() && !group.Equal(iface.PortGroup) {
			moved = append(moved, iface.PortID.ValueString())
		}
	}
	return moved
}

// keepPortGroups gives each planned interface with an unknown port group the group that the same
// port has in the state. It reports whether it changed the plan.
func keepPortGroups(plan, state []*CloudBaremetalServerInterfacesModel) (changed bool) {
	groups := make(map[string]types.Int64, len(state))
	for _, iface := range state {
		if iface != nil && !iface.PortID.IsNull() && !iface.PortID.IsUnknown() {
			groups[iface.PortID.ValueString()] = iface.PortGroup
		}
	}
	for _, iface := range plan {
		if iface == nil || !iface.PortGroup.IsUnknown() || iface.PortID.IsUnknown() {
			continue
		}
		if group, ok := groups[iface.PortID.ValueString()]; ok {
			iface.PortGroup = group
			changed = true
		}
	}
	return changed
}

// isEmptyPatch reports whether an update body has no fields.
func isEmptyPatch(body []byte) bool {
	trimmed := strings.TrimSpace(string(body))
	return trimmed == "" || trimmed == "{}" || trimmed == "null"
}
