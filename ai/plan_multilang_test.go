package ai

import (
	"context"
	"strings"
	"testing"

	llm "github.com/wkqco33/LLM_client_go"
	"github.com/wkqco33/wgen/generator"
)

func TestPlanSchema_EnumeratesTemplateIDs(t *testing.T) {
	schema := planSchema()
	props, ok := schema["properties"].(map[string]any)
	if !ok {
		t.Fatal("schema properties missing")
	}

	templateProp, ok := props["template"].(map[string]any)
	if !ok {
		t.Fatal("schema template property missing")
	}
	enum, ok := templateProp["enum"].([]string)
	if !ok {
		t.Fatal("template enum must be []string")
	}

	metas := generator.Templates()
	if len(enum) != len(metas) {
		t.Fatalf("expected %d template IDs, got %d: %v", len(metas), len(enum), enum)
	}
	seen := map[string]bool{}
	for _, id := range enum {
		if seen[id] {
			t.Fatalf("duplicate template ID in schema enum: %q", id)
		}
		seen[id] = true
	}
	for _, meta := range metas {
		if !seen[meta.ID()] {
			t.Errorf("schema enum missing template ID %q", meta.ID())
		}
	}

	langProp, ok := props["lang"].(map[string]any)
	if !ok {
		t.Fatal("schema lang property missing")
	}
	langEnum, ok := langProp["enum"].([]string)
	if !ok {
		t.Fatal("lang enum must be []string")
	}
	if strings.Join(langEnum, ",") != strings.Join(generator.Languages(), ",") {
		t.Fatalf("lang enum = %v, want %v", langEnum, generator.Languages())
	}

	for _, key := range []string{"project_name", "module_name", "template", "lang", "sqlite", "grpc", "description", "package_name", "license", "ci", "cpp_standard", "pkg_manager", "summary"} {
		if _, ok := props[key]; !ok {
			t.Errorf("schema property %q missing", key)
		}
	}
}

func TestSystemPrompt_CoversIntegratedTemplates(t *testing.T) {
	prompt := systemPrompt()
	if strings.Contains(prompt, "Go 프로젝트") {
		t.Fatalf("system prompt must not be Go-only: %s", prompt)
	}
	for _, meta := range generator.Templates() {
		if !strings.Contains(prompt, meta.ID()) {
			t.Errorf("system prompt missing template ID %q", meta.ID())
		}
	}
	for _, want := range []string{"sqlite", "grpc", "license"} {
		if !strings.Contains(prompt, want) {
			t.Errorf("system prompt missing supported option %q", want)
		}
	}
}

func TestNormalizePlan_ResolvesTemplateIDAndLang(t *testing.T) {
	tests := []struct {
		name         string
		plan         Plan
		wantLang     string
		wantTemplate string
		wantErr      string
	}{
		{
			name:         "unique bare go name",
			plan:         Plan{ProjectName: "demo", ModuleName: "github.com/me/demo", Template: "gin"},
			wantLang:     "go",
			wantTemplate: "go/gin",
		},
		{
			name:         "explicit py ID",
			plan:         Plan{ProjectName: "demo", Template: "py/server"},
			wantLang:     "py",
			wantTemplate: "py/server",
		},
		{
			name:         "bare unique py name",
			plan:         Plan{ProjectName: "demo", Template: "server"},
			wantLang:     "py",
			wantTemplate: "py/server",
		},
		{
			name:         "explicit lang with bare name",
			plan:         Plan{ProjectName: "demo", Lang: "rs", Template: "cli"},
			wantLang:     "rs",
			wantTemplate: "rs/cli",
		},
		{
			name:    "ambiguous bare name",
			plan:    Plan{ProjectName: "demo", Template: "cli"},
			wantErr: "모호",
		},
		{
			name:    "lang and ID mismatch",
			plan:    Plan{ProjectName: "demo", Lang: "cpp", Template: "py/cli"},
			wantErr: "다릅니다",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NormalizePlan(tc.plan)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Lang != tc.wantLang || got.Template != tc.wantTemplate {
				t.Fatalf("got lang=%q template=%q, want lang=%q template=%q", got.Lang, got.Template, tc.wantLang, tc.wantTemplate)
			}
		})
	}
}

func TestValidatePlan_MultilingualAndOptions(t *testing.T) {
	valid := []Plan{
		{ProjectName: "demo", Template: "py/server", SQLite: true, GRPC: true},
		{ProjectName: "demo", Template: "cpp/cli", License: "mit", CI: true, CPPStandard: "20", PkgManager: "vcpkg"},
		{ProjectName: "demo", Template: "rs/library"},
		{ProjectName: "demo", ModuleName: "github.com/me/demo", Template: "go/gin", SQLite: true},
	}
	for _, plan := range valid {
		if err := ValidatePlan(plan); err != nil {
			t.Errorf("expected plan %+v to validate, got %v", plan, err)
		}
	}

	invalid := []struct {
		plan Plan
		want string
	}{
		{plan: Plan{ProjectName: "demo", Template: "cli"}, want: "모호"},
		{plan: Plan{ProjectName: "demo", Template: "go/full"}, want: "모듈"},
		{plan: Plan{ProjectName: "demo", ModuleName: "demo", Template: "go/full", GRPC: true}, want: "--grpc"},
		{plan: Plan{ProjectName: "demo", Template: "py/server", License: "mit"}, want: "--license"},
		{plan: Plan{ProjectName: "demo", Template: "py/server", CI: true}, want: "--ci"},
		{plan: Plan{ProjectName: "demo", Template: "py/server", CPPStandard: "20"}, want: "--cpp-standard"},
		{plan: Plan{ProjectName: "demo", Template: "py/server", PkgManager: "vcpkg"}, want: "--pkg-manager"},
		{plan: Plan{ProjectName: "demo", Template: "rs/library", SQLite: true}, want: "--sqlite"},
		{plan: Plan{ProjectName: "", Template: "py/cli"}, want: "프로젝트 이름"},
	}
	for _, tc := range invalid {
		err := ValidatePlan(tc.plan)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("plan %+v: expected error containing %q, got %v", tc.plan, tc.want, err)
		}
	}
}

func TestPlanner_PythonPlanWithGRPC(t *testing.T) {
	content := `{"project_name":"todo-api","module_name":"","lang":"py","template":"py/server","sqlite":true,"grpc":true,"description":"TODO API","package_name":"todo_api","license":"","ci":false,"cpp_standard":"","pkg_manager":"","summary":"FastAPI"}`
	client := &fakeClient{response: &llm.ChatResponse{Choices: []llm.Choice{{Message: llm.Message{Content: content}}}}}
	plan, err := NewPlanner(client, "model").Plan(context.Background(), "FastAPI 서버")
	if err != nil {
		t.Fatalf("Plan failed: %v", err)
	}
	if plan.Lang != "py" || plan.Template != "py/server" {
		t.Fatalf("unexpected lang/template: %+v", plan)
	}
	if !plan.GRPC || !plan.SQLite || plan.PackageName != "todo_api" {
		t.Fatalf("unexpected options: %+v", plan)
	}
	if plan.ModuleName != "" {
		t.Fatalf("non-Go plan must not default module name, got %q", plan.ModuleName)
	}
}

func TestPlanner_GoPlanNormalizesTemplateAndDefaultsModule(t *testing.T) {
	content := `{"project_name":"todo-api","module_name":"","lang":"","template":"gin","sqlite":false,"summary":"Gin API"}`
	client := &fakeClient{response: &llm.ChatResponse{Choices: []llm.Choice{{Message: llm.Message{Content: content}}}}}
	plan, err := NewPlanner(client, "model").Plan(context.Background(), "Gin API")
	if err != nil {
		t.Fatalf("Plan failed: %v", err)
	}
	if plan.Lang != "go" || plan.Template != "go/gin" {
		t.Fatalf("expected normalized go/gin, got %+v", plan)
	}
	if plan.ModuleName != "todo-api" {
		t.Fatalf("expected module default todo-api, got %q", plan.ModuleName)
	}
}
