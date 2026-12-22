package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/wkqco33/wgen/generator"
)

// TestListCmd_LangFilter --lang 필터는 해당 언어만 남기고 잘못된 언어는 거부한다.
func TestListCmd_LangFilter(t *testing.T) {
	te := newTestEnv(t)
	if err := te.run(t, listSub, "list", "--lang", "py", "--format", "json"); err != nil {
		t.Fatalf("list --lang py 실패: %v", err)
	}

	var got templateList
	if err := json.Unmarshal(te.Stdout.Bytes(), &got); err != nil {
		t.Fatalf("expected valid JSON: %v", err)
	}
	if len(got.Templates) != len(generator.TemplatesForLang("py")) {
		t.Fatalf("expected %d py templates, got %d", len(generator.TemplatesForLang("py")), len(got.Templates))
	}
	for _, info := range got.Templates {
		if info.Lang != "py" {
			t.Errorf("unexpected lang %q in filtered list", info.Lang)
		}
		if !info.SQLite || !info.GRPC {
			t.Errorf("py templates must report sqlite/grpc support: %+v", info)
		}
	}

	te = newTestEnv(t)
	err := te.run(t, listSub, "list", "--lang", "ruby")
	if err == nil {
		t.Fatal("expected usage error for unknown lang")
	}
}

// TestPostGenerateHints 언어·템플릿별로 다음 명령을 안내한다.
func TestPostGenerateHints(t *testing.T) {
	tests := []struct {
		lang, template string
		want           string
	}{
		{lang: generator.LangGo, template: "full", want: "go build ."},
		{lang: generator.LangPy, template: "server", want: "uv sync"},
		{lang: generator.LangCPP, template: "cli", want: "cmake --preset debug"},
		{lang: generator.LangRust, template: "cli", want: "wrcli"},
		{lang: generator.LangRust, template: "library", want: "cargo test"},
	}
	for _, tc := range tests {
		t.Run(tc.lang+"/"+tc.template, func(t *testing.T) {
			hints := postGenerateHints(generator.Resolved{Lang: tc.lang, Template: tc.template, TargetPath: "demo"})
			joined := strings.Join(hints, "\n")
			if !strings.Contains(joined, "cd demo") {
				t.Errorf("expected cd hint, got %q", joined)
			}
			if !strings.Contains(joined, tc.want) {
				t.Errorf("expected %q in hints, got %q", tc.want, joined)
			}
			if tc.lang == generator.LangRust && tc.template == "library" && strings.Contains(joined, "wrcli") {
				t.Errorf("library template must not advertise wrcli, got %q", joined)
			}
		})
	}
}

// TestNewCmd_LangOptionDryRun --lang 옵션이 dry-run 결과와 안내에 반영된다.
func TestNewCmd_LangOptionDryRun(t *testing.T) {
	te := newTestEnv(t)
	chdirTemp(t)
	err := te.run(t, NewCmd, "new", "demo", "--lang", "py", "-t", "server", "--format", "json", "--dry-run")
	if err != nil {
		t.Fatalf("new --lang py --dry-run 실패: %v", err)
	}

	var got dryRunResult
	if err := json.Unmarshal(te.Stdout.Bytes(), &got); err != nil {
		t.Fatalf("expected valid JSON: %v", err)
	}
	if got.Lang != "py" || got.Template != "server" {
		t.Errorf("unexpected dry-run result: %+v", got)
	}
	if len(got.Files) == 0 {
		t.Fatal("expected planned files")
	}
}

// TestNewCmd_LangTemplateConflict --lang과 템플릿 ID 언어가 다르면 사용법 오류다.
func TestNewCmd_LangTemplateConflict(t *testing.T) {
	te := newTestEnv(t)
	chdirTemp(t)
	err := te.run(t, NewCmd, "new", "demo", "--lang", "py", "-t", "go/full", "--dry-run")
	if err == nil {
		t.Fatal("expected usage error for lang/template mismatch")
	}
}
