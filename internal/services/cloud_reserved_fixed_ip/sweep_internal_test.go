package cloud_reserved_fixed_ip

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/G-Core/gcore-go"
	"github.com/G-Core/gcore-go/option"
)

// fakeCloud serves the reserved fixed IP list, delete and task calls, and
// records which addresses were deleted.
type fakeCloud struct {
	mu      sync.Mutex
	deleted []string
}

func (f *fakeCloud) handler(t *testing.T, ips []map[string]any) http.Handler {
	const listPath = "/cloud/v1/reserved_fixed_ips/1/2"
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == listPath:
			q := r.URL.Query()
			if q.Get("external_only") != "true" || q.Get("available_only") != "true" {
				t.Errorf("expected external_only and available_only, got %s", r.URL.RawQuery)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"count": len(ips), "results": ips})
		case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, listPath+"/"):
			f.mu.Lock()
			f.deleted = append(f.deleted, strings.TrimPrefix(r.URL.Path, listPath+"/"))
			f.mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"tasks": []string{"task-1"}})
		case r.Method == http.MethodGet && r.URL.Path == "/cloud/v1/tasks/task-1":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "task-1", "state": "FINISHED"})
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	})
}

// reservedIP builds a list entry. attachedTo, when set, is the ID of the
// resource holding the address, reported both as an attachment and in the
// reservation as the API does.
func reservedIP(portID string, external bool, attachedTo string) map[string]any {
	attachments := []map[string]any{}
	reservation := map[string]any{"status": "DOWN", "resource_id": nil, "resource_type": nil}
	if attachedTo != "" {
		attachments = append(attachments, map[string]any{"resource_id": attachedTo, "resource_type": "instance"})
		reservation = map[string]any{"status": "ACTIVE", "resource_id": attachedTo, "resource_type": "instance"}
	}
	return map[string]any{
		"port_id":          portID,
		"fixed_ip_address": "192.0.2.1",
		"is_external":      external,
		"created_at":       "2026-10-01T00:00:00Z",
		"status":           "DOWN",
		"attachments":      attachments,
		"reservation":      reservation,
	}
}

func runSweep(t *testing.T, ips []map[string]any, deleteAll bool) []string {
	t.Helper()
	fake := &fakeCloud{}
	srv := httptest.NewServer(fake.handler(t, ips))
	defer srv.Close()

	client := gcore.NewClient(
		option.WithAPIKey("not-a-real-key"),
		option.WithBaseURL(srv.URL),
		option.WithMaxRetries(0),
	)
	if err := sweepReservedFixedIPs(context.Background(), &client, 1, 2, deleteAll); err != nil {
		t.Fatalf("sweep returned an error: %s", err)
	}
	return fake.deleted
}

func sweepFixture() []map[string]any {
	// An attachment the reservation does not mention, and the reverse, are
	// both treated as attached.
	attachmentOnly := reservedIP("attachment-only", true, "")
	attachmentOnly["attachments"] = []map[string]any{{"resource_id": "lb-1", "resource_type": "loadbalancer"}}
	reservationOnly := reservedIP("reservation-only", true, "")
	reservationOnly["reservation"] = map[string]any{"status": "DOWN", "resource_id": "vm-2", "resource_type": "instance"}

	return []map[string]any{
		reservedIP("leftover", true, ""),
		reservedIP("attached", true, "vm-1"),
		attachmentOnly,
		reservationOnly,
		reservedIP("internal", false, ""),
	}
}

// TestSweepReservedFixedIPsListsOnlyByDefault pins the property that makes this
// sweeper tolerable: it establishes no ownership, so without the flag it must
// delete nothing, however many unattached addresses it finds.
func TestSweepReservedFixedIPsListsOnlyByDefault(t *testing.T) {
	if deleted := runSweep(t, sweepFixture(), false); len(deleted) != 0 {
		t.Fatalf("expected no deletes, got %v", deleted)
	}
}

// TestSweepReservedFixedIPsDeletesOnlyUnattachedExternal checks that the flag
// never reaches an address that is attached or internal.
func TestSweepReservedFixedIPsDeletesOnlyUnattachedExternal(t *testing.T) {
	deleted := runSweep(t, sweepFixture(), true)
	if want := []string{"leftover"}; !reflect.DeepEqual(deleted, want) {
		t.Fatalf("expected deletes %v, got %v", want, deleted)
	}
}
