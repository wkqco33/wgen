package generator

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"text/template"
	"time"

	"github.com/wkqco33/wgen/templates"
)

// 지원 언어 식별자. 템플릿 ID는 "<lang>/<template>" 형식이다.
const (
	LangGo   = "go"
	LangPy   = "py"
	LangCPP  = "cpp"
	LangRust = "rs"
)

// Options 프로젝트 생성 옵션
type Options struct {
	Lang          string // 언어 (go, py, cpp, rs). 템플릿 ID가 언어를 포함하면 그 값이 우선한다
	Template      string // 템플릿 이름 또는 "<lang>/<template>" (예: full, py/cli)
	SQLite        bool   // SQLite 지원 추가 (go, py)
	GRPC          bool   // gRPC 지원 추가 (py)
	Description   string
	Author        string
	CPPStandard   string // C++ 표준 (17, 20, 23)
	PkgManager    string // C++ 패키지 매니저 (vcpkg, conan, none)
	License       string // 라이선스 (mit, apache-2.0)
	CI            bool   // CI 워크플로 포함 (cpp, rs)
	LLM           bool   // LLM_client 연동 코드 포함 (cpp)
	Wcppcli       bool   // wcppcli 연동 여부 (cpp)
	Profile       bool
	ProfileWriter io.Writer // 프로파일 출력 대상 (비어 있으면 os.Stderr)
	ModuleName    string    // Go 모듈 경로 (비어 있으면 projectName 사용)
	PackageName   string    // Python 패키지 이름 (비어 있으면 프로젝트 이름에서 파생)
	Force         bool      // 대상 디렉토리가 이미 존재해도 덮어쓰기
	OutputDir     string    // 생성 위치 (비어 있으면 현재 디렉토리)
	DryRun        bool      // 실제 생성 없이 파일 목록만 출력
}

// TemplateData 템플릿 렌더링 시 주입되는 데이터.
// 모든 언어의 템플릿이 이 평면 스키마 하나를 공유한다.
type TemplateData struct {
	ProjectName string // 사용자가 입력한 프로젝트 이름
	ModuleName  string // Go 모듈 경로
	PackageName string // Python 패키지 디렉토리 / Rust 크레이트 이름(언더스코어)
	Lang        string
	Template    string
	Description string
	Author      string
	Year        int
	SQLite      bool
	GRPC        bool
	CPPStandard string // "17" | "20" | "23"
	PkgManager  string // "vcpkg" | "conan" | "none"
	License     string // "mit" | "apache-2.0" | ""
	CI          bool
	LLM         bool
	Wcppcli     bool
}

// TemplateMeta 템플릿 카탈로그 메타데이터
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

// sqliteSupportedTemplates --sqlite 옵션이 실제로 반영되는 템플릿 목록 (템플릿 ID 기준)
var sqliteSupportedTemplates = map[string]bool{
	"go/minimal": true,
	"go/full":    true,
	"go/gin":     true,
	"go/fiber":   true,
	"go/echo":    true,
	"py/cli":     true,
	"py/gui":     true,
	"py/server":  true,
}

// grpcSupportedTemplates --grpc 옵션이 실제로 반영되는 템플릿 목록 (템플릿 ID 기준)
var grpcSupportedTemplates = map[string]bool{
	"py/cli":    true,
	"py/gui":    true,
	"py/server": true,
}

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
// 인자는 정규화된 템플릿 ID(예: go/full) 또는 템플릿 이름이다.
func SQLiteSupported(template string) bool {
	if _, ok := sqliteSupportedTemplates[template]; ok {
		return true
	}
	return sqliteSupportedTemplates[LangGo+"/"+template]
}

// GRPCSupported 템플릿이 --grpc 옵션을 지원하는지 여부를 반환한다
func GRPCSupported(template string) bool {
	_, ok := grpcSupportedTemplates[template]
	return ok
}

// Languages 지원 언어 목록
func Languages() []string { return []string{LangGo, LangPy, LangCPP, LangRust} }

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

var safeNamePattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9._-]*[a-z0-9])?$`)

const nameValidationGuide = "해결 방법: 영문 소문자(a-z), 숫자(0-9), '-', '_', '.'만 사용하고 시작/끝은 영문 소문자 또는 숫자로 입력하세요. 예: my-cli, app_v2"

var (
	renderTemplatesFunc = renderTemplates
)

type generationProfile struct {
	enabled     bool
	out         io.Writer
	startedAt   time.Time
	rendering   time.Duration
	postprocess time.Duration
}

func newGenerationProfile(enabled bool, out io.Writer) generationProfile {
	if out == nil {
		out = os.Stderr
	}
	return generationProfile{
		enabled:   enabled,
		out:       out,
		startedAt: time.Now(),
	}
}

func (p *generationProfile) print() {
	if !p.enabled {
		return
	}
	total := time.Since(p.startedAt)
	fmt.Fprintf(
		p.out,
		"[profile] total=%s render=%s postprocess=%s\n",
		total.Truncate(time.Microsecond),
		p.rendering.Truncate(time.Microsecond),
		p.postprocess.Truncate(time.Microsecond),
	)
}

var parsedTemplateCache sync.Map // map[string]*template.Template

// Templates 현재 지원하는 템플릿 메타데이터 목록을 반환한다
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

// Resolved 검증을 통과한 생성 대상 정보
type Resolved struct {
	Lang        string
	Template    string
	ModuleName  string
	PackageName string
	TargetPath  string
}

// splitTemplateID "<lang>/<template>" 형식이면 언어와 이름을 분리한다.
func splitTemplateID(id string) (lang, name string) {
	if l, n, ok := strings.Cut(id, "/"); ok {
		return l, n
	}
	return "", id
}

// normalizeTemplateID 언어와 템플릿 이름을 검증해 정규화한다.
func normalizeTemplateID(opts Options) (lang, name string, err error) {
	idLang, idName := splitTemplateID(opts.Template)
	lang = opts.Lang
	if idLang != "" {
		if opts.Lang != "" && opts.Lang != idLang {
			return "", "", NewUsageError("--lang(%s)과 템플릿 ID의 언어(%s)가 다릅니다", opts.Lang, idLang)
		}
		lang = idLang
	}
	if lang == "" {
		lang = LangGo
	}
	name = idName
	if name == "" {
		name = defaultTemplates[lang]
	}
	if _, ok := templateMeta(lang, name); !ok {
		return "", "", NewUsageError(
			"알 수 없는 템플릿: %s (사용 가능: %s)",
			strings.TrimPrefix(lang+"/"+name, "/"), TemplateNamesCSV(),
		)
	}
	return lang, name, nil
}

// Resolve 옵션을 검증하고 모듈 이름과 대상 경로를 계산한다.
func Resolve(projectName string, opts Options) (Resolved, error) {
	lang, tmplName, err := normalizeTemplateID(opts)
	if err != nil {
		return Resolved{}, err
	}

	moduleName := opts.ModuleName
	if moduleName == "" {
		moduleName = projectName
	}
	if lang == LangGo {
		if err := ValidateProjectAndModuleName(projectName, moduleName); err != nil {
			return Resolved{}, err
		}
	} else {
		if err := validateSafeName("프로젝트 이름", projectName); err != nil {
			return Resolved{}, err
		}
	}

	packageName := opts.PackageName
	if packageName == "" {
		packageName = funcMap["pkgname"].(func(string) string)(projectName)
	}
	if packageName != "" && lang == LangPy {
		if err := validateSafeName("패키지 이름", packageName); err != nil {
			return Resolved{}, err
		}
	}

	targetPath := projectName
	if opts.OutputDir != "" {
		targetPath = filepath.Join(opts.OutputDir, projectName)
	}
	return Resolved{
		Lang:        lang,
		Template:    tmplName,
		ModuleName:  moduleName,
		PackageName: packageName,
		TargetPath:  targetPath,
	}, nil
}

// defaultAuthor git config user.name을 기본 저작자로 사용한다(없으면 빈 문자열).
func defaultAuthor() string {
	out, err := exec.Command("git", "config", "--get", "user.name").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// buildTemplateData 검증된 해석 결과로 렌더링 데이터를 만든다.
func buildTemplateData(projectName string, opts Options, resolved Resolved) TemplateData {
	description := opts.Description
	if description == "" {
		description = projectName + " 프로젝트"
	}
	author := opts.Author
	if author == "" {
		author = defaultAuthor()
	}
	standard := opts.CPPStandard
	if standard == "" {
		standard = "20"
	}
	pkgManager := opts.PkgManager
	if pkgManager == "" {
		pkgManager = "vcpkg"
	}
	return TemplateData{
		ProjectName: projectName,
		ModuleName:  resolved.ModuleName,
		PackageName: resolved.PackageName,
		Lang:        resolved.Lang,
		Template:    resolved.Template,
		Description: description,
		Author:      author,
		Year:        time.Now().Year(),
		SQLite:      opts.SQLite,
		GRPC:        opts.GRPC,
		CPPStandard: standard,
		PkgManager:  pkgManager,
		License:     opts.License,
		CI:          opts.CI,
		LLM:         opts.LLM,
		Wcppcli:     opts.Wcppcli,
	}
}

// Generate 지정한 이름과 옵션으로 프로젝트를 생성한다
func Generate(projectName string, opts Options) (retErr error) {
	profile := newGenerationProfile(opts.Profile, opts.ProfileWriter)
	defer func() {
		profile.print()
	}()

	resolved, err := Resolve(projectName, opts)
	if err != nil {
		return err
	}
	targetPath := resolved.TargetPath

	targetExists := false
	if _, err := os.Stat(targetPath); err == nil {
		if !opts.Force {
			return &ConflictError{Path: targetPath}
		}
		targetExists = true
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("대상 경로 확인 실패 (%s): %w", targetPath, err)
	}

	parentDir := filepath.Dir(targetPath)
	if err := os.MkdirAll(parentDir, 0o755); err != nil {
		return fmt.Errorf("출력 디렉토리 생성 실패 (%s): %w", parentDir, err)
	}
	baseName := filepath.Base(targetPath)
	tempDir, err := os.MkdirTemp(parentDir, "."+baseName+".tmp-*")
	if err != nil {
		return fmt.Errorf("임시 작업 디렉토리 생성 실패 (parent=%s): %w", parentDir, err)
	}
	installed := false
	defer func() {
		if installed {
			return
		}
		if cleanupErr := os.RemoveAll(tempDir); cleanupErr != nil {
			if retErr != nil {
				retErr = fmt.Errorf("%w; 임시 디렉토리 정리 실패 (%s): %v", retErr, tempDir, cleanupErr)
				return
			}
			retErr = fmt.Errorf("임시 디렉토리 정리 실패 (%s): %w", tempDir, cleanupErr)
		}
	}()

	data := buildTemplateData(projectName, opts, resolved)

	renderStart := time.Now()
	if err := renderTemplatesFunc(tempDir, resolved.Lang, resolved.Template, data); err != nil {
		return fmt.Errorf("템플릿 렌더링 단계 실패: %w", err)
	}
	profile.rendering = time.Since(renderStart)

	// 기존 디렉토리는 렌더링이 모두 끝난 뒤에만 백업으로 옮긴다.
	// 실패하면 백업을 되돌려 사용자 데이터를 보존한다.
	postprocessStart := time.Now()
	backupPath := ""
	if targetExists {
		backupPath, err = reserveBackupPath(parentDir, baseName)
		if err != nil {
			return err
		}
		if err := os.Rename(targetPath, backupPath); err != nil {
			return fmt.Errorf("기존 디렉토리 백업 실패 (%s -> %s): %w", targetPath, backupPath, err)
		}
	}

	if err := os.Rename(tempDir, targetPath); err != nil {
		err = fmt.Errorf("최종 경로 적용 실패 (%s -> %s): %w", tempDir, targetPath, err)
		if backupPath == "" {
			return err
		}
		if restoreErr := os.Rename(backupPath, targetPath); restoreErr != nil {
			return fmt.Errorf("%w; 기존 디렉토리 복원 실패 (백업 보존: %s): %v", err, backupPath, restoreErr)
		}
		return err
	}
	installed = true

	if backupPath != "" {
		if err := os.RemoveAll(backupPath); err != nil {
			return fmt.Errorf("백업 디렉토리 정리 실패 (백업 보존: %s): %w", backupPath, err)
		}
	}
	profile.postprocess = time.Since(postprocessStart)

	return nil
}

// reserveBackupPath 기존 디렉토리를 잠시 옮겨 둘 고유한 경로를 확보한다.
func reserveBackupPath(parentDir, baseName string) (string, error) {
	path, err := os.MkdirTemp(parentDir, "."+baseName+".bak-*")
	if err != nil {
		return "", fmt.Errorf("백업 디렉토리 생성 실패 (parent=%s): %w", parentDir, err)
	}
	if err := os.Remove(path); err != nil {
		return "", fmt.Errorf("백업 경로 준비 실패 (%s): %w", path, err)
	}
	return path, nil
}

// DryRun 실제 생성 없이 생성될 파일 목록을 반환한다.
// 파일시스템을 변경하지 않고 템플릿 실행만 검증한다.
func DryRun(projectName string, opts Options) ([]string, error) {
	resolved, err := Resolve(projectName, opts)
	if err != nil {
		return nil, err
	}

	data := buildTemplateData(projectName, opts, resolved)

	files, err := planFiles(resolved.Lang, resolved.Template, data)
	if err != nil {
		return nil, err
	}

	paths := make([]string, 0, len(files))
	for _, f := range files {
		content, err := renderFileBytes(f.src, data)
		if err != nil {
			return nil, fmt.Errorf("템플릿 렌더링 단계 실패: %w", err)
		}
		if isEmptyRendered(f.src, content) {
			continue
		}
		paths = append(paths, f.rel)
	}
	return paths, nil
}

// isEmptyRendered 조건부로 감싼 템플릿이 빈 내용을 만들었는지 판단한다.
// 비어 있으면 해당 파일은 생성하지 않는다(파일 단위 조건부 포함).
func isEmptyRendered(srcPath string, content []byte) bool {
	if !strings.HasSuffix(srcPath, ".tmpl") {
		return false
	}
	return strings.TrimSpace(string(content)) == ""
}

// collectFiles 디렉토리 아래의 모든 파일을 상대 경로(슬래시 구분)로 수집한다
func collectFiles(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	return files, err
}

// InitGit 지정한 디렉토리에 git 저장소를 초기화한다
func InitGit(dir string) error {
	cmd := exec.Command("git", "init")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return &ExternalError{Tool: "git init", Err: fmt.Errorf("%s: %w\n%s", dir, err, string(out))}
	}
	return nil
}

// plannedFile 템플릿에서 만들어질 파일 하나. src는 embed.FS 경로, rel은 대상 상대 경로다.
type plannedFile struct {
	src string
	rel string
}

// skipRules 언어별 파일 제외 규칙. true를 반환하면 그 파일은 생성하지 않는다.
// 파일 내용이 비는 조건부 파일은 템플릿의 {{if}}로 처리하고,
// 디렉토리 단위 제외만 여기에 둔다.
var skipRules = map[string]func(rel string, d TemplateData) bool{
	LangGo: func(rel string, d TemplateData) bool {
		return !d.SQLite && (rel == "database" || strings.HasPrefix(rel, "database/"))
	},
}

// planFiles 템플릿이 만들어낼 파일 목록을 계산한다. 파일시스템은 건드리지 않는다.
// 실제 생성과 dry-run이 같은 계획을 공유하므로 두 경로가 드리프트할 수 없다.
//
// 레이아웃: templates/<lang>/_common/ 아래 공통 파일을 먼저 읽고
// templates/<lang>/<template>/ 파일로 덮어쓴다(같은 상대 경로면 템플릿별 파일 우선).
// 밑줄(_)로 시작하는 파일·디렉토리는 공용 조각·자리표시자로 보고 건너뛴다.
func planFiles(lang, tmplName string, data TemplateData) ([]plannedFile, error) {
	seen := map[string]plannedFile{}
	roots := []string{lang + "/_common", lang + "/" + tmplName}

	for _, root := range roots {
		if _, err := fs.Stat(templates.FS, root); err != nil {
			continue
		}
		err := fs.WalkDir(templates.FS, root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if strings.HasPrefix(d.Name(), "_") && path != root {
				if d.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			if d.IsDir() {
				return nil
			}

			relPath := strings.TrimPrefix(path, root+"/")
			if rule, ok := skipRules[lang]; ok && rule(relPath, data) {
				return nil
			}

			// 레거시 관례: gitignore.tmpl → .gitignore
			if relPath == "gitignore.tmpl" {
				relPath = ".gitignore"
			}

			// 파일 이름에 템플릿 변수를 쓸 수 있다 (예: src/{{.PackageName}}/__init__.py)
			renderedRel, err := renderPathTemplate(relPath, data)
			if err != nil {
				return err
			}

			rel := strings.TrimSuffix(renderedRel, ".tmpl")
			seen[rel] = plannedFile{src: path, rel: rel}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("템플릿 파일 목록 계산 실패 (%s): %w", root, err)
		}
	}

	files := make([]plannedFile, 0, len(seen))
	for _, f := range seen {
		files = append(files, f)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].rel < files[j].rel })
	return files, nil
}

// renderPathTemplate 대상 경로에 포함된 템플릿 변수({{.PackageName}} 등)를 해석한다.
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

func ValidateProjectAndModuleName(projectName, moduleName string) error {
	if err := validateSafeName("프로젝트 이름", projectName); err != nil {
		return err
	}
	if err := validateModuleName(moduleName); err != nil {
		return err
	}
	return nil
}

// validateModuleName Go 모듈 경로를 검증한다. 도메인 경로(github.com/user/repo)를 허용한다.
func validateModuleName(name string) error {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return NewUsageError("모듈 이름이(가) 비어 있습니다. %s", nameValidationGuide)
	}
	if name != trimmed {
		return NewUsageError("모듈 이름에 앞뒤 공백이 포함되어 있습니다. %s", nameValidationGuide)
	}
	if strings.ContainsAny(name, " \t\n\r") {
		return NewUsageError("모듈 이름에 공백 문자가 포함되어 있습니다. %s", nameValidationGuide)
	}
	if strings.HasPrefix(name, "/") || strings.HasSuffix(name, "/") {
		return NewUsageError("모듈 이름은 /로 시작하거나 끝날 수 없습니다. %s", nameValidationGuide)
	}
	for _, seg := range strings.Split(name, "/") {
		if seg == "" {
			return NewUsageError("모듈 이름에 빈 경로 세그먼트가 포함되어 있습니다. %s", nameValidationGuide)
		}
		if !safeNamePattern.MatchString(seg) {
			return NewUsageError("모듈 이름 형식이 올바르지 않습니다. %s", nameValidationGuide)
		}
	}
	return nil
}

func validateSafeName(field, name string) error {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return NewUsageError("%s이(가) 비어 있습니다. %s", field, nameValidationGuide)
	}
	if name != trimmed {
		return NewUsageError("%s에 앞뒤 공백이 포함되어 있습니다. %s", field, nameValidationGuide)
	}
	if filepath.IsAbs(name) {
		return NewUsageError("%s이(가) 절대 경로 형식입니다. %s", field, nameValidationGuide)
	}
	if strings.ContainsAny(name, " \t\n\r") {
		return NewUsageError("%s에 공백 문자가 포함되어 있습니다. %s", field, nameValidationGuide)
	}
	if strings.Contains(name, "/") || strings.Contains(name, `\`) {
		return NewUsageError("%s에 경로 구분자(/ 또는 \\)가 포함되어 있습니다. %s", field, nameValidationGuide)
	}
	if strings.Contains(name, "..") {
		return NewUsageError("%s에 상대 경로 패턴(..)이 포함되어 있습니다. %s", field, nameValidationGuide)
	}
	if strings.ContainsAny(name, `<>:"|?*`) {
		return NewUsageError("%s에 예약 문자(< > : \" | ? *)가 포함되어 있습니다. %s", field, nameValidationGuide)
	}
	if !safeNamePattern.MatchString(name) {
		return NewUsageError("%s 형식이 올바르지 않습니다. %s", field, nameValidationGuide)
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
