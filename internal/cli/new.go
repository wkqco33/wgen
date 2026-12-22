package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wkqco33/wcli"
	"github.com/wkqco33/wgen/generator"
)

const newLong = `지정한 이름으로 프로젝트를 생성합니다.

지원 언어: go (wcli) · py (wpycli/wpyconf/wpylog) · cpp (wcppcli) · rs (wrcli)
템플릿은 "<lang>/<template>" 형식으로 지정하거나 --lang과 -t를 따로 넘긴다.

사용법:
  wgen new <project-name> [flags]

예시:
  wgen new my-app                                  # go/full
  wgen new my-app -t go/minimal --module github.com/user/my-app
  wgen new my-app --lang py -t server --grpc --sqlite
  wgen new my-app --lang cpp -t gui-qt --license mit --ci
  wgen new my-app --lang rs -t cli
  wgen new my-app --dry-run --format json

대상 디렉토리가 이미 있으면 확인을 요청한다. 비대화형(파이프·CI) 환경에서는
--force로 덮어쓰거나 --yes로 확인을 생략해야 한다.

문서: https://github.com/wkqco33/wgen`

// dryRunResult new --dry-run의 기계 판독 결과
type dryRunResult struct {
	Project     string   `json:"project"`
	Lang        string   `json:"lang"`
	Template    string   `json:"template"`
	Module      string   `json:"module"`
	SQLite      bool     `json:"sqlite"`
	GRPC        bool     `json:"grpc,omitempty"`
	Description string   `json:"description,omitempty"`
	PackageName string   `json:"package_name,omitempty"`
	License     string   `json:"license,omitempty"`
	CI          bool     `json:"ci,omitempty"`
	CPPStandard string   `json:"cpp_standard,omitempty"`
	PkgManager  string   `json:"pkg_manager,omitempty"`
	Files       []string `json:"files"`
}

// NewCmd new 서브커맨드를 만든다. 생성 결과는 stdout,
// 진행·경고·안내 메시지는 stderr로 출력한다.
func NewCmd(env *Env) *wcli.Command {
	var tmplName string
	var lang string
	var sqlite bool
	var grpcFlag bool
	var packageName string
	var description string
	var author string
	var cppStandard string
	var pkgManager string
	var license string
	var ci bool
	var llm bool
	var wcppcli bool
	var profile bool
	var moduleName string
	var force bool
	var outputDir string
	var dryRun bool
	var git bool
	var format string

	var cmd *wcli.Command
	cmd = &wcli.Command{
		Use:   "new <project-name>",
		Short: "새 프로젝트를 생성합니다",
		Long:  newLong,
		Run: func(ctx *wcli.Context) error {
			if len(ctx.Args) == 0 {
				return generator.NewUsageError("프로젝트 이름을 입력하세요.\n사용법: wgen new <project-name> [flags]")
			}
			if len(ctx.Args) > 1 {
				return generator.NewUsageError(
					"예상하지 못한 인자입니다: %s\n해결 방법: 프로젝트 이름 하나만 넘기고 나머지는 플래그로 지정하세요. (예: --module, --template)",
					strings.Join(ctx.Args[1:], " "),
				)
			}
			projectName := ctx.Args[0]

			cfg, err := loadConfig(env)
			if err != nil {
				return err
			}
			if tmplName == "" && cfg.Generation.DefaultTemplate != "" {
				meta, err := generator.ResolveTemplate("", cfg.Generation.DefaultTemplate)
				if err != nil {
					return err
				}
				if lang == "" || lang == meta.Lang {
					tmplName = meta.ID()
					if lang == "" {
						lang = meta.Lang
					}
				}
			}
			if outputDir == "" {
				outputDir = cfg.Generation.DefaultOutput
			}
			if !cmd.FlagsChanged("git") && cfg.Generation.Git {
				git = true
			}
			if !cmd.FlagsChanged("yes") && !cfg.Generation.Confirm {
				env.Yes = true
			}

			opts := generator.Options{
				Lang:          lang,
				Template:      tmplName,
				SQLite:        sqlite,
				GRPC:          grpcFlag,
				PackageName:   packageName,
				Description:   description,
				Author:        author,
				CPPStandard:   cppStandard,
				PkgManager:    pkgManager,
				License:       license,
				CI:            ci,
				LLM:           llm,
				Wcppcli:       wcppcli,
				Profile:       profile,
				ProfileWriter: env.Stderr,
				ModuleName:    moduleName,
				OutputDir:     outputDir,
				DryRun:        dryRun,
			}

			resolved, err := generator.Resolve(projectName, opts)
			if err != nil {
				return err
			}
			tmplID := resolved.Lang + "/" + resolved.Template
			env.debug("lang=%s template=%s module=%s target=%s", resolved.Lang, resolved.Template, resolved.ModuleName, resolved.TargetPath)

			support := generator.SupportedOptions(tmplID)
			warnUnsupported := func(flag string) {
				env.notice("[yellow]주의:[/yellow] %s 템플릿은 %s를 지원하지 않습니다. 옵션이 무시되었습니다.", tmplID, flag)
			}
			if sqlite && !support.SQLite {
				warnUnsupported("--sqlite")
			}
			if grpcFlag && !support.GRPC {
				warnUnsupported("--grpc")
			}
			if license != "" && !support.License {
				warnUnsupported("--license")
			}
			if ci && !support.CI {
				warnUnsupported("--ci")
			}
			if llm && !support.LLM {
				warnUnsupported("--llm")
			}
			if cmd.FlagsChanged("wcppcli") && !support.Wcppcli {
				warnUnsupported("--wcppcli")
			}
			if cmd.FlagsChanged("cpp-standard") && !support.CPPStandard {
				warnUnsupported("--cpp-standard")
			}
			if cmd.FlagsChanged("pkg-manager") && !support.PkgManager {
				warnUnsupported("--pkg-manager")
			}

			if dryRun {
				files, err := generator.DryRun(projectName, opts)
				if err != nil {
					return err
				}
				resolvedFormat, err := resolveFormat(format, isTerminal(env.Stdout))
				if err != nil {
					return err
				}
				return renderDryRun(env, resolvedFormat, projectName, resolved, files, opts, support)
			}

			proceed, err := confirmOverwrite(env, resolved.TargetPath, force)
			if err != nil {
				return err
			}
			if !proceed {
				return nil
			}
			opts.Force = true

			env.progress("[cyan]생성 중:[/cyan] %s (템플릿: %s)", projectName, tmplID)
			if err := generator.Generate(projectName, opts); err != nil {
				return err
			}

			if git {
				if err := generator.InitGit(resolved.TargetPath); err != nil {
					return err
				}
				env.progress("[dim]git 저장소가 초기화되었습니다.[/dim]")
			}

			env.progress("[green][bold]완료![/bold][/green] %s 프로젝트가 생성되었습니다. (%s)", projectName, tmplID)
			for _, hint := range postGenerateHints(resolved) {
				env.progress("  %s", hint)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&lang, "lang", "", "", fmt.Sprintf("대상 언어 (%s)", strings.Join(generator.Languages(), ", ")))
	cmd.Flags().StringVar(
		&tmplName,
		"template",
		"t",
		"",
		"사용할 템플릿 이름 또는 <lang>/<template> (예: full, py/server)",
	)
	cmd.Flags().BoolVar(&sqlite, "sqlite", "", false, "SQLite 지원 추가 (go, py)")
	cmd.Flags().BoolVar(&grpcFlag, "grpc", "", false, "gRPC 지원 추가 (py)")
	cmd.Flags().StringVar(&packageName, "package", "", "", "Python 패키지 이름 (기본값: 프로젝트 이름에서 파생)")
	cmd.Flags().StringVar(&description, "description", "", "", "프로젝트 설명")
	cmd.Flags().StringVar(&author, "author", "", "", "저작자 (기본값: git config user.name)")
	cmd.Flags().StringVar(&cppStandard, "cpp-standard", "", "20", "C++ 표준 (17, 20, 23)")
	cmd.Flags().StringVar(&pkgManager, "pkg-manager", "", "vcpkg", "C++ 패키지 매니저 (vcpkg, conan, none)")
	cmd.Flags().StringVar(&license, "license", "", "", "라이선스 (mit, apache-2.0)")
	cmd.Flags().BoolVar(&ci, "ci", "", false, "CI 워크플로 파일 포함")
	cmd.Flags().BoolVar(&llm, "llm", "", false, "LLM_client 연동 코드 포함 (cpp)")
	cmd.Flags().BoolVar(&wcppcli, "wcppcli", "", true, "wcppcli 연동 코드 포함 (cpp)")
	cmd.Flags().BoolVar(&profile, "profile", "", false, "생성 단계별 성능 프로파일 출력")
	cmd.Flags().StringVar(&moduleName, "module", "", "", "Go 모듈 경로 (기본값: 프로젝트 이름)")
	cmd.Flags().BoolVar(&force, "force", "f", false, "대상 디렉토리가 이미 존재해도 덮어쓰기")
	cmd.Flags().StringVar(&outputDir, "output", "o", "", "생성 위치 (기본값: 현재 디렉토리)")
	cmd.Flags().BoolVar(&dryRun, "dry-run", "n", false, "실제 생성 없이 생성될 파일 목록만 출력")
	cmd.Flags().BoolVar(&git, "git", "", false, "생성 후 git 저장소 초기화")
	cmd.Flags().StringVar(&format, "format", "", "", formatUsage())
	return cmd
}

// postGenerateHints 생성 직후 사용자가 실행할 다음 명령을 언어별로 안내한다.
func postGenerateHints(resolved generator.Resolved) []string {
	hints := []string{"", "  cd " + resolved.TargetPath}
	switch resolved.Lang {
	case generator.LangGo:
		hints = append(hints, "  go mod tidy", "  go build .")
		hints = append(hints, "[dim]wcli 라이브러리가 의존성으로 추가되었습니다.[/dim]")
	case generator.LangPy:
		hints = append(hints, "  uv sync", "  uv run pytest")
		hints = append(hints, "[dim]wpycli·wpyconf·wpylog가 의존성으로 추가되었습니다.[/dim]")
	case generator.LangCPP:
		hints = append(hints, "  cmake --preset debug", "  cmake --build --preset debug", "  ctest --preset debug --output-on-failure")
	case generator.LangRust:
		if resolved.Template == "cli" {
			hints = append(hints, "  cargo run -- greet --name world", "  cargo test")
			hints = append(hints, "[dim]wrcli 크레이트가 의존성으로 추가되었습니다.[/dim]")
		} else {
			hints = append(hints, "  cargo test")
		}
	}
	return hints
}

// renderDryRun dry-run 결과를 지정한 형식으로 출력한다.
func renderDryRun(env *Env, format, projectName string, resolved generator.Resolved, files []string, opts generator.Options, support generator.OptionSupport) error {
	tmplID := resolved.Lang + "/" + resolved.Template
	switch format {
	case FormatJSON:
		result := dryRunResult{
			Project:     projectName,
			Lang:        resolved.Lang,
			Template:    resolved.Template,
			Module:      resolved.ModuleName,
			SQLite:      opts.SQLite,
			Description: opts.Description,
			PackageName: opts.PackageName,
			Files:       files,
		}
		if support.GRPC {
			result.GRPC = opts.GRPC
		}
		if support.License {
			result.License = opts.License
		}
		if support.CI {
			result.CI = opts.CI
		}
		if support.CPPStandard {
			result.CPPStandard = opts.CPPStandard
		}
		if support.PkgManager {
			result.PkgManager = opts.PkgManager
		}
		return writeJSON(env.Stdout, result)
	case FormatPlain:
		env.progress("[cyan]생성될 파일:[/cyan] %s (템플릿: %s)", projectName, tmplID)
		for _, f := range files {
			fmt.Fprintln(env.Stdout, f)
		}
	default:
		env.progress("[cyan]생성될 파일:[/cyan] %s (템플릿: %s)", projectName, tmplID)
		for _, f := range files {
			fmt.Fprintf(env.Stdout, "  %s\n", f)
		}
	}
	return nil
}

// confirmOverwrite 대상이 이미 존재할 때 덮어쓸지 결정한다.
// proceed가 false이고 err가 nil이면 호출자는 아무것도 하지 않고 정상 종료한다.
func confirmOverwrite(env *Env, targetPath string, force bool) (proceed bool, err error) {
	exists, err := pathExists(targetPath)
	if err != nil {
		return false, err
	}
	if !exists {
		return true, nil
	}

	// 되돌릴 수 없는 교체이므로 대상을 절대 경로로 보여준다.
	env.notice("[yellow]덮어쓰기:[/yellow] 기존 %s 를 새 프로젝트로 교체합니다.", absolutePath(targetPath))

	if force || env.Yes {
		return true, nil
	}

	if !env.canPrompt() {
		return false, &generator.InputRequiredError{Path: targetPath}
	}

	ok, err := env.confirm(fmt.Sprintf("%s 디렉토리가 이미 존재합니다. 덮어쓸까요?", targetPath), false)
	if err != nil {
		return false, err
	}
	if !ok {
		env.notice("[yellow]취소되었습니다.[/yellow] 기존 파일을 변경하지 않았습니다.")
		return false, nil
	}
	return true, nil
}

func pathExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, fmt.Errorf("대상 경로 확인 실패 (%s): %w", path, err)
}

// absolutePath 절대 경로를 구하지 못하면 원래 값을 그대로 돌려준다.
func absolutePath(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	return abs
}
