package waap_domain_advanced_rule

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The API stores these actions as an empty object and drops any key sent with
// them, so a non-empty map would plan a change on every run.
func TestActionWithoutSettingsMustBeEmpty(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	action := ResourceSchema(ctx).Attributes["action"].(schema.SingleNestedAttribute)
	elemType := jsontypes.NormalizedType{}
	mapOf := func(elems map[string]attr.Value) types.Map {
		return types.MapValueMust(elemType, elems)
	}

	for _, kind := range []string{"allow", "captcha", "handshake", "monitor"} {
		for name, tc := range map[string]struct {
			value   types.Map
			wantErr bool
		}{
			"null":      {value: types.MapNull(elemType)},
			"unknown":   {value: types.MapUnknown(elemType)},
			"empty":     {value: mapOf(map[string]attr.Value{})},
			"non-empty": {value: mapOf(map[string]attr.Value{"foo": jsontypes.NewNormalizedValue(`"bar"`)}), wantErr: true},
			// the key is known, so the map is known to be non-empty
			"unknown element": {value: mapOf(map[string]attr.Value{"foo": jsontypes.NewNormalizedUnknown()}), wantErr: true},
		} {
			t.Run(kind+"/"+name, func(t *testing.T) {
				t.Parallel()

				req := validator.MapRequest{
					Path:        path.Root("action").AtName(kind),
					ConfigValue: tc.value,
				}
				resp := &validator.MapResponse{}
				for _, v := range action.Attributes[kind].(schema.MapAttribute).Validators {
					v.ValidateMap(ctx, req, resp)
				}
				if resp.Diagnostics.HasError() != tc.wantErr {
					t.Errorf("wantErr=%v, got %v", tc.wantErr, resp.Diagnostics)
				}
			})
		}
	}
}
