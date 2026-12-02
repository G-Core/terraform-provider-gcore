package cloud_volume_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/G-Core/terraform-provider-gcore/internal/services/cloud_volume"
)

// forbiddenTaskAttributes must never appear in any gcore_cloud_volume schema:
// the resource, the data source, or the items of the list data source.
//
//   - task_id: the active task that holds the lock on the volume. It is null
//     while the volume is idle and changes on every write, so no plan
//     modifier can honestly stabilise it. creator_task_id is the field to use
//     for correlating a Terraform action with a platform task.
//   - tasks: the create and delete response envelope. Creation polls through
//     the SDK and returns the final body, so it is never populated.
//
// This is a regression guard, not a schema policy: both were deleted on
// purpose. The removal used to live in custom code that deletes the struct
// field, and a reseal silently reverted the same kind of deletion for the image
// objects. It is now a skip in codegen config, so this catches the config entry
// being dropped or turning into a no-op.
//
// This list is a check on names. The positive test below pins creator_task_id,
// which is the half a name check cannot cover.
var forbiddenTaskAttributes = []string{"task_id", "tasks"}

// taskAttribute is the part of the resource and data source attribute
// interfaces that these guards use.
type taskAttribute interface {
	IsRequired() bool
	IsOptional() bool
	IsComputed() bool
	GetType() attr.Type
}

// volumeSchemaAttributes returns the top-level attributes of every
// gcore_cloud_volume schema, keyed by a label for failure messages. The list
// data source is read through the items of a single result.
func volumeSchemaAttributes(t *testing.T) map[string]map[string]taskAttribute {
	t.Helper()

	ctx := context.TODO()

	items, found := cloud_volume.ListDataSourceSchema(ctx).Attributes["items"]
	if !found {
		t.Fatal("items is missing from the gcore_cloud_volumes data source schema")
	}

	list, ok := items.(datasourceschema.ListNestedAttribute)
	if !ok {
		t.Fatalf("items is a %T, want datasourceschema.ListNestedAttribute", items)
	}

	schemas := map[string]map[string]taskAttribute{
		"gcore_cloud_volume resource":     {},
		"gcore_cloud_volume data source":  {},
		"gcore_cloud_volumes data source": {},
	}
	for name, attribute := range cloud_volume.ResourceSchema(ctx).Attributes {
		schemas["gcore_cloud_volume resource"][name] = attribute
	}
	for name, attribute := range cloud_volume.DataSourceSchema(ctx).Attributes {
		schemas["gcore_cloud_volume data source"][name] = attribute
	}
	for name, attribute := range list.NestedObject.Attributes {
		schemas["gcore_cloud_volumes data source"][name] = attribute
	}

	return schemas
}

// TestCloudVolumeSchemasOmitLockTaskID fails if an attribute that was
// deliberately deleted from the volume schemas comes back.
func TestCloudVolumeSchemasOmitLockTaskID(t *testing.T) {
	t.Parallel()

	for label, attributes := range volumeSchemaAttributes(t) {
		for _, name := range forbiddenTaskAttributes {
			if _, found := attributes[name]; found {
				t.Errorf("attribute %q is present in the %s schema; "+
					"it was removed on purpose and must stay out", name, label)
			}
		}
	}
}

// TestCloudVolumeSchemasExposeCreatorTaskID fails if creator_task_id stops
// being exposed as a read-only string.
//
// The test above only blacklists the lock task_id. Product asked for the API
// task id and creator_task_id is the one that answers it: the task that
// created the volume, which never changes. Dropping it, or making it
// configurable, would break that without any name check noticing. Computed
// without Optional is part of the claim, because users must not set it.
func TestCloudVolumeSchemasExposeCreatorTaskID(t *testing.T) {
	t.Parallel()

	for label, attributes := range volumeSchemaAttributes(t) {
		attribute, found := attributes["creator_task_id"]
		if !found {
			t.Errorf("creator_task_id is missing from the %s schema; "+
				"it is how users correlate the volume with the task that created it", label)
			continue
		}

		if !attribute.GetType().Equal(types.StringType) {
			t.Errorf("creator_task_id in the %s schema is a %s, want a string", label, attribute.GetType())
		}

		if !attribute.IsComputed() || attribute.IsOptional() || attribute.IsRequired() {
			t.Errorf("creator_task_id in the %s schema must be Computed only, got "+
				"Computed=%v Optional=%v Required=%v",
				label, attribute.IsComputed(), attribute.IsOptional(), attribute.IsRequired())
		}
	}
}

// TestCloudVolumeCreatorTaskIDKeepsPriorStateOnUpdate fails if an update plan
// shows creator_task_id as "known after apply".
//
// The framework marks computed attributes unknown whenever an update changes
// the plan. The task that created the volume never changes, so the plan must
// keep the prior value. This includes null: the API can omit the field, and
// an unknown planned over a null state shows a change that apply never makes.
// UseNonNullStateForUnknown would fail the null case.
func TestCloudVolumeCreatorTaskIDKeepsPriorStateOnUpdate(t *testing.T) {
	t.Parallel()

	ctx := context.TODO()

	attribute, found := cloud_volume.ResourceSchema(ctx).Attributes["creator_task_id"]
	if !found {
		t.Fatal("creator_task_id is missing from the gcore_cloud_volume resource schema")
	}

	creatorTaskID, ok := attribute.(resourceschema.StringAttribute)
	if !ok {
		t.Fatalf("creator_task_id is a %T, want resourceschema.StringAttribute", attribute)
	}

	// the modifiers read only whether the state root is null, to tell an
	// update from a create, so its attribute value does not matter
	state := tfsdk.State{Raw: tftypes.NewValue(
		tftypes.Object{AttributeTypes: map[string]tftypes.Type{"creator_task_id": tftypes.String}},
		map[string]tftypes.Value{"creator_task_id": tftypes.NewValue(tftypes.String, nil)},
	)}

	for label, prior := range map[string]types.String{
		"null":  types.StringNull(),
		"known": types.StringValue("a7a2d2c4-6c1f-4a8a-9b8e-2f0c1d2e3f40"),
	} {
		req := planmodifier.StringRequest{
			State:       state,
			StateValue:  prior,
			PlanValue:   types.StringUnknown(),
			ConfigValue: types.StringNull(),
		}
		resp := &planmodifier.StringResponse{PlanValue: req.PlanValue}
		for _, modifier := range creatorTaskID.PlanModifiers {
			modifier.PlanModifyString(ctx, req, resp)
			req.PlanValue = resp.PlanValue
		}

		if !resp.PlanValue.Equal(prior) {
			t.Errorf("with a %s prior state, creator_task_id is planned as %s, want %s", label, resp.PlanValue, prior)
		}
	}
}
