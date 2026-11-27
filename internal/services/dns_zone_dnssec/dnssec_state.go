package dns_zone_dnssec

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/G-Core/gcore-go"
	"github.com/G-Core/gcore-go/dns"
	"github.com/G-Core/gcore-go/option"
	"github.com/G-Core/gcore-go/packages/param"

	"github.com/G-Core/terraform-provider-gcore/internal/logging"
)

// readDnssec returns the DNSSEC state of a zone as JSON for apijson to decode.
// GET /dnssec fails with 400 when DNSSEC is off, so it checks the zone's
// dnssec_enabled first and returns {"enabled": false} without the DS fields.
// When DNSSEC is on, it returns the GET /dnssec body with "enabled": true added.
// found is false when the zone doesn't exist
func readDnssec(ctx context.Context, client *gcore.Client, name string) (body []byte, found bool, err error) {
	zone, err := client.DNS.Zones.Get(ctx, name, option.WithMiddleware(logging.Middleware(ctx)))
	if isNotFound(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if !zone.DnssecEnabled {
		return []byte(`{"enabled":false}`), true, nil
	}

	// The zone exists, so any error here, a 404 included, is returned as an error.
	// Treating a 404 as "not found" would remove the resource from state, and the
	// next apply would create new keys and break the DS record at the registrar
	res := new(http.Response)
	_, err = client.DNS.Zones.Dnssec.Get(
		ctx,
		name,
		option.WithResponseBodyInto(&res),
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if err != nil {
		return nil, false, err
	}
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, false, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, false, err
	}
	fields["enabled"] = json.RawMessage("true")
	body, err = json.Marshal(fields)
	return body, true, err
}

// isEnabled reports the "enabled" value of a body from readDnssec
func isEnabled(body []byte) (bool, error) {
	var state struct {
		Enabled bool `json:"enabled"`
	}
	err := json.Unmarshal(body, &state)
	return state.Enabled, err
}

// disableDnssec turns DNSSEC off, because the API has no DELETE endpoint for it.
// A zone that no longer exists counts as done
func disableDnssec(ctx context.Context, client *gcore.Client, name string) error {
	_, err := client.DNS.Zones.Dnssec.Update(
		ctx,
		name,
		dns.ZoneDnssecUpdateParams{Enabled: param.NewOpt(false)},
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if isNotFound(err) {
		return nil
	}
	return err
}

func isNotFound(err error) bool {
	var apiErr *gcore.Error
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound
}
