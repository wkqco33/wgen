package generator

import (
	"strings"
	"testing"
)

// TestTemplatesForLang 언어별 템플릿 목록은 해당 언어만 포함해야 한다.
func TestTemplatesForLang(t *testing.T) {
	for _, lang := range Languages() {
		metas := TemplatesForLang(lang)
		if len(metas) == 0 {
			t.Fatalf("expected templates for lang %q", lang)
		}
		for _, meta := range metas {
			if meta.Lang != lang {
				t.Errorf("TemplatesForLang(%q) returned %q", lang, meta.ID())
			}
		}
	}
	if got := TemplatesForLang("ruby"); len(got) != 0 {
		t.Errorf("expected no templates for unknown lang, got %v", got)
	}
}

// TestSQLiteAndGRPCSupported 옵션 지원 조회는 한정된 템플릿 ID와 짧은 이름 모두를 처리한다.
func TestSQLiteAndGRPCSupported(t *testing.T) {
	if !SQLiteSupported("minimal") || !SQLiteSupported("go/minimal") {
		t.Error("expected go/minimal to support sqlite")
	}
	if SQLiteSupported("go/fyne") || SQLiteSupported("rs/cli") {
		t.Error("fyne and rs/cli must not support sqlite")
	}
	for _, id := range []string{"py/cli", "py/gui", "py/server"} {
		if !SQLiteSupported(id) {
			t.Errorf("expected %s to support sqlite", id)
		}
		if !GRPCSupported(id) {
			t.Errorf("expected %s to support grpc", id)
		}
	}
	if GRPCSupported("go/full") || SQLiteSupported("cpp/cli") {
		t.Error("unexpected option support")
	}
}

// TestTemplateFuncs 템플릿 함수가 이름 변환을 일관되게 수행한다.
func TestTemplateFuncs(t *testing.T) {
	pascal, _ := funcMap["pascal"].(func(string) string)
	camel, _ := funcMap["camel"].(func(string) string)
	kebab, _ := funcMap["kebab"].(func(string) string)
	upper, _ := funcMap["upper"].(func(string) string)
	lower, _ := funcMap["lower"].(func(string) string)
	pkgname, _ := funcMap["pkgname"].(func(string) string)

	cases := []struct {
		name                     string
		in                       string
		wantPascal, wantCamel    string
		wantKebab, wantUpper, lw string
		wantPkg                  string
	}{
		{name: "kebab", in: "my-app", wantPascal: "MyApp", wantCamel: "myApp", wantKebab: "my-app", wantUpper: "MY-APP", lw: "my-app", wantPkg: "my_app"},
		{name: "snake", in: "my_app", wantPascal: "MyApp", wantCamel: "myApp", wantKebab: "my-app", wantUpper: "MY_APP", lw: "my_app", wantPkg: "my_app"},
		{name: "dotted", in: "app.v2", wantPascal: "AppV2", wantCamel: "appV2", wantKebab: "app.v2", wantUpper: "APP.V2", lw: "app.v2", wantPkg: "app.v2"},
		{name: "single", in: "app", wantPascal: "App", wantCamel: "app", wantKebab: "app", wantUpper: "APP", lw: "app", wantPkg: "app"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := pascal(tc.in); got != tc.wantPascal {
				t.Errorf("pascal(%q)=%q want %q", tc.in, got, tc.wantPascal)
			}
			if got := camel(tc.in); got != tc.wantCamel {
				t.Errorf("camel(%q)=%q want %q", tc.in, got, tc.wantCamel)
			}
			if got := kebab(tc.in); got != tc.wantKebab {
				t.Errorf("kebab(%q)=%q want %q", tc.in, got, tc.wantKebab)
			}
			if got := upper(tc.in); got != tc.wantUpper {
				t.Errorf("upper(%q)=%q want %q", tc.in, got, tc.wantUpper)
			}
			if got := lower(tc.in); got != tc.lw {
				t.Errorf("lower(%q)=%q want %q", tc.in, got, tc.lw)
			}
			if got := pkgname(tc.in); got != tc.wantPkg {
				t.Errorf("pkgname(%q)=%q want %q", tc.in, got, tc.wantPkg)
			}
		})
	}
	if got := pascal(""); got != "" {
		t.Errorf("pascal(\"\")=%q want empty", got)
	}
	if got := camel(""); got != "" {
		t.Errorf("camel(\"\")=%q want empty", got)
	}
}

// TestNormalizeTemplateID 언어·템플릿 조합 검증을 확인한다.
func TestNormalizeTemplateID(t *testing.T) {
	tests := []struct {
		name     string
		opts     Options
		wantLang string
		wantTmpl string
		wantErr  bool
	}{
		{name: "default-go", opts: Options{}, wantLang: LangGo, wantTmpl: "full"},
		{name: "qualified", opts: Options{Template: "py/server"}, wantLang: LangPy, wantTmpl: "server"},
		{name: "lang-only", opts: Options{Lang: LangCPP}, wantLang: LangCPP, wantTmpl: "cli"},
		{name: "lang+name", opts: Options{Lang: LangRust, Template: "library"}, wantLang: LangRust, wantTmpl: "library"},
		{name: "lang-mismatch", opts: Options{Lang: LangPy, Template: "go/full"}, wantErr: true},
		{name: "unknown-lang", opts: Options{Lang: "ruby"}, wantErr: true},
		{name: "unknown-template", opts: Options{Lang: LangCPP, Template: "nope"}, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			lang, tmpl, err := normalizeTemplateID(tc.opts)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %s/%s", lang, tmpl)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if lang != tc.wantLang || tmpl != tc.wantTmpl {
				t.Errorf("got %s/%s want %s/%s", lang, tmpl, tc.wantLang, tc.wantTmpl)
			}
		})
	}
}

// TestResolve_PackageName Python 패키지 이름은 지정하거나 프로젝트 이름에서 파생한다.
func TestResolve_PackageName(t *testing.T) {
	resolved, err := Resolve("my-app", Options{Lang: LangPy, Template: "server"})
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	if resolved.PackageName != "my_app" {
		t.Errorf("PackageName=%q want my_app", resolved.PackageName)
	}
	resolved, err = Resolve("my-app", Options{Lang: LangPy, PackageName: "custom_pkg"})
	if err != nil {
		t.Fatalf("Resolve with package failed: %v", err)
	}
	if resolved.PackageName != "custom_pkg" {
		t.Errorf("PackageName=%q want custom_pkg", resolved.PackageName)
	}
	if _, err := Resolve("my-app", Options{Lang: LangPy, PackageName: "bad pkg"}); err == nil {
		t.Error("expected error for invalid package name")
	}
	if _, err := Resolve("bad/name", Options{Lang: LangCPP, Template: "cli"}); err == nil {
		t.Error("expected error for invalid project name")
	}
}

// TestBuildTemplateData_Defaults 기본값(설명·표준·패키지 매니저)이 채워진다.
func TestBuildTemplateData_Defaults(t *testing.T) {
	resolved, err := Resolve("demo", Options{Lang: LangCPP, Template: "cli"})
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	data := buildTemplateData("demo", Options{Lang: LangCPP, Template: "cli"}, resolved)
	if data.Description != "demo 프로젝트" {
		t.Errorf("Description=%q", data.Description)
	}
	if data.CPPStandard != "20" || data.PkgManager != "vcpkg" {
		t.Errorf("unexpected defaults: standard=%q pkg=%q", data.CPPStandard, data.PkgManager)
	}
	if data.Year == 0 || data.Lang != LangCPP || data.Template != "cli" {
		t.Errorf("unexpected data: %+v", data)
	}
}

// TestRenderPathTemplate_Error 잘못된 경로 템플릿은 오류로 드러난다.
func TestRenderPathTemplate_Error(t *testing.T) {
	if _, err := renderPathTemplate("src/{{.Missing", TemplateData{}); err == nil {
		t.Fatal("expected parse error")
	}
}

// TestIsEmptyRendered 비템플릿 파일은 내용이 비어도 생성 대상으로 유지한다.
func TestIsEmptyRendered(t *testing.T) {
	if isEmptyRendered("py/_common/a.py", nil) {
		t.Error("non-template file must not be skipped")
	}
	if !isEmptyRendered("py/_common/a.py.tmpl", []byte("  \n")) {
		t.Error("empty rendered template must be skipped")
	}
	if isEmptyRendered("a.tmpl", []byte("x")) {
		t.Error("non-empty template must not be skipped")
	}
}

// TestTemplateNamesCSV_ContainsLanguagePrefixes 목록 문자열은 언어 접두사를 포함한다.
func TestTemplateNamesCSV_ContainsLanguagePrefixes(t *testing.T) {
	csv := TemplateNamesCSV()
	for _, want := range []string{"go/full", "py/server", "cpp/cli", "rs/cli"} {
		if !strings.Contains(csv, want) {
			t.Errorf("expected %q in %q", want, csv)
		}
	}
}
