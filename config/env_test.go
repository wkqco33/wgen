package config

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestApplyEnv_OverridesProviderAndModel(t *testing.T) {
	t.Setenv("WTEMP_AI_PROVIDER", "openai")
	t.Setenv("WTEMP_AI_MODEL", "test-model")
	t.Setenv("WTEMP_AI_BASE_URL", "http://base")
	t.Setenv("WTEMP_AI_TIMEOUT", "2s")
	t.Setenv("WTEMP_AI_MAX_RETRIES", "4")
	t.Setenv("WTEMP_AI_ENDPOINT", "endpoint")
	t.Setenv("WTEMP_AI_API_VERSION", "v2")
	t.Setenv("WTEMP_AI_API_KEY", "generic-secret")
	t.Setenv("OPENAI_API_KEY", "env-secret")
	cfg := Defaults()
	ApplyEnv(&cfg)
	if cfg.AI.Provider != "openai" || cfg.AI.Model != "test-model" || cfg.AI.APIKey != "env-secret" || cfg.AI.BaseURL != "http://base" || cfg.AI.MaxRetries != 4 || cfg.AI.Endpoint != "endpoint" || cfg.AI.APIVersion != "v2" {
		t.Fatalf("unexpected environment config: %+v", cfg.AI)
	}
}

func TestApplyEnv_AzureKey(t *testing.T) {
	t.Setenv("AZURE_OPENAI_API_KEY", "azure-secret")
	cfg := Defaults()
	cfg.AI.Provider = "azure"
	ApplyEnv(&cfg)
	if cfg.AI.APIKey != "azure-secret" {
		t.Fatalf("expected Azure key, got %q", cfg.AI.APIKey)
	}
}

func TestApplyEnv_WGENPrefixTakesPrecedence(t *testing.T) {
	t.Setenv("WGEN_AI_PROVIDER", "openai")
	t.Setenv("WGEN_AI_MODEL", "new-model")
	t.Setenv("WTEMP_AI_PROVIDER", "azure")
	t.Setenv("WTEMP_AI_MODEL", "old-model")
	cfg := Defaults()
	ApplyEnv(&cfg)
	if cfg.AI.Provider != "openai" || cfg.AI.Model != "new-model" {
		t.Fatalf("expected WGEN_* values to win, got %+v", cfg.AI)
	}
}

func TestApplyEnvWithWarn_ReportsDeprecatedVariables(t *testing.T) {
	t.Setenv("WTEMP_AI_MODEL", "old-model")
	cfg := Defaults()
	var warnings []string
	ApplyEnvWithWarn(&cfg, func(format string, a ...any) {
		warnings = append(warnings, fmt.Sprintf(format, a...))
	})
	if cfg.AI.Model != "old-model" {
		t.Fatalf("expected deprecated WTEMP_AI_MODEL to apply, got %q", cfg.AI.Model)
	}
	joined := strings.Join(warnings, "\n")
	if !strings.Contains(joined, "WTEMP_AI_MODEL") || !strings.Contains(joined, "WGEN_AI_MODEL") {
		t.Fatalf("expected deprecation warning naming both variables, got %q", joined)
	}
}

func TestResolvePath_PrefersWGENConfig(t *testing.T) {
	wgenPath := filepath.Join(t.TempDir(), "wgen.yaml")
	t.Setenv("WGEN_CONFIG", wgenPath)
	t.Setenv("WTEMP_CONFIG", filepath.Join(t.TempDir(), "wtemp.yaml"))
	got, err := ResolvePath("")
	if err != nil || got != wgenPath {
		t.Fatalf("expected %q, got %q (err=%v)", wgenPath, got, err)
	}
}

func TestResolvePathWithWarn_WarnsDeprecatedWTEMPConfig(t *testing.T) {
	t.Setenv("WGEN_CONFIG", "")
	wtempPath := filepath.Join(t.TempDir(), "wtemp.yaml")
	t.Setenv("WTEMP_CONFIG", wtempPath)
	var warnings []string
	got, err := ResolvePathWithWarn("", func(format string, a ...any) {
		warnings = append(warnings, fmt.Sprintf(format, a...))
	})
	if err != nil || got != wtempPath {
		t.Fatalf("expected %q, got %q (err=%v)", wtempPath, got, err)
	}
	joined := strings.Join(warnings, "\n")
	if !strings.Contains(joined, "WTEMP_CONFIG") || !strings.Contains(joined, "WGEN_CONFIG") {
		t.Fatalf("expected deprecation warning naming both variables, got %q", joined)
	}
}

func TestResolvePath_FallsBackToWTEMPConfig(t *testing.T) {
	wtempPath := filepath.Join(t.TempDir(), "wtemp.yaml")
	t.Setenv("WGEN_CONFIG", "")
	t.Setenv("WTEMP_CONFIG", wtempPath)
	got, err := ResolvePath("")
	if err != nil || got != wtempPath {
		t.Fatalf("expected %q, got %q (err=%v)", wtempPath, got, err)
	}
}
