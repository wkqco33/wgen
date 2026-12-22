package cli

import (
	"strings"
	"testing"
)

func TestNewCmd_WarnsUnsupportedOptions(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantWarn   string
		forbidWarn string
	}{
		{name: "license on go", args: []string{"new", "demo", "-t", "go/minimal", "--license", "mit", "--dry-run"}, wantWarn: "--license"},
		{name: "ci on go", args: []string{"new", "demo", "-t", "go/minimal", "--ci", "--dry-run"}, wantWarn: "--ci"},
		{name: "llm on go", args: []string{"new", "demo", "-t", "go/minimal", "--llm", "--dry-run"}, wantWarn: "--llm"},
		{name: "sqlite on cpp", args: []string{"new", "demo", "-t", "cpp/cli", "--sqlite", "--dry-run"}, wantWarn: "--sqlite"},
		{name: "cpp-standard explicit on go", args: []string{"new", "demo", "-t", "go/minimal", "--cpp-standard", "17", "--dry-run"}, wantWarn: "--cpp-standard"},
		{name: "license supported on cpp", args: []string{"new", "demo", "-t", "cpp/cli", "--license", "mit", "--dry-run"}, forbidWarn: "--license"},
		{name: "default cpp-standard on go does not warn", args: []string{"new", "demo", "-t", "go/minimal", "--dry-run"}, forbidWarn: "--cpp-standard"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			te := newTestEnv(t)
			chdirTemp(t)
			if err := te.run(t, NewCmd, tc.args...); err != nil {
				t.Fatalf("new failed: %v\nstderr=%s", err, te.Stderr.String())
			}
			stderr := te.Stderr.String()
			if tc.wantWarn != "" {
				if !strings.Contains(stderr, tc.wantWarn) || !strings.Contains(stderr, "지원하지 않습니다") {
					t.Fatalf("expected unsupported warning for %s, got %q", tc.wantWarn, stderr)
				}
			}
			if tc.forbidWarn != "" && strings.Contains(stderr, tc.forbidWarn) {
				t.Fatalf("unexpected warning for %s, got %q", tc.forbidWarn, stderr)
			}
		})
	}
}
