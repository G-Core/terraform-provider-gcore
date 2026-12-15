// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package dns_zone

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sort"

	"github.com/G-Core/gcore-go"
	"github.com/G-Core/gcore-go/dns"
	"github.com/G-Core/gcore-go/option"
	"github.com/G-Core/terraform-provider-gcore/internal/apijson"
	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
	"github.com/G-Core/terraform-provider-gcore/internal/importpath"
	"github.com/G-Core/terraform-provider-gcore/internal/logging"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.ResourceWithConfigure = (*DNSZoneResource)(nil)
var _ resource.ResourceWithModifyPlan = (*DNSZoneResource)(nil)
var _ resource.ResourceWithImportState = (*DNSZoneResource)(nil)

func NewResource() resource.Resource {
	return &DNSZoneResource{}
}

// DNSZoneResource defines the resource implementation.
type DNSZoneResource struct {
	client *gcore.Client
}

func (r *DNSZoneResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dns_zone"
}

func (r *DNSZoneResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *DNSZoneResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *DNSZoneModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Save planned meta before any UnmarshalComputed calls — its OnlyNested
	// map behavior may overwrite optional map values with API-normalized JSON.
	plannedMeta := data.Meta

	dataBytes, err := data.MarshalJSON()
	if err != nil {
		resp.Diagnostics.AddError("failed to serialize http request", err.Error())
		return
	}
	res := new(http.Response)
	_, err = r.client.DNS.Zones.New(
		ctx,
		dns.ZoneNewParams{},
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
	data.Meta = plannedMeta

	// The POST response returns only {id, warnings}. Do a follow-up GET to
	// populate all computed fields (serial, status, records, rrsets_amount, etc.).
	readRes := new(http.Response)
	_, err = r.client.DNS.Zones.Get(
		ctx,
		data.Name.ValueString(),
		option.WithResponseBodyInto(&readRes),
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if err != nil {
		resp.Diagnostics.AddError("failed to read zone after create", err.Error())
		return
	}
	readBytes, _ := io.ReadAll(readRes.Body)
	err = apijson.UnmarshalComputed(readBytes, &data)
	if err != nil {
		resp.Diagnostics.AddError("failed to deserialize read response", err.Error())
		return
	}
	data.Meta = plannedMeta
	data.Records = sortRecords(ctx, data.Records)

	data.ID = data.Name

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DNSZoneResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *DNSZoneModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	var state *DNSZoneModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	var err error

	// only send the PUT if zone fields changed
	zoneFieldsChanged := !data.Contact.Equal(state.Contact) ||
		!data.Expiry.Equal(state.Expiry) ||
		!data.NxTtl.Equal(state.NxTtl) ||
		!data.PrimaryServer.Equal(state.PrimaryServer) ||
		!data.Refresh.Equal(state.Refresh) ||
		!data.Retry.Equal(state.Retry) ||
		!data.Enabled.Equal(state.Enabled) ||
		!metaEqual(data.Meta, state.Meta)

	if zoneFieldsChanged {
		dataBytes, err := data.MarshalJSONForUpdate(*state)
		if err != nil {
			resp.Diagnostics.AddError("failed to serialize http request", err.Error())
			return
		}

		res := new(http.Response)
		_, err = r.client.DNS.Zones.Replace(
			ctx,
			data.Name.ValueString(),
			dns.ZoneReplaceParams{},
			option.WithRequestBody("application/json", dataBytes),
			option.WithResponseBodyInto(&res),
			option.WithMiddleware(logging.Middleware(ctx)),
		)
		if err != nil {
			resp.Diagnostics.AddError("failed to make http request", err.Error())
			return
		}
		bytes, _ := io.ReadAll(res.Body)
		plannedMeta := data.Meta
		err = apijson.UnmarshalComputed(bytes, &data)
		if err != nil {
			resp.Diagnostics.AddError("failed to deserialize http request", err.Error())
			return
		}
		data.Meta = plannedMeta
	}

	// The Replace API returns a partial response missing computed-only fields
	// (status, records, rrsets_amount, warnings).
	// Do a follow-up GET and selectively populate only the missing computed fields.
	readRes := new(http.Response)
	_, err = r.client.DNS.Zones.Get(
		ctx,
		data.Name.ValueString(),
		option.WithResponseBodyInto(&readRes),
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if err != nil {
		resp.Diagnostics.AddError("failed to read zone after update", err.Error())
		return
	}
	var readData DNSZoneModel
	readBytes, _ := io.ReadAll(readRes.Body)
	err = apijson.Unmarshal(readBytes, &readData)
	if err != nil {
		resp.Diagnostics.AddError("failed to deserialize read response", err.Error())
		return
	}

	// Copy computed-only fields from the GET response that the Replace didn't return.
	// gcore_dns_zone_dnssec can change the DNSSEC fields in the same apply, so take them as read
	data.DnssecEnabled = readData.DnssecEnabled
	data.DnssecStatus = readData.DnssecStatus
	data.DnssecStatusModifiedOn = readData.DnssecStatusModifiedOn
	if data.Status.IsNull() || data.Status.IsUnknown() {
		data.Status = readData.Status
	}
	data.Serial = readData.Serial
	data.Warnings = readData.Warnings
	data.Records = sortRecords(ctx, readData.Records)
	data.RrsetsAmount = readData.RrsetsAmount
	data.ID = data.Name

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DNSZoneResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *DNSZoneModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	res := new(http.Response)
	_, err := r.client.DNS.Zones.Get(
		ctx,
		data.Name.ValueString(),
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
	err = apijson.UnmarshalComputed(bytes, &data)
	if err != nil {
		resp.Diagnostics.AddError("failed to deserialize http request", err.Error())
		return
	}
	data.Records = sortRecords(ctx, data.Records)
	data.ID = data.Name

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DNSZoneResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *DNSZoneModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.DNS.Zones.Delete(
		ctx,
		data.Name.ValueString(),
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if err != nil {
		resp.Diagnostics.AddError("failed to make http request", err.Error())
		return
	}
	data.ID = data.Name

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DNSZoneResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	var data = new(DNSZoneModel)

	path := ""
	diags := importpath.ParseImportID(
		req.ID,
		"<name>",
		&path,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.Name = types.StringValue(path)

	res := new(http.Response)
	_, err := r.client.DNS.Zones.Get(
		ctx,
		path,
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
	data.Records = sortRecords(ctx, data.Records)
	data.ID = data.Name

	// Clear meta after import to avoid drift from server-injected keys
	// (targeting, max_hosts, dnssec_status). The user's config value will
	// take precedence on the next plan/apply cycle.
	data.Meta = nil

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DNSZoneResource) ModifyPlan(_ context.Context, _ resource.ModifyPlanRequest, _ *resource.ModifyPlanResponse) {

}

// sortRecords sorts the computed records list by name+type for deterministic ordering.
// The DNS API may return records in non-deterministic order which causes
// "inconsistent result after apply" errors when the order differs from prior state.
func sortRecords(ctx context.Context, records customfield.NestedObjectList[DNSZoneRecordsModel]) customfield.NestedObjectList[DNSZoneRecordsModel] {
	if records.IsNull() || records.IsUnknown() {
		return records
	}
	elements := records.ListValue.Elements()
	if len(elements) <= 1 {
		return records
	}
	sort.SliceStable(elements, func(i, j int) bool {
		oi := elements[i].(types.Object)
		oj := elements[j].(types.Object)
		nameI := oi.Attributes()["name"].(types.String).ValueString()
		nameJ := oj.Attributes()["name"].(types.String).ValueString()
		if nameI != nameJ {
			return nameI < nameJ
		}
		typeI := oi.Attributes()["type"].(types.String).ValueString()
		typeJ := oj.Attributes()["type"].(types.String).ValueString()
		return typeI < typeJ
	})
	result, diags := customfield.NewObjectListFromAttributes[DNSZoneRecordsModel](ctx, elements)
	if diags.HasError() {
		return records
	}
	return result
}

func metaEqual(a, b *map[string]customfield.MetaStringValue) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	if len(*a) != len(*b) {
		return false
	}
	for k, v := range *a {
		if bv, ok := (*b)[k]; !ok || !v.Equal(bv) {
			return false
		}
	}
	return true
}
