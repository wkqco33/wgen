package generator

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/wkqco33/wgen/templates"
)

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
