package fastedge_secret

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
)

func slotSet(t *testing.T, slots ...FastedgeSecretSecretSlotsModel) customfield.NestedObjectSet[FastedgeSecretSecretSlotsModel] {
	t.Helper()
	set, diags := customfield.NewObjectSet[FastedgeSecretSecretSlotsModel](context.Background(), slots)
	if diags.HasError() {
		t.Fatalf("building slot set: %v", diags)
	}
	return set
}

func slot(id int64, value types.String) FastedgeSecretSecretSlotsModel {
	return FastedgeSecretSecretSlotsModel{
		Slot:     types.Int64Value(id),
		Checksum: types.StringNull(),
		Value:    value,
	}
}

func TestSecretSlotsPatchBody(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	nullSet := customfield.NullObjectSet[FastedgeSecretSecretSlotsModel](ctx)

	tests := map[string]struct {
		config customfield.NestedObjectSet[FastedgeSecretSecretSlotsModel]
		prior  customfield.NestedObjectSet[FastedgeSecretSecretSlotsModel]
		// slot ID -> value sent; nil means the slot is sent without a value,
		// which is how the API is told to delete it.
		want map[int64]*string
	}{
		"removed slot is sent without a value": {
			config: slotSet(t, slot(0, types.StringValue("alpha"))),
			prior:  slotSet(t, slot(0, types.StringNull()), slot(1, types.StringNull())),
			want:   map[int64]*string{0: ptr("alpha"), 1: nil},
		},
		"empty config deletes every prior slot": {
			config: slotSet(t),
			prior:  slotSet(t, slot(0, types.StringNull()), slot(1, types.StringNull())),
			want:   map[int64]*string{0: nil, 1: nil},
		},
		"kept slot without a value is left out so it is not deleted": {
			config: slotSet(t, slot(0, types.StringNull()), slot(2, types.StringValue("gamma"))),
			prior:  slotSet(t, slot(0, types.StringNull())),
			want:   map[int64]*string{2: ptr("gamma")},
		},
		"no prior slots": {
			config: slotSet(t, slot(0, types.StringValue("alpha"))),
			prior:  nullSet,
			want:   map[int64]*string{0: ptr("alpha")},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, diags := secretSlotsPatchBody(ctx, tc.config, tc.prior)
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}
			gotSlots, diags := got.AsStructSliceT(ctx)
			if diags.HasError() {
				t.Fatalf("reading result: %v", diags)
			}
			if len(gotSlots) != len(tc.want) {
				t.Fatalf("got %d slots, want %d: %v", len(gotSlots), len(tc.want), gotSlots)
			}
			for _, s := range gotSlots {
				want, ok := tc.want[s.Slot.ValueInt64()]
				if !ok {
					t.Fatalf("unexpected slot %d in body", s.Slot.ValueInt64())
				}
				if want == nil && !s.Value.IsNull() {
					t.Errorf("slot %d: want no value, got one", s.Slot.ValueInt64())
				}
				if want != nil && s.Value.ValueString() != *want {
					t.Errorf("slot %d: got value %q, want %q", s.Slot.ValueInt64(), s.Value.ValueString(), *want)
				}
			}
		})
	}
}

func ptr(s string) *string { return &s }

func TestRemovedSlotsInUseWarning(t *testing.T) {
	t.Parallel()
	apiSlots := map[int64]string{0: "a", 1: "b", 2: "c"}
	config := []FastedgeSecretSecretSlotsModel{slot(1, types.StringNull())}

	tests := map[string]struct {
		body   string
		config []FastedgeSecretSecretSlotsModel
		want   string // expected substring of the warning; empty means no warning
	}{
		"used secret, slots removed":      {`{"app_count":2}`, config, "deletes slot(s) 0, 2"},
		"used secret, nothing removed":    {`{"app_count":2}`, []FastedgeSecretSecretSlotsModel{slot(0, types.StringNull()), slot(1, types.StringNull()), slot(2, types.StringNull())}, ""},
		"unused secret, slots removed":    {`{"app_count":0}`, config, ""},
		"app_count missing from response": {`{}`, config, ""},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			diags := removedSlotsInUseWarning([]byte(tc.body), apiSlots, tc.config)
			if diags.HasError() {
				t.Fatalf("unexpected error: %v", diags)
			}
			if tc.want == "" {
				if len(diags) != 0 {
					t.Fatalf("want no warning, got %v", diags)
				}
				return
			}
			if len(diags) != 1 || !strings.Contains(diags[0].Detail(), tc.want) {
				t.Fatalf("want one warning containing %q, got %v", tc.want, diags)
			}
		})
	}
}
