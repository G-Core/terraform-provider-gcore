package fastedge_secret

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/G-Core/terraform-provider-gcore/internal/customfield"
)

// secretSlotsPatchBody builds the secret_slots value for a PATCH request.
//
// The API merges secret_slots by slot ID: a slot sent with a value is created
// or overwritten, a slot sent without a value is deleted, and a slot that is
// not sent is left untouched. So a slot removed from the configuration must be
// sent without a value, and a configured slot that has no value (for example
// after import) must be left out, or the API would delete it.
func secretSlotsPatchBody(
	ctx context.Context,
	config customfield.NestedObjectSet[FastedgeSecretSecretSlotsModel],
	prior customfield.NestedObjectSet[FastedgeSecretSecretSlotsModel],
) (customfield.NestedObjectSet[FastedgeSecretSecretSlotsModel], diag.Diagnostics) {
	var diags diag.Diagnostics
	body := []FastedgeSecretSecretSlotsModel{}
	configured := map[int64]bool{}

	if !config.IsNull() && !config.IsUnknown() {
		configSlots, d := config.AsStructSliceT(ctx)
		diags.Append(d...)
		for _, s := range configSlots {
			configured[s.Slot.ValueInt64()] = true
			if s.Value.IsNull() || s.Value.IsUnknown() {
				continue
			}
			body = append(body, FastedgeSecretSecretSlotsModel{
				Slot:     s.Slot,
				Checksum: types.StringNull(),
				Value:    s.Value,
			})
		}
	}

	if !prior.IsNull() && !prior.IsUnknown() {
		priorSlots, d := prior.AsStructSliceT(ctx)
		diags.Append(d...)
		for _, s := range priorSlots {
			if configured[s.Slot.ValueInt64()] {
				continue
			}
			body = append(body, FastedgeSecretSecretSlotsModel{
				Slot:     s.Slot,
				Checksum: types.StringNull(),
				Value:    types.StringNull(),
			})
		}
	}

	out, d := customfield.NewObjectSet[FastedgeSecretSecretSlotsModel](ctx, body)
	diags.Append(d...)
	return out, diags
}

// removedSlotsInUseWarning warns when the plan deletes slots of a secret that
// FastEdge applications use. The API accepts the deletion and the applications
// lose those slots, so this cannot be blocked, but it must not happen silently.
// apiBody is the GET response; apiSlots holds the slot IDs the secret has now.
func removedSlotsInUseWarning(apiBody []byte, apiSlots map[int64]string, configSlots []FastedgeSecretSecretSlotsModel) diag.Diagnostics {
	var diags diag.Diagnostics
	var secret struct {
		AppCount int64 `json:"app_count"`
	}
	if json.Unmarshal(apiBody, &secret) != nil || secret.AppCount == 0 {
		return diags
	}
	configured := map[int64]bool{}
	for _, s := range configSlots {
		configured[s.Slot.ValueInt64()] = true
	}
	removed := []int64{}
	for id := range apiSlots {
		if !configured[id] {
			removed = append(removed, id)
		}
	}
	if len(removed) == 0 {
		return diags
	}
	slices.Sort(removed)
	names := make([]string, len(removed))
	for i, id := range removed {
		names[i] = strconv.FormatInt(id, 10)
	}
	diags.AddWarning(
		"Removing secret slots used by FastEdge applications",
		fmt.Sprintf("This secret is used by %d FastEdge application(s). Applying this plan deletes slot(s) %s, "+
			"and the applications will lose them. Applications that read these slots may fail.",
			secret.AppCount, strings.Join(names, ", ")),
	)
	return diags
}
