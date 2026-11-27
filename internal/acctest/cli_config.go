package acctest

import (
	"os"
	"path/filepath"
	"testing"
)

// cliConfig installs every provider from its registry, with no dev_overrides,
// mirrors or other local provider sources.
const cliConfig = `provider_installation {
  direct {}
}
`

// IsolateCLIConfig points Terraform at an empty CLI configuration for the rest
// of the test, so external providers come from the registry.
//
// Call it in a test that runs a published release through ExternalProviders.
// A dev_overrides block in the developer's CLI configuration replaces that
// release with the local build, and the test passes without running the
// release it names. It uses t.Setenv, which rules out a parallel test.
func IsolateCLIConfig(t *testing.T) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "terraform.tfrc")
	if err := os.WriteFile(path, []byte(cliConfig), 0o600); err != nil {
		t.Fatalf("writing the Terraform CLI configuration: %v", err)
	}
	t.Setenv("TF_CLI_CONFIG_FILE", path)
}
