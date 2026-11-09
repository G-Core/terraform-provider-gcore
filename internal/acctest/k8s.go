package acctest

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/gcore-go/packages/param"
)

// k8sVersionEnv pins the Kubernetes version used by acceptance tests instead
// of the latest one the API offers.
const k8sVersionEnv = "GCORE_ACCTEST_K8S_VERSION"

var (
	latestK8SVersionOnce sync.Once
	cachedK8SVersion     string
	cachedK8SVersionErr  error
)

// LatestK8SVersion returns the newest Kubernetes version that new clusters can
// use in the configured project and region, or the value of
// GCORE_ACCTEST_K8S_VERSION when it is set. The result is cached so the API is
// called at most once per test binary.
//
// Tests resolve the version at run time because the API retires old versions:
// a hardcoded version breaks once the API stops accepting it. The newest
// version is the last one to be retired.
//
// It skips the test if TF_ACC is not set, preventing failures during regular
// unit test runs.
func LatestK8SVersion(t *testing.T) string {
	t.Helper()

	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	if v := os.Getenv(k8sVersionEnv); v != "" {
		return v
	}

	latestK8SVersionOnce.Do(func() {
		cachedK8SVersion, cachedK8SVersionErr = fetchLatestK8SVersion()
	})

	if cachedK8SVersionErr != nil {
		t.Fatalf("failed to discover latest Kubernetes version: %s", cachedK8SVersionErr)
	}
	return cachedK8SVersion
}

func fetchLatestK8SVersion() (string, error) {
	client, err := NewGcoreClient()
	if err != nil {
		return "", fmt.Errorf("creating API client: %w", err)
	}

	projectID, err := strconv.ParseInt(os.Getenv("GCORE_CLOUD_PROJECT_ID"), 10, 64)
	if err != nil {
		return "", fmt.Errorf("parsing GCORE_CLOUD_PROJECT_ID: %w", err)
	}
	regionID, err := strconv.ParseInt(os.Getenv("GCORE_CLOUD_REGION_ID"), 10, 64)
	if err != nil {
		return "", fmt.Errorf("parsing GCORE_CLOUD_REGION_ID: %w", err)
	}

	iter := client.Cloud.K8S.ListVersionsAutoPaging(
		context.Background(),
		cloud.K8SListVersionsParams{
			ProjectID: param.NewOpt(projectID),
			RegionID:  param.NewOpt(regionID),
		},
	)

	var best string
	var bestParts [3]int
	for iter.Next() {
		v := iter.Current().Version
		parts, err := parseK8SVersion(v)
		if err != nil {
			continue
		}
		if best == "" || compareK8SVersions(parts, bestParts) > 0 {
			best = v
			bestParts = parts
		}
	}
	if err := iter.Err(); err != nil {
		return "", fmt.Errorf("listing Kubernetes versions: %w", err)
	}

	if best == "" {
		return "", fmt.Errorf("no Kubernetes versions available in project %d, region %d", projectID, regionID)
	}
	return best, nil
}

// parseK8SVersion parses "v1.37.1" into [1, 37, 1].
func parseK8SVersion(v string) ([3]int, error) {
	var out [3]int
	parts := strings.Split(strings.TrimPrefix(v, "v"), ".")
	if len(parts) != 3 {
		return out, fmt.Errorf("invalid version %q", v)
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return out, fmt.Errorf("invalid version %q: %w", v, err)
		}
		out[i] = n
	}
	return out, nil
}

func compareK8SVersions(a, b [3]int) int {
	for i := range a {
		if a[i] != b[i] {
			return a[i] - b[i]
		}
	}
	return 0
}
