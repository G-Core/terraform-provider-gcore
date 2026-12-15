package cloud_port_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/G-Core/terraform-provider-gcore/internal/services/cloud_port"
)

// TestCloudPortResourceSchemaInputs checks the input and computed settings of design D2.
func TestCloudPortResourceSchemaInputs(t *testing.T) {
	t.Parallel()

	attrs := cloud_port.ResourceSchema(context.Background()).Attributes

	type want struct {
		required, optional, computed bool
	}
	cases := map[string]want{
		"id":                    {computed: true},
		"project_id":            {required: true},
		"region_id":             {required: true},
		"network_id":            {optional: true, computed: true},
		"ip_assignments":        {optional: true, computed: true},
		"security_group_ids":    {optional: true, computed: true},
		"allowed_address_pairs": {optional: true, computed: true},
		"port_security_enabled": {optional: true, computed: true},
		"tags":                  {optional: true, computed: true},
		"mac_address":           {computed: true},
		"attached_to":           {computed: true},
		"capabilities":          {computed: true},
		"managed_by":            {computed: true},
		"system_tags":           {computed: true},
		"created_at":            {computed: true},
		"updated_at":            {computed: true},
	}
	for name, w := range cases {
		attr, ok := attrs[name]
		if !ok {
			t.Errorf("attribute %q is missing", name)
			continue
		}
		if attr.IsRequired() != w.required || attr.IsOptional() != w.optional || attr.IsComputed() != w.computed {
			t.Errorf("attribute %q: required=%v optional=%v computed=%v, want %+v",
				name, attr.IsRequired(), attr.IsOptional(), attr.IsComputed(), w)
		}
	}

	for _, name := range []string{"is_vip", "dry_run", "target_type", "name"} {
		if _, ok := attrs[name]; ok {
			t.Errorf("attribute %q must not exist", name)
		}
	}

	if _, ok := attrs["security_group_ids"].(schema.SetAttribute); !ok {
		t.Errorf("security_group_ids is %T, want a set", attrs["security_group_ids"])
	}
	if _, ok := attrs["allowed_address_pairs"].(schema.SetNestedAttribute); !ok {
		t.Errorf("allowed_address_pairs is %T, want a nested set", attrs["allowed_address_pairs"])
	}
	assignments, ok := attrs["ip_assignments"].(schema.ListNestedAttribute)
	if !ok {
		t.Fatalf("ip_assignments is %T, want a nested list", attrs["ip_assignments"])
	}
	// Every nested value is optional and computed, so an omitted collection keeps its state.
	// A validator still requires subnet_id and the address of a pair in each configured entry.
	nested := assignments.NestedObject.Attributes
	for name, attr := range nested {
		if !attr.IsOptional() || !attr.IsComputed() {
			t.Errorf("ip_assignments.%s must be optional and computed", name)
		}
	}
	if len(nested["subnet_id"].(schema.StringAttribute).Validators) == 0 {
		t.Error("ip_assignments.subnet_id has no validator that requires it")
	}
	pairs := attrs["allowed_address_pairs"].(schema.SetNestedAttribute).NestedObject.Attributes["ip_address"].(schema.StringAttribute)
	if !pairs.IsOptional() || !pairs.IsComputed() || len(pairs.Validators) == 0 {
		t.Error("allowed_address_pairs.ip_address must be optional, computed and required by a validator")
	}
}

// TestCloudPortDataSourcesRequireProject checks that the data sources do not take the project of the
// provider.
func TestCloudPortDataSourcesRequireProject(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	if !cloud_port.DataSourceSchema(ctx).Attributes["project_id"].IsRequired() {
		t.Error("gcore_cloud_port data source: project_id must be required")
	}
	if !cloud_port.ListDataSourceSchema(ctx).Attributes["project_id"].IsRequired() {
		t.Error("gcore_cloud_ports data source: project_id must be required")
	}
}

// TestCloudPortRequiresSubnetInEachEntry checks the validator of ip_assignments.subnet_id.
func TestCloudPortRequiresSubnetInEachEntry(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	subnet := cloud_port.ResourceSchema(ctx).Attributes["ip_assignments"].(schema.ListNestedAttribute).
		NestedObject.Attributes["subnet_id"].(schema.StringAttribute)
	run := func(value types.String) bool {
		failed := false
		for _, v := range subnet.Validators {
			resp := &validator.StringResponse{}
			v.ValidateString(ctx, validator.StringRequest{
				Path:        path.Root("ip_assignments").AtListIndex(0).AtName("subnet_id"),
				ConfigValue: value,
			}, resp)
			failed = failed || resp.Diagnostics.HasError()
		}
		return failed
	}
	if !run(types.StringNull()) {
		t.Error("an entry without subnet_id passed validation")
	}
	if run(types.StringValue("b39792c3-3160-4356-912e-ba396c95cdcf")) || run(types.StringUnknown()) {
		t.Error("an entry with a subnet_id failed validation")
	}
}

// TestCloudPortRejectsAnEmptyAssignmentList checks that an explicit empty list fails validation,
// because the API needs at least one address.
func TestCloudPortRejectsAnEmptyAssignmentList(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	assignments := cloud_port.ResourceSchema(ctx).Attributes["ip_assignments"].(schema.ListNestedAttribute)
	elemType := assignments.NestedObject.Type().(types.ObjectType)
	check := func(value types.List) bool {
		failed := false
		for _, v := range assignments.ListValidators() {
			resp := &validator.ListResponse{}
			v.ValidateList(ctx, validator.ListRequest{Path: path.Root("ip_assignments"), ConfigValue: value}, resp)
			failed = failed || resp.Diagnostics.HasError()
		}
		return failed
	}

	if !check(types.ListValueMust(elemType, []attr.Value{})) {
		t.Error("an empty ip_assignments list passed validation")
	}
	one := types.ObjectValueMust(elemType.AttrTypes, map[string]attr.Value{
		"subnet_id":  types.StringValue("b39792c3-3160-4356-912e-ba396c95cdcf"),
		"ip_address": types.StringNull(),
	})
	if check(types.ListValueMust(elemType, []attr.Value{one})) {
		t.Error("a list with one assignment failed validation")
	}
	if check(types.ListNull(elemType)) {
		t.Error("an omitted ip_assignments list failed validation")
	}
}
