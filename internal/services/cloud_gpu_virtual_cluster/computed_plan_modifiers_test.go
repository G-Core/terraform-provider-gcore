package cloud_gpu_virtual_cluster_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"

	"github.com/G-Core/terraform-provider-gcore/internal/services/cloud_gpu_virtual_cluster"
)

// TestCloudGPUVirtualClusterComputedAttributesArePinned guards against spec updates
// adding a read-only top-level attribute without a plan modifier. Plans for this
// resource are rarely byte-identical to prior state, so the framework marks every
// unpinned computed attribute "(known after apply)" and a no-op plan never
// converges (managed_by did exactly that).
func TestCloudGPUVirtualClusterComputedAttributesArePinned(t *testing.T) {
	t.Parallel()

	for name, attr := range cloud_gpu_virtual_cluster.ResourceSchema(context.TODO()).Attributes {
		if !attr.IsComputed() || attr.IsOptional() || attr.IsRequired() {
			continue
		}

		var pinned bool
		switch a := attr.(type) {
		case schema.StringAttribute:
			pinned = len(a.PlanModifiers) > 0
		case schema.BoolAttribute:
			pinned = len(a.PlanModifiers) > 0
		case schema.Int64Attribute:
			pinned = len(a.PlanModifiers) > 0
		case schema.ListAttribute:
			pinned = len(a.PlanModifiers) > 0
		case schema.MapAttribute:
			pinned = len(a.PlanModifiers) > 0
		default:
			t.Errorf("%s: unhandled computed attribute type %T, extend this test", name, attr)
			continue
		}

		if !pinned {
			t.Errorf("computed-only attribute %q has no plan modifier; it will drift to (known after apply) on every plan", name)
		}
	}
}
