package cloud_instance

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/G-Core/gcore-go"
	"github.com/G-Core/gcore-go/option"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
)

// Create must read the write-only password from the configuration, because the plan holds it as
// null, and send it in the POST body. The framework server removes it from the state afterwards.
func TestCreateSendsTheWriteOnlyPassword(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	const (
		instanceID = "8dc30d49-bb34-4920-9bbd-03a2587ec0ad"
		password   = "Unit-Test-Pw-8Kd2xQ"
	)

	cases := map[string]struct {
		password     types.String
		wantPassword bool
	}{
		"with a password":    {password: types.StringValue(password), wantPassword: true},
		"without a password": {password: types.StringNull()},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var (
				mu      sync.Mutex
				gotBody map[string]any
			)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				switch {
				case r.Method == http.MethodPost:
					raw, _ := io.ReadAll(r.Body)
					if err := json.Unmarshal(raw, &gotBody); err != nil {
						t.Errorf("POST body is not a JSON object: %s: %q", err, raw)
					}
					_ = json.NewEncoder(w).Encode(map[string]any{"tasks": []string{"task-create"}})
				case strings.HasPrefix(r.URL.Path, "/cloud/v1/tasks/"):
					_ = json.NewEncoder(w).Encode(map[string]any{
						"id": "task-create", "state": "FINISHED", "task_type": "create_vm",
						"created_on": "2026-12-04T10:00:00", "user_id": 1,
						"created_resources": map[string]any{"instances": []string{instanceID}},
					})
				case r.Method == http.MethodGet:
					_ = json.NewEncoder(w).Encode(map[string]any{
						"id": instanceID, "name": "web-1", "status": "active", "region_id": 2,
						"flavor_name": "g1-standard-1-2", "ssh_key_id": nil, "placement_group_id": nil,
						"boot_volume_id": "2d7d1a32-7a3c-4b55-9d5b-9e1d6e6f0a01", "data_volume_ids": []any{},
						"interfaces": []any{}, "tags": map[string]any{}, "system_tags": map[string]any{},
						"managed_by": nil, "created_at": "2026-12-04T10:00:00Z", "updated_at": "2026-12-04T10:00:00Z",
					})
				default:
					t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusMethodNotAllowed)
				}
			}))
			defer srv.Close()

			client := gcore.NewClient(option.WithBaseURL(srv.URL), option.WithAPIKey("unit-test"), option.WithMaxRetries(0))
			r := &CloudInstanceResource{client: &client}

			plan := &CloudInstanceModel{
				ID:               types.StringUnknown(),
				ProjectID:        types.Int64Value(1),
				BootVolumeID:     types.StringValue("2d7d1a32-7a3c-4b55-9d5b-9e1d6e6f0a01"),
				RegionID:         types.Int64Value(2),
				FlavorName:       types.StringValue("g1-standard-1-2"),
				Interfaces:       &[]*CloudInstanceInterfacesModel{},
				Name:             types.StringUnknown(),
				DataVolumeIDs:    customfield.UnknownList[types.String](ctx),
				Tags:             customfield.UnknownMap[types.String](ctx),
				CreatedAt:        timetypes.NewRFC3339Unknown(),
				Status:           types.StringUnknown(),
				UpdatedAt:        timetypes.NewRFC3339Unknown(),
				SystemTags:       customfield.UnknownMap[types.String](ctx),
				ManagedBy:        customfield.UnknownObject[CloudInstanceManagedByModel](ctx),
				PlacementGroupID: types.StringNull(),
			}
			config := *plan
			config.Password = tc.password

			schema := ResourceSchema(ctx)
			null := tftypes.NewValue(schema.Type().TerraformType(ctx), nil)
			planValue := tfsdk.Plan{Schema: schema, Raw: null}
			if diags := planValue.Set(ctx, plan); diags.HasError() {
				t.Fatalf("building the plan: %v", diags)
			}
			configPlan := tfsdk.Plan{Schema: schema, Raw: null}
			if diags := configPlan.Set(ctx, &config); diags.HasError() {
				t.Fatalf("building the config: %v", diags)
			}

			resp := &resource.CreateResponse{State: tfsdk.State{Schema: schema, Raw: null}}
			r.Create(ctx, resource.CreateRequest{
				Plan:   planValue,
				Config: tfsdk.Config{Schema: schema, Raw: configPlan.Raw},
			}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Create: %v", resp.Diagnostics)
			}

			mu.Lock()
			got, sent := gotBody["password"]
			mu.Unlock()
			if sent != tc.wantPassword || (tc.wantPassword && got != password) {
				t.Errorf("POST password = %v (sent %v), want sent %v", got, sent, tc.wantPassword)
			}

			var state *CloudInstanceModel
			if diags := resp.State.Get(ctx, &state); diags.HasError() {
				t.Fatalf("reading the state: %v", diags)
			}
			if state.ID.ValueString() != instanceID {
				t.Errorf("state id = %s, want the instance of the task", state.ID)
			}
		})
	}
}
