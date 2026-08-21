package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/DishanRajapaksha/industrial-cli-kit/contracttest"
	"github.com/DishanRajapaksha/industrial-cli-kit/exitcode"
	"opc-xml-da-cli/internal/config"
)

func runContractCLI(args ...string) contracttest.Result {
	var out, errOut bytes.Buffer
	code := NewApp(&out, &errOut).Run(args)
	return contracttest.Result{Code: code, Stdout: out.String(), Stderr: errOut.String()}
}

func writeContractConfig(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, config.StarterConfigYAML(), 0o600); err != nil {
		t.Fatalf("write contract config: %v", err)
	}
	return path
}

func TestSharedGlobalFlagContract(t *testing.T) {
	configPath := writeContractConfig(t)
	run := func(args ...string) contracttest.Result {
		return runContractCLI(append([]string{"--config", configPath}, args...)...)
	}
	contracttest.GlobalFlagPositioning(t, run, contracttest.GlobalFlagOptions{
		Success: []string{"validate-config"},
		Probes:  []contracttest.GlobalFlagProbe{{Name: "config", Value: configPath}},
	})
	contracttest.RejectsUnsupportedGlobalFlag(t, run)
}

func TestSharedSnapshotFormatContract(t *testing.T) {
	configPath := writeContractConfig(t)
	run := func(args ...string) contracttest.Result {
		return runContractCLI(append([]string{"--config", configPath}, args...)...)
	}
	// read validates the format before contacting the configured loopback
	// endpoint; offline requests fail with the protocol exit code.
	contracttest.Formats(t, run, contracttest.FormatOptions{
		Command:      []string{"read", "--item-name", "Test.Item"},
		Kind:         contracttest.SnapshotFormats,
		AcceptedCode: int(exitcode.Request),
	})
}

func TestSharedStreamFormatContract(t *testing.T) {
	configPath := writeContractConfig(t)
	args := []string{"--config", configPath, "watch", "--item-name", "Test.Item", "--duration", "1s"}
	run := func(extra ...string) contracttest.Result {
		return runContractCLI(append(append([]string{}, args...), extra...)...)
	}
	for _, format := range []string{"text", "jsonl", "csv"} {
		result := run("--format", format)
		if result.Code == int(exitcode.Config) {
			t.Errorf("watch --format %s rejected: %s", format, result.Stderr)
		}
	}
	for _, format := range []string{"yaml", "xml", "json"} {
		result := run("--format", format)
		if result.Code != int(exitcode.Config) {
			t.Errorf("watch --format %s exit = %d, want %d; stderr=%s", format, result.Code, int(exitcode.Config), result.Stderr)
		}
	}
}

func TestSharedOutputSeparation(t *testing.T) {
	contracttest.OutputSeparation(t, runContractCLI, []string{"completions", "bash"})
	contracttest.ErrorSeparation(t, runContractCLI, []string{"definitely-not-a-command"}, exitcode.Config)
}

func TestSharedUsageExitCodeContract(t *testing.T) {
	contracttest.ExitCodes(t, runContractCLI, contracttest.UsageExitCodeScenarios())
}
