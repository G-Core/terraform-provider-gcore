package dns_zone_dnssec

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/G-Core/gcore-go"
	"github.com/G-Core/gcore-go/option"
)

// newDnssecAPI serves GET /dns/v2/zones/example.com with the given dnssec_enabled
// value, and GET /dns/v2/zones/example.com/dnssec with the given status and body
func newDnssecAPI(t *testing.T, zoneStatus int, dnssecEnabled bool, dnssecStatus int, dnssecBody string) *gcore.Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch req.URL.Path {
		case "/dns/v2/zones/example.com":
			w.WriteHeader(zoneStatus)
			if dnssecEnabled {
				_, _ = w.Write([]byte(`{"name":"example.com","dnssec_enabled":true}`))
			} else {
				_, _ = w.Write([]byte(`{"name":"example.com","dnssec_enabled":false}`))
			}
		case "/dns/v2/zones/example.com/dnssec":
			w.WriteHeader(dnssecStatus)
			_, _ = w.Write([]byte(dnssecBody))
		default:
			t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusTeapot)
		}
	}))
	t.Cleanup(server.Close)
	client := gcore.NewClient(
		option.WithBaseURL(server.URL),
		option.WithAPIKey("test"),
		option.WithMaxRetries(0),
	)
	return &client
}

func TestReadDnssecZoneNotFound(t *testing.T) {
	client := newDnssecAPI(t, http.StatusNotFound, false, http.StatusOK, `{}`)

	_, found, err := readDnssec(context.Background(), client, "example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if found {
		t.Fatal("found = true for a zone that returns 404, want false")
	}
}

func TestReadDnssecOff(t *testing.T) {
	client := newDnssecAPI(t, http.StatusOK, false, http.StatusBadRequest, `{"error":"dnssec is disabled"}`)

	body, found, err := readDnssec(context.Background(), client, "example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !found || string(body) != `{"enabled":false}` {
		t.Fatalf("got found = %v, body = %s; want found = true, body = {\"enabled\":false}", found, body)
	}
}

func TestReadDnssecOn(t *testing.T) {
	client := newDnssecAPI(t, http.StatusOK, true, http.StatusOK, `{"algorithm":"13","ds":"example.com. 3600 IN DS 1 13 2 ABC"}`)

	body, found, err := readDnssec(context.Background(), client, "example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !found {
		t.Fatal("found = false, want true")
	}
	enabled, err := isEnabled(body)
	if err != nil || !enabled {
		t.Fatalf("isEnabled(%s) = %v, %v; want true, nil", body, enabled, err)
	}
}

// A 404 from GET /dnssec while the zone exists must not count as "not found".
// Otherwise Read removes the resource from state and the next apply creates new keys
func TestReadDnssecNotFoundAfterZoneIsAnError(t *testing.T) {
	client := newDnssecAPI(t, http.StatusOK, true, http.StatusNotFound, `{"error":"not found"}`)

	_, found, err := readDnssec(context.Background(), client, "example.com")
	if err == nil {
		t.Fatalf("got found = %v and no error, want an error", found)
	}
}
