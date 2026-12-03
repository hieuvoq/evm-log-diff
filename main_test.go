package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	v1        = "examples/routed/v1.json"
	v2        = "examples/routed/v2.json"
	routedLog = "examples/routed/log.json"
	alice     = "0x1111111111111111111111111111111111111111"
	bob       = "0x2222222222222222222222222222222222222222"
)

func invoke(t *testing.T, old, new, log string, wantCode int) string {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run([]string{"--old", old, "--new", new, "--log", log}, &stdout, &stderr)
	if code != wantCode || stderr.Len() != 0 {
		t.Fatalf("exit %d, want %d\nstdout: %s\nstderr: %s", code, wantCode, &stdout, &stderr)
	}
	return stdout.String()
}

func requireRow(t *testing.T, report, row string) {
	t.Helper()
	for _, line := range strings.Split(report, "\n") {
		if strings.Join(strings.Fields(line), " ") == row {
			return
		}
	}
	t.Fatalf("missing row %q in:\n%s", row, report)
}

func fixture(t *testing.T, json string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fixture.json")
	if err := os.WriteFile(path, []byte(json), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestSameABI(t *testing.T) {
	report := invoke(t, v2, v2, routedLog, 0)
	requireRow(t, report, "payer "+alice+" "+alice+" same")
	requireRow(t, report, "recipient "+bob+" "+bob+" same")
	requireRow(t, report, "amount 100 100 same")
}

func TestSwappedIndexedAddresses(t *testing.T) {
	report := invoke(t, v1, v2, routedLog, 1)
	requireRow(t, report, "payer "+bob+" "+alice+" changed")
	requireRow(t, report, "recipient "+alice+" "+bob+" changed")
	requireRow(t, report, "amount 100 100 same")
}

func TestOneABICannotDecode(t *testing.T) {
	noIndexed := fixture(t, `[{"type":"event","name":"Routed","inputs":[{"name":"payer","type":"address"},{"name":"recipient","type":"address"},{"name":"amount","type":"uint256"}]}]`)
	for _, tc := range []struct{ old, new, failed, ok string }{
		{noIndexed, v2, "OLD", "NEW"}, {v2, noIndexed, "NEW", "OLD"},
	} {
		report := invoke(t, tc.old, tc.new, routedLog, 2)
		requireRow(t, report, tc.failed+": decode failed: Routed(address,address,uint256) expects 0 indexed topics, got 1")
		requireRow(t, report, tc.ok+": Routed(address,address,uint256)")
		requireRow(t, report, "payer = "+alice)
		requireRow(t, report, "recipient = "+bob)
	}
}
