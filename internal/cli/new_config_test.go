package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wkqco33/wgen/config"
	"github.com/wkqco33/wgen/generator"
)

// newEnvWithConfig 저장된 설정을 사용하는 테스트 환경을 만든다.
func newEnvWithConfig(t *testing.T, mutate func(*config.Config)) *testEnv {
	t.Helper()
	te := newTestEnv(t)
	cfg := config.Defaults()
	if mutate != nil {
		mutate(&cfg)
	}
	if err := config.Save(te.Env.ConfigPath, cfg); err != nil {
		t.Fatalf("save config failed: %v", err)
	}
	return te
}

func TestNewCmd_UsesConfigDefaultTemplate(t *testing.T) {
	te := newEnvWithConfig(t, func(cfg *config.Config) {
		cfg.Generation.DefaultTemplate = "py/server"
	})
	chdirTemp(t)

	if err := te.run(t, NewCmd, "new", "demo", "--dry-run", "--format", "json"); err != nil {
		t.Fatalf("new failed: %v\nstderr=%s", err, te.Stderr.String())
	}
	var got dryRunResult
	if err := json.Unmarshal(te.Stdout.Bytes(), &got); err != nil {
		t.Fatalf("expected valid JSON: %v", err)
	}
	if got.Lang != "py" || got.Template != "server" {
		t.Fatalf("expected config default template py/server, got %+v", got)
	}
}

func TestNewCmd_ConfigLanguageMismatchFallsBackToLangDefault(t *testing.T) {
	te := newEnvWithConfig(t, func(cfg *config.Config) {
		cfg.Generation.DefaultTemplate = "full"
	})
	chdirTemp(t)

	if err := te.run(t, NewCmd, "new", "demo", "--lang", "py", "--dry-run", "--format", "json"); err != nil {
		t.Fatalf("new failed: %v\nstderr=%s", err, te.Stderr.String())
	}
	var got dryRunResult
	if err := json.Unmarshal(te.Stdout.Bytes(), &got); err != nil {
		t.Fatalf("expected valid JSON: %v", err)
	}
	if got.Lang != "py" || got.Template != "cli" {
		t.Fatalf("expected py/cli fallback, got %+v", got)
	}
}

func TestNewCmd_UsesConfigDefaultOutput(t *testing.T) {
	te := newEnvWithConfig(t, func(cfg *config.Config) {
		cfg.Generation.DefaultTemplate = "minimal"
		cfg.Generation.DefaultOutput = "out"
	})
	te.Env.Yes = true
	chdirTemp(t)

	if err := te.run(t, NewCmd, "new", "demo"); err != nil {
		t.Fatalf("new failed: %v\nstderr=%s", err, te.Stderr.String())
	}
	if _, err := os.Stat(filepath.Join("out", "demo", "main.go")); err != nil {
		t.Fatalf("expected generated file under config output dir: %v", err)
	}
}

func TestNewCmd_ConfigGitDefault(t *testing.T) {
	te := newEnvWithConfig(t, func(cfg *config.Config) {
		cfg.Generation.DefaultTemplate = "minimal"
		cfg.Generation.Git = true
	})
	te.Env.Yes = true
	chdirTemp(t)

	if err := te.run(t, NewCmd, "new", "demo"); err != nil {
		t.Fatalf("new failed: %v\nstderr=%s", err, te.Stderr.String())
	}
	if _, err := os.Stat(filepath.Join("demo", ".git")); err != nil {
		t.Fatalf("expected git repository from config default: %v", err)
	}
}

func TestNewCmd_ConfigConfirmFalseSkipsPrompt(t *testing.T) {
	te := newEnvWithConfig(t, func(cfg *config.Config) {
		cfg.Generation.DefaultTemplate = "minimal"
		cfg.Generation.Confirm = false
	})
	chdirTemp(t)
	if err := os.MkdirAll("demo", 0o755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}

	if err := te.run(t, NewCmd, "new", "demo"); err != nil {
		t.Fatalf("expected non-interactive overwrite without prompt, got %v", err)
	}
	if _, err := os.Stat(filepath.Join("demo", "main.go")); err != nil {
		t.Fatalf("expected generated main.go: %v", err)
	}
}

func TestNewCmd_DryRunJSONReportsResolvedOptions(t *testing.T) {
	te := newTestEnv(t)
	chdirTemp(t)

	if err := te.run(t, NewCmd, "new", "demo", "--lang", "py", "-t", "server", "--grpc", "--sqlite", "--dry-run", "--format", "json"); err != nil {
		t.Fatalf("new failed: %v\nstderr=%s", err, te.Stderr.String())
	}
	var got dryRunResult
	if err := json.Unmarshal(te.Stdout.Bytes(), &got); err != nil {
		t.Fatalf("expected valid JSON: %v", err)
	}
	if got.Lang != "py" || got.Template != "server" || !got.GRPC || !got.SQLite {
		t.Fatalf("expected resolved py/server options, got %+v", got)
	}
}

func TestNewCmd_ConfigLoadError(t *testing.T) {
	te := newTestEnv(t)
	if err := os.WriteFile(te.Env.ConfigPath, []byte("version: 99\n"), 0o600); err != nil {
		t.Fatalf("write config failed: %v", err)
	}
	chdirTemp(t)

	err := te.run(t, NewCmd, "new", "demo", "-t", "minimal", "--dry-run")
	if err == nil || !strings.Contains(err.Error(), "버전") {
		t.Fatalf("expected config load error, got %v", err)
	}
	var usageErr *generator.UsageError
	if errors.As(err, &usageErr) {
		t.Fatalf("config load error must not be a usage error: %v", err)
	}
}
