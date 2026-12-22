package cli

import (
	"errors"
	"testing"

	"github.com/wkqco33/wgen/config"
	"github.com/wkqco33/wgen/generator"
)

func TestAICmd_InvalidPlanReturnsUsageError(t *testing.T) {
	planJSON := `{"project_name":"demo","module_name":"demo","lang":"go","template":"unknown","sqlite":false,"summary":"bad"}`
	te := newAIEnv(t, startAIPlanServer(t, planJSON).URL)
	chdirTemp(t)

	err := te.run(t, AICmd, "ai", "bad plan", "--dry-run")
	if err == nil {
		t.Fatal("expected plan validation error")
	}
	var usageErr *generator.UsageError
	if !errors.As(err, &usageErr) {
		t.Fatalf("expected *UsageError for invalid plan, got %T: %v", err, err)
	}
	var externalErr *generator.ExternalError
	if errors.As(err, &externalErr) {
		t.Fatalf("invalid plan must not be classified as external provider error: %v", err)
	}
}

func TestAICmd_UnsupportedOverrideReturnsUsageError(t *testing.T) {
	planJSON := `{"project_name":"demo","module_name":"demo","lang":"go","template":"go/minimal","sqlite":false,"summary":"minimal"}`
	te := newAIEnv(t, startAIPlanServer(t, planJSON).URL)
	chdirTemp(t)

	err := te.run(t, AICmd, "ai", "minimal", "--name", "demo", "--grpc", "--dry-run")
	if err == nil {
		t.Fatal("expected usage error for unsupported --grpc")
	}
	var usageErr *generator.UsageError
	if !errors.As(err, &usageErr) {
		t.Fatalf("expected *UsageError, got %T: %v", err, err)
	}
}

func TestAICmd_ProviderErrorReturnsExternalError(t *testing.T) {
	te := newTestEnv(t)
	cfg := config.Defaults()
	cfg.AI.Provider = "openai-compatible"
	cfg.AI.BaseURL = "http://127.0.0.1:1"
	cfg.AI.Model = "test-model"
	cfg.AI.Timeout = "1s"
	cfg.AI.MaxRetries = 0
	if err := config.Save(te.Env.ConfigPath, cfg); err != nil {
		t.Fatalf("save config failed: %v", err)
	}
	chdirTemp(t)

	err := te.run(t, AICmd, "ai", "minimal", "--dry-run")
	if err == nil {
		t.Fatal("expected provider error")
	}
	var externalErr *generator.ExternalError
	if !errors.As(err, &externalErr) {
		t.Fatalf("expected *ExternalError for provider failure, got %T: %v", err, err)
	}
}
