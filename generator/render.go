package generator

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"text/template"

	"github.com/wkqco33/wgen/templates"
)

var funcMap = template.FuncMap{
	"upper":   strings.ToUpper,
	"lower":   strings.ToLower,
	"pkgname": func(s string) string { return strings.ReplaceAll(s, "-", "_") },
	"pascal":  pascalCase,
	"camel":   camelCase,
	"kebab":   func(s string) string { return strings.ReplaceAll(s, "_", "-") },
}

// pascalCase kebab/snake 이름을 PascalCase로 바꾼다 (my-app → MyApp)
func pascalCase(s string) string {
	parts := strings.FieldsFunc(s, func(r rune) bool { return r == '-' || r == '_' || r == '.' })
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		b.WriteString(strings.ToUpper(p[:1]) + p[1:])
	}
	return b.String()
}

// camelCase kebab/snake 이름을 camelCase로 바꾼다 (my-app → myApp)
func camelCase(s string) string {
	p := pascalCase(s)
	if p == "" {
		return ""
	}
	return strings.ToLower(p[:1]) + p[1:]
}

var (
	renderTemplatesFunc = renderTemplates
)

var parsedTemplateCache sync.Map // map[string]*template.Template

func isEmptyRendered(srcPath string, content []byte) bool {
	if !strings.HasSuffix(srcPath, ".tmpl") {
		return false
	}
	return strings.TrimSpace(string(content)) == ""
}

func renderPathTemplate(path string, data TemplateData) (string, error) {
	if !strings.Contains(path, "{{") {
		return path, nil
	}
	tmpl, err := template.New("path").Funcs(funcMap).Parse(path)
	if err != nil {
		return "", fmt.Errorf("경로 템플릿 파싱 실패 (%s): %w", path, err)
	}
	var buf strings.Builder
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("경로 템플릿 실행 실패 (%s): %w", path, err)
	}
	return buf.String(), nil
}

func renderTemplates(destRoot, lang, tmplName string, data TemplateData) error {
	files, err := planFiles(lang, tmplName, data)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(destRoot, 0o755); err != nil {
		return fmt.Errorf("출력 디렉토리 생성 실패 (%s): %w", destRoot, err)
	}

	for _, f := range files {
		content, err := renderFileBytes(f.src, data)
		if err != nil {
			return err
		}
		if isEmptyRendered(f.src, content) {
			continue
		}
		destPath := filepath.Join(destRoot, filepath.FromSlash(f.rel))
		if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
			return fmt.Errorf("디렉토리 생성 실패 (%s): %w", filepath.Dir(destPath), err)
		}
		if err := os.WriteFile(destPath, content, 0o644); err != nil {
			return fmt.Errorf("파일 쓰기 실패 (%s): %w", destPath, err)
		}
	}
	return nil
}

func renderFile(srcPath, destPath string, data TemplateData) error {
	content, err := renderFileBytes(srcPath, data)
	if err != nil {
		return err
	}
	if isEmptyRendered(srcPath, content) {
		return nil
	}
	return os.WriteFile(destPath, content, 0o644)
}

// renderFileTo 템플릿 한 개를 w로 렌더링한다. .tmpl이 아니면 원본을 그대로 쓴다.
func renderFileTo(w io.Writer, srcPath string, data TemplateData) error {
	content, err := renderFileBytes(srcPath, data)
	if err != nil {
		return err
	}
	if _, err := w.Write(content); err != nil {
		return fmt.Errorf("파일 쓰기 실패 (%s): %w", srcPath, err)
	}
	return nil
}

// renderFileBytes 템플릿 한 개를 렌더링해 바이트로 돌려준다. .tmpl이 아니면 원본을 그대로 쓴다.
func renderFileBytes(srcPath string, data TemplateData) ([]byte, error) {
	if !strings.HasSuffix(srcPath, ".tmpl") {
		content, err := templates.FS.ReadFile(srcPath)
		if err != nil {
			return nil, err
		}
		return content, nil
	}

	tmpl, err := cachedTemplate(srcPath)
	if err != nil {
		return nil, err
	}
	var buf strings.Builder
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("템플릿 실행 실패 (%s): %w", srcPath, err)
	}
	return []byte(buf.String()), nil
}

func cachedTemplate(srcPath string) (*template.Template, error) {
	if cached, ok := parsedTemplateCache.Load(srcPath); ok {
		return cached.(*template.Template), nil
	}

	content, err := templates.FS.ReadFile(srcPath)
	if err != nil {
		return nil, err
	}

	tmpl, err := template.New(filepath.Base(srcPath)).Funcs(funcMap).Parse(string(content))
	if err != nil {
		return nil, fmt.Errorf("템플릿 파싱 실패 (%s): %w", srcPath, err)
	}
	actual, _ := parsedTemplateCache.LoadOrStore(srcPath, tmpl)
	return actual.(*template.Template), nil
}
