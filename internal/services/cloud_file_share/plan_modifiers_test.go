package cloud_file_share

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var testPlanType = tftypes.Object{AttributeTypes: map[string]tftypes.Type{
	"name":   tftypes.String,
	"status": tftypes.String,
}}

func testPlanValue(name, status any) tftypes.Value {
	return tftypes.NewValue(testPlanType, map[string]tftypes.Value{
		"name":   tftypes.NewValue(tftypes.String, name),
		"status": tftypes.NewValue(tftypes.String, status),
	})
}

func TestKeepStateWhenNothingChanges(t *testing.T) {
	t.Parallel()

	state := testPlanValue("share", "available")

	tests := map[string]struct {
		state     tftypes.Value
		config    tftypes.Value
		plan      tftypes.Value
		wantState bool
	}{
		"only unconfigured computed attributes are unknown": {
			state:     state,
			config:    testPlanValue("share", nil),
			plan:      testPlanValue("share", tftypes.UnknownValue),
			wantState: true,
		},
		"a configured attribute changes": {
			state:  state,
			config: testPlanValue("renamed", nil),
			plan:   testPlanValue("renamed", tftypes.UnknownValue),
		},
		"a configured attribute is unknown until apply": {
			state:  state,
			config: testPlanValue(tftypes.UnknownValue, nil),
			plan:   testPlanValue(tftypes.UnknownValue, tftypes.UnknownValue),
		},
		"the resource is created": {
			state:  tftypes.NewValue(testPlanType, nil),
			config: testPlanValue("share", nil),
			plan:   testPlanValue("share", tftypes.UnknownValue),
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			req := resource.ModifyPlanRequest{
				State:  tfsdk.State{Raw: tt.state},
				Config: tfsdk.Config{Raw: tt.config},
				Plan:   tfsdk.Plan{Raw: tt.plan},
			}
			resp := &resource.ModifyPlanResponse{Plan: tfsdk.Plan{Raw: tt.plan}}

			keepStateWhenNothingChanges(req, resp)

			want := tt.plan
			if tt.wantState {
				want = tt.state
			}
			if !resp.Plan.Raw.Equal(want) {
				t.Errorf("got plan %s, want %s", resp.Plan.Raw, want)
			}
		})
	}
}
