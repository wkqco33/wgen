package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	llm "github.com/wkqco33/LLM_client_go"
	"github.com/wkqco33/wgen/generator"
)

type CompletionClient interface {
	Complete(context.Context, llm.ChatRequest) (*llm.ChatResponse, error)
}

type Planner struct {
	client CompletionClient
	model  string
}

// Overrides explicit CLI values applied before validating the model response.
type Overrides struct {
	ProjectName string
	ModuleName  string
	Lang        string
	SQLite      bool
	GRPC        bool
}

func NewPlanner(client CompletionClient, model string) *Planner {
	return &Planner{client: client, model: model}
}

func (p *Planner) Plan(ctx context.Context, request string) (Plan, error) {
	return p.plan(ctx, request, Overrides{})
}

// PlanWithOverrides applies explicit CLI values before validating the model
// response. This allows callers to supply values that the model could not infer.
func (p *Planner) PlanWithOverrides(ctx context.Context, request string, overrides Overrides) (Plan, error) {
	return p.plan(ctx, request, overrides)
}

func (p *Planner) plan(ctx context.Context, request string, overrides Overrides) (Plan, error) {
	if strings.TrimSpace(request) == "" {
		return Plan{}, planErrorf("AI 요청이 비어 있습니다")
	}
	response, err := p.client.Complete(ctx, llm.ChatRequest{
		Model: p.model,
		Messages: []llm.Message{
			{Role: llm.RoleSystem, Content: systemPrompt()},
			{Role: llm.RoleUser, Content: request},
		},
		Temperature: floatPtr(0),
		ResponseFormat: &llm.ResponseFormat{
			Type: "json_schema",
			JSONSchema: &llm.JSONSchemaDef{
				Name:        "wgen_generation_plan",
				Description: "wgen project generation plan",
				Strict:      true,
				Schema:      planSchema(),
			},
		},
	})
	if err != nil {
		return Plan{}, fmt.Errorf("AI 요청 실패: %w", err)
	}
	if response == nil || len(response.Choices) == 0 {
		return Plan{}, fmt.Errorf("AI 응답에 선택 결과가 없습니다")
	}
	var plan Plan
	content := normalizeJSONContent(response.Choices[0].Message.Content)
	if err := json.Unmarshal([]byte(content), &plan); err != nil {
		return Plan{}, &PlanError{Err: fmt.Errorf("AI 계획 JSON 파싱 실패: %w", err)}
	}
	if overrides.ProjectName != "" {
		plan.ProjectName = overrides.ProjectName
	}
	if overrides.ModuleName != "" {
		plan.ModuleName = overrides.ModuleName
	}
	if overrides.Lang != "" {
		plan.Lang = overrides.Lang
	}
	if overrides.SQLite {
		plan.SQLite = true
	}
	if overrides.GRPC {
		plan.GRPC = true
	}
	normalized, err := NormalizePlan(plan)
	if err != nil {
		return Plan{}, &PlanError{Err: fmt.Errorf("AI 계획 검증 실패: %w", err)}
	}
	plan = normalized
	// Match `wgen new`: when the caller supplies only a project name,
	// the project name is also the default Go module path.
	if plan.Lang == generator.LangGo && plan.ModuleName == "" && plan.ProjectName != "" {
		plan.ModuleName = plan.ProjectName
	}
	if err := ValidatePlan(plan); err != nil {
		return Plan{}, &PlanError{Err: fmt.Errorf("AI 계획 검증 실패: %w", err)}
	}
	return plan, nil
}

func systemPrompt() string {
	var b strings.Builder
	b.WriteString("당신은 wgen 프로젝트 템플릿 계획기입니다.\n")
	b.WriteString("사용자 요청을 기존 템플릿과 옵션으로 변환하고 JSON만 반환하세요.\n")
	b.WriteString("파일 내용, 셸 명령, 임의 의존성은 생성하지 마세요.\n")
	b.WriteString("template에는 아래 템플릿 ID(<lang>/<name>) 중 하나를, lang에는 해당 언어를 쓰세요.\n")
	b.WriteString("module_name은 go 템플릿에서만 필요하며 다른 언어에서는 빈 문자열로 두세요.\n\n")
	b.WriteString("사용 가능한 템플릿:\n")
	for _, meta := range generator.Templates() {
		fmt.Fprintf(&b, "- %s: %s (지원 옵션: %s)\n", meta.ID(), meta.Desc, supportedOptionNames(meta.ID()))
	}
	return b.String()
}

func supportedOptionNames(tmplID string) string {
	support := generator.SupportedOptions(tmplID)
	names := make([]string, 0, 8)
	for _, entry := range []struct {
		name string
		on   bool
	}{
		{"sqlite", support.SQLite},
		{"grpc", support.GRPC},
		{"license", support.License},
		{"ci", support.CI},
		{"llm", support.LLM},
		{"wcppcli", support.Wcppcli},
		{"cpp-standard", support.CPPStandard},
		{"pkg-manager", support.PkgManager},
	} {
		if entry.on {
			names = append(names, entry.name)
		}
	}
	if len(names) == 0 {
		return "없음"
	}
	return strings.Join(names, ", ")
}

func planSchema() map[string]any {
	props := map[string]any{
		"project_name": map[string]any{"type": "string"},
		"module_name": map[string]any{
			"type":        "string",
			"description": "Go module path; required for go templates and empty for other languages",
		},
		"lang": map[string]any{"type": "string", "enum": generator.Languages()},
		"template": map[string]any{
			"type":        "string",
			"enum":        templateIDs(),
			"description": "Template ID in <lang>/<name> form",
		},
		"sqlite":       map[string]any{"type": "boolean"},
		"grpc":         map[string]any{"type": "boolean"},
		"description":  map[string]any{"type": "string"},
		"package_name": map[string]any{"type": "string", "description": "Python package name"},
		"license":      map[string]any{"type": "string", "description": "mit, apache-2.0, or empty"},
		"ci":           map[string]any{"type": "boolean"},
		"cpp_standard": map[string]any{"type": "string", "description": "17, 20, 23, or empty"},
		"pkg_manager":  map[string]any{"type": "string", "description": "vcpkg, conan, none, or empty"},
		"summary":      map[string]any{"type": "string"},
	}
	required := []string{
		"project_name", "module_name", "lang", "template", "sqlite", "grpc",
		"description", "package_name", "license", "ci", "cpp_standard",
		"pkg_manager", "summary",
	}
	return map[string]any{
		"type":                 "object",
		"properties":           props,
		"required":             required,
		"additionalProperties": false,
	}
}

func templateIDs() []string {
	metas := generator.Templates()
	ids := make([]string, 0, len(metas))
	for _, meta := range metas {
		ids = append(ids, meta.ID())
	}
	return ids
}

func floatPtr(v float64) *float64 { return &v }

// normalizeJSONContent accepts the JSON-only response requested by the prompt,
// while tolerating common model formatting such as ```json fences or a short
// explanatory sentence around the object.
func normalizeJSONContent(content string) string {
	content = strings.TrimSpace(content)
	if strings.HasPrefix(content, "```") {
		if newline := strings.IndexByte(content, '\n'); newline >= 0 {
			content = content[newline+1:]
		}
		content = strings.TrimSpace(content)
		content = strings.TrimSuffix(content, "```")
		content = strings.TrimSpace(content)
	}
	start := strings.IndexByte(content, '{')
	end := strings.LastIndexByte(content, '}')
	if start >= 0 && end > start {
		return content[start : end+1]
	}
	return content
}
