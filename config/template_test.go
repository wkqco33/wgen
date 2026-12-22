package config

import (
	"strings"
	"testing"
)

func TestValidate_DefaultTemplateAcceptsIDs(t *testing.T) {
	valid := []string{"full", "go/full", "py/server", "server", "cpp/cli", "rs/library"}
	for _, value := range valid {
		t.Run(value, func(t *testing.T) {
			cfg := Defaults()
			cfg.Generation.DefaultTemplate = value
			if err := Validate(cfg); err != nil {
				t.Fatalf("expected %q to validate, got %v", value, err)
			}
		})
	}
	invalid := []struct {
		value string
		want  string
	}{
		{value: "unknown", want: "알 수 없는"},
		{value: "cli", want: "모호"},
		{value: "py/unknown", want: "알 수 없는"},
	}
	for _, tc := range invalid {
		t.Run(tc.value, func(t *testing.T) {
			cfg := Defaults()
			cfg.Generation.DefaultTemplate = tc.value
			err := Validate(cfg)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected error containing %q, got %v", tc.want, err)
			}
		})
	}
}

func TestSet_DefaultTemplateAcceptsTemplateID(t *testing.T) {
	cfg := Defaults()
	if err := Set(&cfg, "generation.default_template", "py/server"); err != nil {
		t.Fatalf("Set failed: %v", err)
	}
	if cfg.Generation.DefaultTemplate != "py/server" {
		t.Fatalf("unexpected default_template %q", cfg.Generation.DefaultTemplate)
	}
	if err := Set(&cfg, "generation.default_template", "cli"); err == nil {
		t.Fatal("expected ambiguous bare template name to fail")
	}
}
