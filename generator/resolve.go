package generator

import (
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var safeNamePattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9._-]*[a-z0-9])?$`)

const nameValidationGuide = "해결 방법: 영문 소문자(a-z), 숫자(0-9), '-', '_', '.'만 사용하고 시작/끝은 영문 소문자 또는 숫자로 입력하세요. 예: my-cli, app_v2"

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
