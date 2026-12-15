// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cloud_gpu_baremetal_cluster

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/G-Core/gcore-go"
	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/gcore-go/option"
	"github.com/G-Core/gcore-go/packages/param"
	"github.com/G-Core/terraform-provider-gcore/internal/apijson"
	"github.com/G-Core/terraform-provider-gcore/internal/custom"
	"github.com/G-Core/terraform-provider-gcore/internal/customvalidator"
	"github.com/G-Core/terraform-provider-gcore/internal/importpath"
	"github.com/G-Core/terraform-provider-gcore/internal/logging"
	"github.com/G-Core/terraform-provider-gcore/internal/userdata"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.ResourceWithConfigure = (*CloudGPUBaremetalClusterResource)(nil)
var _ resource.ResourceWithModifyPlan = (*CloudGPUBaremetalClusterResource)(nil)
var _ resource.ResourceWithImportState = (*CloudGPUBaremetalClusterResource)(nil)

func NewResource() resource.Resource {
	return &CloudGPUBaremetalClusterResource{}
}

// CloudGPUBaremetalClusterResource defines the resource implementation.
type CloudGPUBaremetalClusterResource struct {
	client *gcore.Client
}

func (r *CloudGPUBaremetalClusterResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_cloud_gpu_baremetal_cluster"
}

func (r *CloudGPUBaremetalClusterResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *CloudGPUBaremetalClusterResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *CloudGPUBaremetalClusterModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Preserve servers_settings from config (for no_refresh fields like credentials)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("servers_settings"), &data.ServersSettings)...)

	// Re-check the credentials now that every value is resolved; the validator
	// defers rules an unknown could change. Read from config: the plan always
	// carries the write-only password_wo as null. See customvalidator.ValidateResolvedCredentials.
	var credentials types.Object
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("servers_settings").AtName("credentials"), &credentials)...)
	resp.Diagnostics.Append(customvalidator.ValidateResolvedCredentials(path.Root("servers_settings").AtName("credentials"), credentials)...)
	if resp.Diagnostics.HasError() {
		return
	}

	params := cloud.GPUBaremetalClusterNewParams{}

	if !data.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(data.ProjectID.ValueInt64())
	}

	if !data.RegionID.IsNull() {
		params.RegionID = param.NewOpt(data.RegionID.ValueInt64())
	}

	// The API takes user_data base64-encoded; state keeps the configured form.
	plainUserData := data.ServersSettings.UserData
	data.ServersSettings.UserData = userdata.ForAPI(plainUserData)
	dataBytes, err := data.MarshalJSON()
	data.ServersSettings.UserData = plainUserData
	if err != nil {
		resp.Diagnostics.AddError("failed to serialize http request", err.Error())
		return
	}
	res := new(http.Response)
	_, err = r.client.Cloud.GPUBaremetal.Clusters.NewAndPoll(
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
	if tags, ok := custom.ConvertAPITagsToCustomfieldMap(ctx, bytes); ok {
		data.Tags = tags
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *CloudGPUBaremetalClusterResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *CloudGPUBaremetalClusterModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	var state *CloudGPUBaremetalClusterModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Re-check the credential guard from ModifyPlan before any update call:
	// when credentials are unknown at plan time the guard there is skipped,
	// and by apply time the values are resolved. Rejecting here keeps an
	// unsupported username/password change from being silently dropped
	// (the settings patch only sends ssh_key_name) while state records it.
	// ModifyPlan only warns, so this check and the key-removal one below are
	// the real stop. Update never runs on a replacement.
	var planSettingsObj, stateSettingsObj types.Object
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("servers_settings"), &planSettingsObj)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("servers_settings"), &stateSettingsObj)...)
	if resp.Diagnostics.HasError() {
		return
	}
	credentialsChanged := credentialsHaveChanged(planSettingsObj, stateSettingsObj)
	if credentialsChanged && usernameOrPasswordChanged(planSettingsObj, stateSettingsObj) {
		resp.Diagnostics.Append(unsupportedCredentialUpdateError(wasImported(ctx, req.Private)))
		return
	}

	// Read the re-image triggers off the plan before any API response is folded
	// into `data`; the decision, the payload and the state write all use them.
	// See rebuild.go.
	planned := rebuildTriggersOf(ctx, req.Plan)
	prior := rebuildTriggersOf(ctx, req.State)
	rebuild := rebuildsOnApply(planned, prior)

	if sshKeyRemoved(planned, prior) {
		resp.Diagnostics.Append(sshKeyRemovalError())
		return
	}

	// A re-image sends user_data only when it changes (see applyTriggerPayload);
	// ModifyPlan only warns about a masked one, since core may replace the
	// cluster instead.
	userDataChanged := rebuildDecisionFor(planned.userData, prior.userData) == rebuildYes
	if rebuild == rebuildYes && userDataChanged {
		resp.Diagnostics.Append(userdata.SentDiagnostics(planned.userData)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	stateHasChanged := false

	// Check if name or tags have changed.
	// Skip unknown values — they indicate computed fields, not user changes.
	nameChanged := !data.Name.IsUnknown() && !data.Name.Equal(state.Name)
	tagsChanged := !data.Tags.IsUnknown() && !data.Tags.Equal(state.Tags)

	if nameChanged || tagsChanged {
		params := cloud.GPUBaremetalClusterUpdateParams{}
		if !data.ProjectID.IsNull() {
			params.ProjectID = param.NewOpt(data.ProjectID.ValueInt64())
		}
		if !data.RegionID.IsNull() {
			params.RegionID = param.NewOpt(data.RegionID.ValueInt64())
		}
		// Build a model that only differs from state in name/tags, so
		// MarshalJSONForUpdate produces a patch with only those fields.
		updateData := *state
		updateData.Name = data.Name
		updateData.Tags = data.Tags
		dataBytes, err := updateData.MarshalJSONForUpdate(*state)
		if err != nil {
			resp.Diagnostics.AddError("failed to serialize http request", err.Error())
			return
		}
		res := new(http.Response)
		_, err = r.client.Cloud.GPUBaremetal.Clusters.Update(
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
		bytes, _ := io.ReadAll(res.Body)
		err = apijson.UnmarshalComputed(bytes, &data)
		if err != nil {
			resp.Diagnostics.AddError("failed to deserialize http request", err.Error())
			return
		}
		if tags, ok := custom.ConvertAPITagsToCustomfieldMap(ctx, bytes); ok {
			data.Tags = tags
		}
		stateHasChanged = true
	}

	// Check if servers count has changed
	if !data.ServersCount.IsNull() && data.ServersCount.ValueInt64() != state.ServersCount.ValueInt64() {
		params := cloud.GPUBaremetalClusterResizeParams{
			InstancesCount: data.ServersCount.ValueInt64(),
		}
		if !data.ProjectID.IsNull() {
			params.ProjectID = param.NewOpt(data.ProjectID.ValueInt64())
		}
		if !data.RegionID.IsNull() {
			params.RegionID = param.NewOpt(data.RegionID.ValueInt64())
		}
		res := new(http.Response)
		_, err := r.client.Cloud.GPUBaremetal.Clusters.ResizeAndPoll(
			ctx,
			data.ID.ValueString(),
			params,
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
		if tags, ok := custom.ConvertAPITagsToCustomfieldMap(ctx, bytes); ok {
			data.Tags = tags
		}
		stateHasChanged = true
	}

	imageChanged := rebuildDecisionFor(planned.imageID, prior.imageID) == rebuildYes

	// After the name/tags/resize branches on purpose; see rebuildAtUnknownValueError.
	if rebuild == rebuildUnknown {
		resp.Diagnostics.Append(rebuildAtUnknownValueError())

		return
	}

	if rebuild == rebuildYes {
		updateParams := cloud.GPUBaremetalClusterUpdateParams{}
		if !data.ProjectID.IsNull() {
			updateParams.ProjectID = param.NewOpt(data.ProjectID.ValueInt64())
		}
		if !data.RegionID.IsNull() {
			updateParams.RegionID = param.NewOpt(data.RegionID.ValueInt64())
		}
		applyTriggerPayload(&updateParams, planned, imageChanged, userDataChanged)

		// Patch the cluster template. This only records the new settings; existing
		// servers keep running with the old ones until they are applied below.
		_, err := r.client.Cloud.GPUBaremetal.Clusters.Update(
			ctx,
			data.ID.ValueString(),
			updateParams,
			option.WithMiddleware(logging.Middleware(ctx)),
		)
		if err != nil {
			resp.Diagnostics.AddError("failed to make http request", err.Error())
			return
		}

		// Apply the patched settings to the existing servers. This re-images them,
		// so max_disruption has to be "rebuild": the API default "none" always
		// fails validation, by design, to block accidental destructive applies.
		// The plan-time warning is the only prompt before this confirmation.
		applyParams := cloud.GPUBaremetalClusterApplySettingsParams{
			MaxDisruption: cloud.GPUBaremetalClusterApplySettingsParamsMaxDisruptionRebuild,
		}
		if !data.ProjectID.IsNull() {
			applyParams.ProjectID = param.NewOpt(data.ProjectID.ValueInt64())
		}
		if !data.RegionID.IsNull() {
			applyParams.RegionID = param.NewOpt(data.RegionID.ValueInt64())
		}
		res := new(http.Response)
		_, err = r.client.Cloud.GPUBaremetal.Clusters.ApplySettingsAndPoll(
			ctx,
			data.ID.ValueString(),
			applyParams,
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
		if tags, ok := custom.ConvertAPITagsToCustomfieldMap(ctx, bytes); ok {
			data.Tags = tags
		}
		stateHasChanged = true
	}

	// UnmarshalComputed ignores user_data's no_refresh tag; state must match the
	// plan, not the API. See applyTriggerPayload in rebuild.go.
	if data.ServersSettings != nil && !planned.userData.IsUnknown() {
		data.ServersSettings.UserData = planned.userData
	}

	if stateHasChanged {
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
	}
}

func (r *CloudGPUBaremetalClusterResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *CloudGPUBaremetalClusterModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	params := cloud.GPUBaremetalClusterGetParams{}

	if !data.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(data.ProjectID.ValueInt64())
	}

	if !data.RegionID.IsNull() {
		params.RegionID = param.NewOpt(data.RegionID.ValueInt64())
	}

	res := new(http.Response)
	_, err := r.client.Cloud.GPUBaremetal.Clusters.Get(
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

	if tags, ok := custom.ConvertAPITagsToCustomfieldMap(ctx, bytes); ok {
		data.Tags = tags
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *CloudGPUBaremetalClusterResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *CloudGPUBaremetalClusterModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	params := cloud.GPUBaremetalClusterDeleteParams{}

	if !data.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(data.ProjectID.ValueInt64())
	}

	if !data.RegionID.IsNull() {
		params.RegionID = param.NewOpt(data.RegionID.ValueInt64())
	}

	err := r.client.Cloud.GPUBaremetal.Clusters.DeleteAndPoll(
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

func (r *CloudGPUBaremetalClusterResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	var data = new(CloudGPUBaremetalClusterModel)

	path_project_id := int64(0)
	path_region_id := int64(0)
	path_cluster_id := ""
	diags := importpath.ParseImportID(
		req.ID,
		"<project_id>/<region_id>/<cluster_id>",
		&path_project_id,
		&path_region_id,
		&path_cluster_id,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.ProjectID = types.Int64Value(path_project_id)
	data.RegionID = types.Int64Value(path_region_id)
	data.ID = types.StringValue(path_cluster_id)

	res := new(http.Response)
	_, err := r.client.Cloud.GPUBaremetal.Clusters.Get(
		ctx,
		path_cluster_id,
		cloud.GPUBaremetalClusterGetParams{
			ProjectID: param.NewOpt(path_project_id),
			RegionID:  param.NewOpt(path_region_id),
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

	// Workaround: Fields with no_refresh tag are skipped during Unmarshal.
	// For import, we need to manually extract these from the raw API response.
	var rawResponse struct {
		ServersSettings struct {
			UserData   string `json:"user_data"`
			SSHKeyName string `json:"ssh_key_name"`
			Username   string `json:"username"`
		} `json:"servers_settings"`
	}
	if err := json.Unmarshal(bytes, &rawResponse); err == nil {
		if tags, ok := custom.ConvertAPITagsToCustomfieldMap(ctx, bytes); ok {
			data.Tags = tags
		}

		// user_data: the API returns plain text, as state holds it.
		if rawResponse.ServersSettings.UserData != "" && data.ServersSettings != nil {
			data.ServersSettings.UserData = types.StringValue(rawResponse.ServersSettings.UserData)
		}

		// credentials: API returns ssh_key_name and username at servers_settings level,
		// but model expects them under credentials. password is write-only and not returned.
		if (rawResponse.ServersSettings.SSHKeyName != "" || rawResponse.ServersSettings.Username != "") && data.ServersSettings != nil {
			data.ServersSettings.Credentials = &CloudGPUBaremetalClusterServersSettingsCredentialsModel{}
			if rawResponse.ServersSettings.SSHKeyName != "" {
				data.ServersSettings.Credentials.SSHKeyName = types.StringValue(rawResponse.ServersSettings.SSHKeyName)
			}
			if rawResponse.ServersSettings.Username != "" {
				data.ServersSettings.Credentials.Username = types.StringValue(rawResponse.ServersSettings.Username)
			}
		}
	}

	// See importedKey: the credentials in state are not the ones the cluster
	// was created with.
	resp.Diagnostics.Append(markImported(ctx, resp.Private)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *CloudGPUBaremetalClusterResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}

	// user_data diagnostics also run on create.
	replaces := !req.State.Raw.IsNull() && planReplacesCluster(ctx, req.Plan, req.State, req.Config)
	config, prior := types.StringNull(), types.StringNull()
	if req.Config.Schema != nil && !req.Config.Raw.IsNull() {
		var configSettings types.Object
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("servers_settings"), &configSettings)...)
		if s := stringAt(configSettings, "user_data"); !s.IsUnknown() {
			config = s
		}
	}
	planned := rebuildTriggersOf(ctx, req.Plan)
	// sent is what reaches the API: Create and a re-image send the planned
	// value, which is the masked one when it was kept from state. On a replace
	// core plans Create again from the original configuration (without
	// ignore_changes) and no prior state, and that plan checks what gets sent.
	// A re-image only warns here (core may still replace the cluster, which
	// this plan cannot see); Update checks the value it sends before any
	// request, which also covers a trigger unknown at plan time.
	sent := planned.userData
	reimage := false
	var priorTriggers rebuildTriggers
	if !req.State.Raw.IsNull() {
		priorTriggers = rebuildTriggersOf(ctx, req.State)
		prior = priorTriggers.userData
		switch {
		case replaces:
			sent = types.StringUnknown()
		case rebuildsOnApply(planned, priorTriggers) != rebuildYes,
			rebuildDecisionFor(planned.userData, priorTriggers.userData) == rebuildNo:
			sent = types.StringNull()
		default:
			reimage = true
		}
	}
	if reimage {
		resp.Diagnostics.Append(userdata.ReimageDiagnostics(config, planned.userData, prior)...)
	} else {
		resp.Diagnostics.Append(userdata.PlanDiagnostics(config, planned.userData, prior, sent)...)
	}
	if req.State.Raw.IsNull() || resp.Diagnostics.HasError() {
		return
	}
	userdata.SuppressFormOnlyChange(config, planned.userData, prior, req, resp)

	// Fetch only servers_settings as framework Objects instead of decoding
	// the whole model: the model uses plain Go slices (e.g. interfaces),
	// which cannot represent wholly-unknown collections at plan time.
	var planSettings, stateSettings types.Object
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("servers_settings"), &planSettings)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("servers_settings"), &stateSettings)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// On a plan that replaces the cluster, Create runs instead of Update:
	// nothing below applies, and a new cluster may be built with any
	// credentials or none. See planReplacesCluster in rebuild.go.
	if replaces {
		return
	}

	// The cluster settings patch only supports updating ssh_key_name. The
	// credential and key-removal guards only warn here: a -replace or
	// replace_triggered_by is invisible to ModifyPlan, and Update stops the
	// apply before any request. Each returns early, as neither an apply that
	// stops nor a replacement re-images.
	if credentialsHaveChanged(planSettings, stateSettings) &&
		usernameOrPasswordChanged(planSettings, stateSettings) {
		resp.Diagnostics.Append(planTimeWarning(unsupportedCredentialUpdateError(wasImported(ctx, req.Private))))

		return
	}

	// Re-image warning and key-removal guard; see rebuild.go.
	if sshKeyRemoved(planned, priorTriggers) {
		resp.Diagnostics.Append(planTimeWarning(sshKeyRemovalError()))
		return
	}

	if rebuildsOnApply(planned, priorTriggers) != rebuildNo {
		resp.Diagnostics.Append(rebuildWarning())
	}
}

// credentialsObject extracts the credentials attribute from a servers_settings
// object value. It returns a null Object when servers_settings is null or
// unknown, or when credentials is not an object value.
func credentialsObject(serversSettings types.Object) types.Object {
	if serversSettings.IsNull() || serversSettings.IsUnknown() {
		return types.ObjectNull(map[string]attr.Type{})
	}
	if creds, ok := serversSettings.Attributes()["credentials"].(types.Object); ok {
		return creds
	}
	return types.ObjectNull(map[string]attr.Type{})
}

// credentialAttr returns the named attribute of a credentials object, or a
// null value when the object is null/unknown or the attribute is missing.
func credentialAttr(creds types.Object, name string) attr.Value {
	if creds.IsNull() || creds.IsUnknown() {
		return types.StringNull()
	}
	if val, ok := creds.Attributes()[name]; ok {
		return val
	}
	return types.StringNull()
}

// credentialsHaveChanged returns true if any credential field has changed between plan and state.
//
// Compared fields: ssh_key_name, username, password_wo_version (which tracks password_wo changes).
// If new credential fields are added to the credentials schema, this function
// must be updated to include them.
func credentialsHaveChanged(plan, state types.Object) bool {
	planCreds := credentialsObject(plan)
	stateCreds := credentialsObject(state)
	// Unknown plan credentials cannot be compared until apply.
	if planCreds.IsNull() || planCreds.IsUnknown() {
		return false
	}
	if stateCreds.IsNull() {
		return true
	}
	return !credentialAttr(planCreds, "ssh_key_name").Equal(credentialAttr(stateCreds, "ssh_key_name")) ||
		!credentialAttr(planCreds, "username").Equal(credentialAttr(stateCreds, "username")) ||
		!credentialAttr(planCreds, "password_wo_version").Equal(credentialAttr(stateCreds, "password_wo_version"))
}

// usernameOrPasswordChanged returns true if specifically the username or password
// credential fields have changed (as opposed to ssh_key_name).
// The cluster settings patch only supports updating ssh_key_name, so changes to
// username or password must be rejected.
func usernameOrPasswordChanged(plan, state types.Object) bool {
	planCreds := credentialsObject(plan)
	stateCreds := credentialsObject(state)
	if planCreds.IsNull() || planCreds.IsUnknown() {
		return false
	}
	if stateCreds.IsNull() {
		// New credentials being set — check if they include username/password
		return !credentialAttr(planCreds, "username").IsNull() || !credentialAttr(planCreds, "password_wo_version").IsNull()
	}
	return !credentialAttr(planCreds, "username").Equal(credentialAttr(stateCreds, "username")) ||
		!credentialAttr(planCreds, "password_wo_version").Equal(credentialAttr(stateCreds, "password_wo_version"))
}
