package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigShow_WarnsDeprecatedEnv(t *testing.T) {
	t.Setenv("WTEMP_AI_MODEL", "old-model")
	te := newTestEnv(t)
	te.Env.ConfigPath = filepath.Join(t.TempDir(), "config.yaml")
	if err := te.run(t, ConfigCmd, "config", "show"); err != nil {
		t.Fatalf("config show failed: %v", err)
	}
	if !strings.Contains(te.Stderr.String(), "WTEMP_AI_MODEL") {
		t.Fatalf("expected deprecation warning for WTEMP_AI_MODEL, got %q", te.Stderr.String())
	}
}
