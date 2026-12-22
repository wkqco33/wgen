package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/wkqco33/wcli"
	"github.com/wkqco33/wgen/ai"
	"github.com/wkqco33/wgen/config"
	"github.com/wkqco33/wgen/generator"
)

const aiLong = `자연어 요청을 기존 wgen 템플릿 생성 계획으로 변환합니다.
Go·Python·C++·Rust 템플릿과 옵션을 계획에 반영합니다.

사용법:
  wgen ai <request> [flags]

예시:
  wgen ai "Gin 기반의 SQLite TODO REST API"
  wgen ai "FastAPI 서버" --lang py --grpc
  wgen ai "Qt GUI 앱" --lang cpp --license mit --ci
  wgen ai "작은 Go CLI 도구" --name my-tool --dry-run
  wgen ai "Gin REST API" --provider openai --model gpt-4o-mini --format json

템플릿은 go/full, py/server, cpp/cli, rs/cli 같은 "<lang>/<template>" ID로 계획됩니다.
AI는 계획만 만들고 실제 파일 생성은 검증된 wgen generator가 수행합니다.

문서: https://github.com/wkqco33/wgen`

type aiResult struct {
	Request string   `json:"request"`
	Plan    ai.Plan  `json:"plan"`
	Files   []string `json:"files,omitempty"`
}

func AICmd(env *Env) *wcli.Command {
	var name, module, lang, provider, model, output, format string
	var sqlite, grpcFlag, dryRun, git bool
	cmd := &wcli.Command{
		Use: "ai <request>", Short: "AI로 프로젝트 생성 계획을 만듭니다", Long: aiLong,
		Run: func(ctx *wcli.Context) error {
			if len(ctx.Args) != 1 || strings.TrimSpace(ctx.Args[0]) == "" {
				return generator.NewUsageError("AI 요청을 입력하세요.\n사용법: wgen ai \"<request>\"")
			}
			resolvedFormat, err := resolveFormat(format, isTerminal(env.Stdout))
			if err != nil {
				return err
			}
			cfg, err := loadConfigWith(env, func(cfg *config.Config) {
				if provider != "" {
					cfg.AI.Provider = provider
				}
				if model != "" {
					cfg.AI.Model = model
				}
			})
			if err != nil {
				return err
			}
			client, err := ai.NewClient(cfg)
			if err != nil {
				return &generator.ExternalError{Tool: "AI provider", Err: err}
			}
			planner := ai.NewPlanner(client, cfg.AI.Model)
			env.progress("[cyan]AI 요청 중...[/cyan]")
			plan, err := planner.PlanWithOverrides(ctx, ctx.Args[0], ai.Overrides{
				ProjectName: name,
				ModuleName:  module,
				Lang:        lang,
				SQLite:      sqlite,
				GRPC:        grpcFlag,
			})
			if err != nil {
				var planErr *ai.PlanError
				if errors.As(err, &planErr) {
					return generator.NewUsageError("%s", err.Error())
				}
				return &generator.ExternalError{Tool: "AI provider", Err: err}
			}

			outputDir := output
			if outputDir == "" {
				outputDir = cfg.Generation.DefaultOutput
			}
			opts := generator.Options{
				Lang:        plan.Lang,
				Template:    plan.Template,
				SQLite:      plan.SQLite,
				GRPC:        plan.GRPC,
				Description: plan.Description,
				PackageName: plan.PackageName,
				License:     plan.License,
				CI:          plan.CI,
				CPPStandard: plan.CPPStandard,
				PkgManager:  plan.PkgManager,
				ModuleName:  plan.ModuleName,
				OutputDir:   outputDir,
				DryRun:      dryRun,
			}
			var files []string
			if dryRun {
				files, err = generator.DryRun(plan.ProjectName, opts)
				if err != nil {
					return err
				}
			}
			if resolvedFormat == FormatJSON {
				return writeJSON(env.Stdout, aiResult{Request: ctx.Args[0], Plan: plan, Files: files})
			}
			env.progress("[cyan]AI 해석 결과:[/cyan] %s", plan.Summary)
			env.progress("  프로젝트: %s", plan.ProjectName)
			env.progress("  언어: %s", plan.Lang)
			env.progress("  템플릿: %s", plan.Template)
			env.progress("  모듈: %s", plan.ModuleName)
			if plan.SQLite {
				env.progress("  SQLite: 사용")
			}
			if plan.GRPC {
				env.progress("  gRPC: 사용")
			}
			if plan.License != "" {
				env.progress("  라이선스: %s", plan.License)
			}
			if plan.CI {
				env.progress("  CI: 포함")
			}
			if dryRun {
				for _, file := range files {
					fmt.Fprintln(env.Stdout, file)
				}
				return nil
			}
			resolved, err := generator.Resolve(plan.ProjectName, opts)
			if err != nil {
				return err
			}
			proceed, err := confirmOverwrite(env, resolved.TargetPath, false)
			if err != nil {
				return err
			}
			if !proceed {
				return nil
			}
			opts.Force = true
			env.progress("[cyan]생성 중:[/cyan] %s (템플릿: %s)", plan.ProjectName, plan.Template)
			if err := generator.Generate(plan.ProjectName, opts); err != nil {
				return err
			}
			if git {
				if err := generator.InitGit(resolved.TargetPath); err != nil {
					return err
				}
			}
			env.progress("[green][bold]완료![/bold][/green] %s 프로젝트가 생성되었습니다.", plan.ProjectName)
			return nil
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "", "프로젝트 이름을 직접 지정합니다")
	cmd.Flags().StringVar(&module, "module", "", "", "Go 모듈 경로를 직접 지정합니다")
	cmd.Flags().StringVar(&lang, "lang", "", "", "대상 언어를 덮어쓰기 (go, py, cpp, rs)")
	cmd.Flags().BoolVar(&grpcFlag, "grpc", "", false, "gRPC 옵션을 추가합니다 (py)")
	cmd.Flags().StringVar(&provider, "provider", "", "", "AI provider를 덮어씁니다")
	cmd.Flags().StringVar(&model, "model", "", "", "AI 모델을 덮어씁니다")
	cmd.Flags().StringVar(&output, "output", "o", "", "생성 위치")
	cmd.Flags().BoolVar(&sqlite, "sqlite", "", false, "SQLite 옵션을 추가합니다")
	cmd.Flags().BoolVar(&dryRun, "dry-run", "n", false, "생성 계획만 출력합니다")
	cmd.Flags().BoolVar(&git, "git", "", false, "생성 후 git 저장소를 초기화합니다")
	cmd.Flags().StringVar(&format, "format", "", "", formatUsage())
	return cmd
}
