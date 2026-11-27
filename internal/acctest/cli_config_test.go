package acctest

import (
	"os"
	"testing"
)

func TestIsolateCLIConfig(t *testing.T) {
	t.Setenv("TF_CLI_CONFIG_FILE", "/nonexistent/terraform.tfrc")

	IsolateCLIConfig(t)

	got, err := os.ReadFile(os.Getenv("TF_CLI_CONFIG_FILE"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != cliConfig {
		t.Errorf("CLI configuration = %q, want %q", got, cliConfig)
	}
}
