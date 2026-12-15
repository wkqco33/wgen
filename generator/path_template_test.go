package generator

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestPlanFiles_RendersPathTemplates 파일·디렉토리 이름에 템플릿 변수를 쓸 수 있어야 한다
// (예: Python 패키지 디렉토리 src/{{.PackageName}}/).
func TestPlanFiles_RendersPathTemplates(t *testing.T) {
	data := TemplateData{ProjectName: "my-app", PackageName: "my_app", ModuleName: "my-app"}
	files, err := planFiles(LangGo, "minimal", data)
	if err != nil {
		t.Fatalf("planFiles failed: %v", err)
	}
	if len(files) == 0 {
		t.Fatal("expected planned files")
	}

	rel, err := renderPathTemplate("src/{{.PackageName}}/__init__.py", data)
	if err != nil {
		t.Fatalf("renderPathTemplate failed: %v", err)
	}
	if rel != "src/my_app/__init__.py" {
		t.Fatalf("unexpected rendered path %q", rel)
	}
}

// TestRenderPathTemplate_Funcs 경로 템플릿에서도 FuncMap 함수를 쓸 수 있다.
func TestRenderPathTemplate_Funcs(t *testing.T) {
	data := TemplateData{ProjectName: "my-app", PackageName: "my_app"}
	rel, err := renderPathTemplate("src/{{pkgname .ProjectName}}/{{pascal .ProjectName}}.cs", data)
	if err != nil {
		t.Fatalf("renderPathTemplate failed: %v", err)
	}
	if rel != "src/my_app/MyApp.cs" {
		t.Fatalf("unexpected rendered path %q", rel)
	}
}

// TestPlanFiles_SkipsUnderscoreFiles 밑줄로 시작하는 자리표시자는 생성 대상에서 빠진다.
func TestPlanFiles_SkipsUnderscoreFiles(t *testing.T) {
	for _, lang := range Languages() {
		metas := TemplatesForLang(lang)
		if len(metas) == 0 {
			t.Fatalf("no templates for lang %q", lang)
		}
		data := TemplateData{ProjectName: "app", PackageName: "app", ModuleName: "app"}
		files, err := planFiles(lang, metas[0].Name, data)
		if err != nil {
			t.Fatalf("planFiles(%s) failed: %v", lang, err)
		}
		for _, f := range files {
			base := filepath.Base(f.src)
			if strings.HasPrefix(base, "_") {
				t.Errorf("underscore file leaked into plan: %s", f.src)
			}
		}
	}
}
