package generator

import (
	"strings"
	"testing"
)

func TestResolveTemplate_IDAndBareNames(t *testing.T) {
	tests := []struct {
		name     string
		lang     string
		template string
		wantID   string
		wantErr  string
	}{
		{name: "go default", wantID: "go/full"},
		{name: "py default", lang: "py", wantID: "py/cli"},
		{name: "explicit ID", template: "py/server", wantID: "py/server"},
		{name: "lang and ID", lang: "cpp", template: "rs/cli", wantErr: "다릅니다"},
		{name: "unique bare name", template: "server", wantID: "py/server"},
		{name: "lang with bare name", lang: "cpp", template: "gui-qt", wantID: "cpp/gui-qt"},
		{name: "ambiguous cli", template: "cli", wantErr: "모호"},
		{name: "ambiguous library", template: "library", wantErr: "모호"},
		{name: "unknown template", template: "go/unknown", wantErr: "알 수 없는"},
		{name: "unknown lang", lang: "ruby", wantErr: "알 수 없는"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			meta, err := ResolveTemplate(tc.lang, tc.template)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if meta.ID() != tc.wantID {
				t.Fatalf("expected template ID %q, got %q", tc.wantID, meta.ID())
			}
		})
	}
}

func TestOptionSupport_CoversCatalog(t *testing.T) {
	metas := Templates()
	if len(optionSupportByTemplate) != len(metas) {
		t.Fatalf("option support entries = %d, templates = %d", len(optionSupportByTemplate), len(metas))
	}
	for _, meta := range metas {
		if _, ok := optionSupportByTemplate[meta.ID()]; !ok {
			t.Errorf("template %q has no option support entry", meta.ID())
		}
	}
}

func TestSupportedOptions_PerTemplate(t *testing.T) {
	tests := []struct {
		id   string
		want OptionSupport
	}{
		{id: "go/full", want: OptionSupport{SQLite: true}},
		{id: "go/library", want: OptionSupport{}},
		{id: "py/server", want: OptionSupport{SQLite: true, GRPC: true}},
		{id: "cpp/cli", want: OptionSupport{License: true, CI: true, LLM: true, Wcppcli: true, CPPStandard: true, PkgManager: true}},
		{id: "cpp/library", want: OptionSupport{License: true, CI: true, Wcppcli: true, CPPStandard: true, PkgManager: true}},
		{id: "rs/library", want: OptionSupport{License: true, CI: true}},
	}
	for _, tc := range tests {
		t.Run(tc.id, func(t *testing.T) {
			if got := SupportedOptions(tc.id); got != tc.want {
				t.Fatalf("SupportedOptions(%q) = %+v, want %+v", tc.id, got, tc.want)
			}
		})
	}
}
