package generator

import (
	"strings"
)

// OptionSupport 템플릿이 실제로 반영하는 생성 옵션 목록.
type OptionSupport struct {
	SQLite      bool `json:"sqlite"`
	GRPC        bool `json:"grpc"`
	License     bool `json:"license"`
	CI          bool `json:"ci"`
	LLM         bool `json:"llm"`
	Wcppcli     bool `json:"wcppcli"`
	CPPStandard bool `json:"cpp_standard"`
	PkgManager  bool `json:"pkg_manager"`
}

// optionSupportByTemplate 템플릿 ID별 옵션 지원 메타데이터.
// 카탈로그에 템플릿을 추가하면 여기에도 반드시 항목을 추가해야 한다(계약 테스트로 강제).
var optionSupportByTemplate = map[string]OptionSupport{
	"go/minimal":      {SQLite: true},
	"go/full":         {SQLite: true},
	"go/gin":          {SQLite: true},
	"go/fiber":        {SQLite: true},
	"go/echo":         {SQLite: true},
	"go/fyne":         {},
	"go/library":      {},
	"py/cli":          {SQLite: true, GRPC: true},
	"py/gui":          {SQLite: true, GRPC: true},
	"py/server":       {SQLite: true, GRPC: true},
	"cpp/cli":         {License: true, CI: true, LLM: true, Wcppcli: true, CPPStandard: true, PkgManager: true},
	"cpp/gui-qt":      {License: true, CI: true, LLM: true, Wcppcli: true, CPPStandard: true, PkgManager: true},
	"cpp/gui-sdl2":    {License: true, CI: true, LLM: true, Wcppcli: true, CPPStandard: true, PkgManager: true},
	"cpp/gui-imgui":   {License: true, CI: true, LLM: true, Wcppcli: true, CPPStandard: true, PkgManager: true},
	"cpp/gui-package": {License: true, CI: true, LLM: true, Wcppcli: true, CPPStandard: true, PkgManager: true},
	"cpp/gui-minimal": {License: true, CI: true, LLM: true, Wcppcli: true, CPPStandard: true, PkgManager: true},
	"cpp/library":     {License: true, CI: true, Wcppcli: true, CPPStandard: true, PkgManager: true},
	"rs/cli":          {License: true, CI: true},
	"rs/library":      {License: true, CI: true},
}

// SupportedOptions 템플릿 ID가 반영하는 옵션을 반환한다.
func SupportedOptions(tmplID string) OptionSupport {
	return optionSupportByTemplate[tmplID]
}

// ResolveTemplate 언어와 템플릿 식별자를 정규화한다.
// 템플릿은 "<lang>/<name>" ID 또는 카탈로그에서 유일하게 일치하는 이름을 받는다.
func ResolveTemplate(lang, template string) (TemplateMeta, error) {
	template = strings.TrimSpace(template)
	if lang != "" && !knownLang(lang) {
		return TemplateMeta{}, NewUsageError(
			"알 수 없는 언어: %s (사용 가능: %s)", lang, strings.Join(Languages(), ", "),
		)
	}
	if idLang, idName := splitTemplateID(template); idLang != "" {
		if lang != "" && lang != idLang {
			return TemplateMeta{}, NewUsageError("--lang(%s)과 템플릿 ID의 언어(%s)가 다릅니다", lang, idLang)
		}
		return lookupTemplate(idLang, idName)
	}
	if template == "" {
		if lang == "" {
			lang = LangGo
		}
		return lookupTemplate(lang, defaultTemplates[lang])
	}
	if lang != "" {
		return lookupTemplate(lang, template)
	}

	var matches []TemplateMeta
	for _, meta := range templateCatalog {
		if meta.Name == template {
			matches = append(matches, meta)
		}
	}
	switch len(matches) {
	case 1:
		return matches[0], nil
	case 0:
		return TemplateMeta{}, NewUsageError(
			"알 수 없는 템플릿: %s (사용 가능: %s)", template, TemplateNamesCSV(),
		)
	default:
		ids := make([]string, 0, len(matches))
		for _, meta := range matches {
			ids = append(ids, meta.ID())
		}
		return TemplateMeta{}, NewUsageError(
			"모호한 템플릿 이름: %s (사용 가능: %s)", template, strings.Join(ids, ", "),
		)
	}
}

func knownLang(lang string) bool {
	for _, candidate := range Languages() {
		if candidate == lang {
			return true
		}
	}
	return false
}

func lookupTemplate(lang, name string) (TemplateMeta, error) {
	if meta, ok := templateMeta(lang, name); ok {
		return meta, nil
	}
	return TemplateMeta{}, NewUsageError(
		"알 수 없는 템플릿: %s (사용 가능: %s)",
		strings.TrimPrefix(lang+"/"+name, "/"), TemplateNamesCSV(),
	)
}
