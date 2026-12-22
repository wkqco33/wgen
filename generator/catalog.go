package generator

import "strings"

type TemplateMeta struct {
	Lang string
	Name string
	Desc string
}

// ID 언어를 포함한 정규화 템플릿 식별자 (예: go/full)
func (m TemplateMeta) ID() string { return m.Lang + "/" + m.Name }

var templateCatalog = []TemplateMeta{
	{Lang: LangGo, Name: "minimal", Desc: "루트 커맨드만 있는 최소 구조"},
	{Lang: LangGo, Name: "full", Desc: "서브커맨드 + wcli 설정이 포함된 전체 구조"},
	{Lang: LangGo, Name: "gin", Desc: "CLI + Gin 웹서버 (REST API 스켈레톤)"},
	{Lang: LangGo, Name: "fiber", Desc: "CLI + Fiber 웹서버 (REST API 스켈레톤)"},
	{Lang: LangGo, Name: "echo", Desc: "CLI + Echo 웹서버 (REST API 스켈레톤)"},
	{Lang: LangGo, Name: "fyne", Desc: "CLI + Fyne GUI 앱"},
	{Lang: LangGo, Name: "library", Desc: "Go 라이브러리 스켈레톤"},
	{Lang: LangPy, Name: "cli", Desc: "Python CLI (wpycli + wpyconf + wpylog)"},
	{Lang: LangPy, Name: "gui", Desc: "Python GUI (PySide6 + wpyconf + wpylog)"},
	{Lang: LangPy, Name: "server", Desc: "Python API 서버 (FastAPI + wpyconf + wpylog)"},
	{Lang: LangCPP, Name: "cli", Desc: "C++ CLI (wcppcli + CMakePresets)"},
	{Lang: LangCPP, Name: "gui-qt", Desc: "C++ Qt GUI"},
	{Lang: LangCPP, Name: "gui-sdl2", Desc: "C++ SDL2 GUI"},
	{Lang: LangCPP, Name: "gui-imgui", Desc: "C++ Dear ImGui GUI"},
	{Lang: LangCPP, Name: "gui-package", Desc: "C++ GUI 패키지 모드"},
	{Lang: LangCPP, Name: "gui-minimal", Desc: "C++ 최소 GUI 스캐폴드"},
	{Lang: LangCPP, Name: "library", Desc: "C++ 라이브러리 (static/shared/header-only)"},
	{Lang: LangRust, Name: "cli", Desc: "Rust CLI (wrcli)"},
	{Lang: LangRust, Name: "library", Desc: "Rust 라이브러리"},
}

var templateCatalogByID = map[string]TemplateMeta{}

// defaultTemplates 언어별 기본 템플릿 이름
var defaultTemplates = map[string]string{
	LangGo:   "full",
	LangPy:   "cli",
	LangCPP:  "cli",
	LangRust: "cli",
}

func init() {
	for _, meta := range templateCatalog {
		templateCatalogByID[meta.ID()] = meta
	}
}

// SQLiteSupported 템플릿이 --sqlite 옵션을 지원하는지 여부를 반환한다.
// 인자는 정규화된 템플릿 ID(예: go/full) 또는 유일한 템플릿 이름이다.
func SQLiteSupported(template string) bool {
	meta, err := ResolveTemplate("", template)
	if err != nil {
		return false
	}
	return SupportedOptions(meta.ID()).SQLite
}

// GRPCSupported 템플릿이 --grpc 옵션을 지원하는지 여부를 반환한다
func GRPCSupported(template string) bool {
	meta, err := ResolveTemplate("", template)
	if err != nil {
		return false
	}
	return SupportedOptions(meta.ID()).GRPC
}

// Languages 지원 언어 목록
func Languages() []string { return []string{LangGo, LangPy, LangCPP, LangRust} }

func Templates() []TemplateMeta {
	out := make([]TemplateMeta, 0, len(templateCatalog))
	out = append(out, templateCatalog...)
	return out
}

// TemplatesForLang 지정한 언어의 템플릿 메타데이터 목록을 반환한다
func TemplatesForLang(lang string) []TemplateMeta {
	out := make([]TemplateMeta, 0, len(templateCatalog))
	for _, meta := range templateCatalog {
		if meta.Lang == lang {
			out = append(out, meta)
		}
	}
	return out
}

// TemplateNamesCSV 템플릿 ID 목록을 쉼표 문자열로 반환한다
func TemplateNamesCSV() string {
	names := make([]string, 0, len(templateCatalog))
	for _, meta := range templateCatalog {
		names = append(names, meta.ID())
	}
	return strings.Join(names, ", ")
}

func templateMeta(lang, name string) (TemplateMeta, bool) {
	meta, ok := templateCatalogByID[lang+"/"+name]
	return meta, ok
}
