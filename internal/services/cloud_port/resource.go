// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_port

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/G-Core/gcore-go"
	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/gcore-go/option"
	"github.com/G-Core/gcore-go/packages/param"
	"github.com/G-Core/terraform-provider-gcore/internal/apijson"
	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/G-Core/terraform-provider-gcore/internal/importpath"
	"github.com/G-Core/terraform-provider-gcore/internal/logging"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.ResourceWithConfigure = (*CloudPortResource)(nil)
var _ resource.ResourceWithModifyPlan = (*CloudPortResource)(nil)
var _ resource.ResourceWithImportState = (*CloudPortResource)(nil)

func NewResource() resource.Resource {
	return &CloudPortResource{}
}

// CloudPortResource defines the resource implementation.
type CloudPortResource struct {
	client *gcore.Client
}

func (r *CloudPortResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_cloud_port"
}

func (r *CloudPortResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *CloudPortResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *CloudPortModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	params := cloud.PortNewParams{}

	if !data.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(data.ProjectID.ValueInt64())
	}

	dataBytes, err := data.MarshalJSON()
	if err != nil {
		resp.Diagnostics.AddError("failed to serialize http request", err.Error())
		return
	}
	port, err := r.client.Cloud.Ports.NewAndPoll(
		ctx,
		params,
		option.WithRequestBody("application/json", dataBytes),
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if err != nil {
		resp.Diagnostics.AddError("failed to make http request", err.Error())
		return
	}
	resp.Diagnostics.Append(hydrate(ctx, data, port, true)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *CloudPortResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *CloudPortModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	var state *CloudPortModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	params := cloud.PortUpdateParams{}

	if !data.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(data.ProjectID.ValueInt64())
	}

	dataBytes, err := data.MarshalJSONForUpdate(*state)
	if err != nil {
		resp.Diagnostics.AddError("failed to serialize http request", err.Error())
		return
	}
	port, err := r.client.Cloud.Ports.UpdateAndPoll(
		ctx,
		data.ID.ValueString(),
		params,
		option.WithRequestBody("application/json", dataBytes),
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if err != nil {
		resp.Diagnostics.AddError("failed to make http request", err.Error())
		return
	}
	resp.Diagnostics.Append(hydrate(ctx, data, port, true)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *CloudPortResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *CloudPortModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	params := cloud.PortGetParams{}

	if !data.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(data.ProjectID.ValueInt64())
	}

	port, err := r.client.Cloud.Ports.Get(
		ctx,
		data.ID.ValueString(),
		params,
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if isNotFound(err) {
		resp.Diagnostics.AddWarning("Resource not found", "The resource was not found on the server and will be removed from state.")
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("failed to make http request", err.Error())
		return
	}
	resp.Diagnostics.Append(hydrate(ctx, data, port, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *CloudPortResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *CloudPortModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	params := cloud.PortDeleteParams{}

	if !data.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(data.ProjectID.ValueInt64())
	}

	// The provider deletes only this port. It does not detach it or change other ports, so the API
	// rejects the delete of an attached port or of an address in the address pairs of another port.
	err := r.client.Cloud.Ports.DeleteAndPoll(
		ctx,
		data.ID.ValueString(),
		params,
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if err != nil {
		resp.Diagnostics.AddError("failed to make http request", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *CloudPortResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	var data = new(CloudPortModel)

	path_project_id := int64(0)
	path_port_id := ""
	diags := importpath.ParseImportID(
		req.ID,
		"<project_id>/<port_id>",
		&path_project_id,
		&path_port_id,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.ProjectID = types.Int64Value(path_project_id)
	data.ID = types.StringValue(path_port_id)

	port, err := r.client.Cloud.Ports.Get(
		ctx,
		path_port_id,
		cloud.PortGetParams{
			ProjectID: param.NewOpt(path_project_id),
		},
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if err != nil {
		resp.Diagnostics.AddError("failed to make http request", err.Error())
		return
	}
	resp.Diagnostics.Append(hydrate(ctx, data, port, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// ModifyPlan keeps the addresses of unchanged IP assignments, see planIPAssignments.
func (r *CloudPortResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}

	var config, state *CloudPortModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if config.IPAssignments.IsNullOrUnknown() || state.IPAssignments.IsNullOrUnknown() {
		return
	}

	configEntries, diags := config.IPAssignments.AsStructSliceT(ctx)
	resp.Diagnostics.Append(diags...)
	stateEntries, diags := state.IPAssignments.AsStructSliceT(ctx)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	planned, diags := customfield.NewObjectList(ctx, planIPAssignments(configEntries, stateEntries))
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("ip_assignments"), planned)...)
}

// hydrate writes the port of the API to data. With computedOnly it keeps the planned input values,
// as after a create or an update. The IP assignments keep the order of the plan or the state.
func hydrate(ctx context.Context, data *CloudPortModel, port *cloud.Port, computedOnly bool) (diags diag.Diagnostics) {
	var prior []CloudPortIPAssignmentsModel
	if !data.IPAssignments.IsNullOrUnknown() {
		prior, diags = data.IPAssignments.AsStructSliceT(ctx)
		if diags.HasError() {
			return diags
		}
	}

	unmarshal := apijson.Unmarshal
	if computedOnly {
		unmarshal = apijson.UnmarshalComputed
	}
	if err := unmarshal([]byte(port.RawJSON()), data); err != nil {
		diags.AddError("failed to deserialize http request", err.Error())
		return diags
	}

	if prior != nil {
		assignments, d := customfield.NewObjectList(ctx, matchIPAssignments(prior, port.IPAssignments))
		diags.Append(d...)
		data.IPAssignments = assignments
	}
	return diags
}

func isNotFound(err error) bool {
	var apiErr *gcore.Error
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound
}
