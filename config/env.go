package config

import (
	"os"
	"strconv"
)

// ApplyEnv applies WGEN_* overrides without changing the stored config file.
// Provider-specific API key variables take precedence over the generic value.
func ApplyEnv(cfg *Config) {
	ApplyEnvWithWarn(cfg, nil)
}

// ApplyEnvWithWarn applies WGEN_* overrides and falls back to the deprecated
// WTEMP_* names, reporting each legacy variable through warn.
func ApplyEnvWithWarn(cfg *Config, warn func(format string, a ...any)) {
	applyStringEnv(&cfg.AI.Provider, "AI_PROVIDER", warn)
	applyStringEnv(&cfg.AI.Model, "AI_MODEL", warn)
	applyStringEnv(&cfg.AI.BaseURL, "AI_BASE_URL", warn)
	applyStringEnv(&cfg.AI.Timeout, "AI_TIMEOUT", warn)
	if value, legacy := lookupEnv("AI_MAX_RETRIES"); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			cfg.AI.MaxRetries = parsed
			warnDeprecated("AI_MAX_RETRIES", warn, legacy)
		}
	}
	applyStringEnv(&cfg.AI.Endpoint, "AI_ENDPOINT", warn)
	applyStringEnv(&cfg.AI.APIVersion, "AI_API_VERSION", warn)
	applyStringEnv(&cfg.AI.APIKey, "AI_API_KEY", warn)
	if value := os.Getenv("OPENAI_API_KEY"); value != "" && (cfg.AI.Provider == "openai" || cfg.AI.Provider == "openai-compatible") {
		cfg.AI.APIKey = value
	}
	if value := os.Getenv("AZURE_OPENAI_API_KEY"); value != "" && cfg.AI.Provider == "azure" {
		cfg.AI.APIKey = value
	}
}

func applyStringEnv(target *string, suffix string, warn func(format string, a ...any)) {
	value, legacy := lookupEnv(suffix)
	if value == "" {
		return
	}
	*target = value
	warnDeprecated(suffix, warn, legacy)
}

func lookupEnv(suffix string) (value string, legacyUsed bool) {
	if value := os.Getenv("WGEN_" + suffix); value != "" {
		return value, false
	}
	if value := os.Getenv("WTEMP_" + suffix); value != "" {
		return value, true
	}
	return "", false
}

func warnDeprecated(suffix string, warn func(format string, a ...any), legacyUsed bool) {
	if !legacyUsed || warn == nil {
		return
	}
	warn("[yellow]주의:[/yellow] WTEMP_%s 환경변수는 deprecated입니다. WGEN_%s를 사용하세요.", suffix, suffix)
}
