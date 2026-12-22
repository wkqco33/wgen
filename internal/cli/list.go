package cli

import (
	"fmt"
	"strings"

	"github.com/wkqco33/wcli"
	"github.com/wkqco33/wcli/rich"
	"github.com/wkqco33/wgen/generator"
)

// TemplateInfo list 출력용 템플릿 정보
type TemplateInfo struct {
	ID          string `json:"id"`
	Lang        string `json:"lang"`
	Name        string `json:"name"`
	Desc        string `json:"desc"`
	SQLite      bool   `json:"sqlite"`
	GRPC        bool   `json:"grpc"`
	License     bool   `json:"license"`
	CI          bool   `json:"ci"`
	LLM         bool   `json:"llm"`
	Wcppcli     bool   `json:"wcppcli"`
	CPPStandard bool   `json:"cpp_standard"`
	PkgManager  bool   `json:"pkg_manager"`
}

type templateList struct {
	Templates []TemplateInfo `json:"templates"`
}

const listLong = `사용 가능한 템플릿과 설명을 출력합니다.

사용법:
  wgen list [flags]

예시:
  wgen list
  wgen list --lang py
  wgen list --format plain | cut -f1
  wgen list --format json

문서: https://github.com/wkqco33/wgen`

// ListCmd list 서브커맨드를 만든다. 템플릿 목록은 stdout으로 출력한다.
func ListCmd(env *Env) *wcli.Command {
	var format string
	var lang string

	cmd := &wcli.Command{
		Use:   "list",
		Short: "사용 가능한 템플릿 목록을 출력합니다",
		Long:  listLong,
		Run: func(ctx *wcli.Context) error {
			resolved, err := resolveFormat(format, isTerminal(env.Stdout))
			if err != nil {
				return err
			}

			metas := generator.Templates()
			if lang != "" {
				metas = generator.TemplatesForLang(lang)
				if len(metas) == 0 {
					return generator.NewUsageError(
						"알 수 없는 언어: %s (사용 가능: %s)",
						lang, strings.Join(generator.Languages(), ", "),
					)
				}
			}

			infos := make([]TemplateInfo, 0, len(metas))
			for _, t := range metas {
				support := generator.SupportedOptions(t.ID())
				infos = append(infos, TemplateInfo{
					ID:          t.ID(),
					Lang:        t.Lang,
					Name:        t.Name,
					Desc:        t.Desc,
					SQLite:      support.SQLite,
					GRPC:        support.GRPC,
					License:     support.License,
					CI:          support.CI,
					LLM:         support.LLM,
					Wcppcli:     support.Wcppcli,
					CPPStandard: support.CPPStandard,
					PkgManager:  support.PkgManager,
				})
			}

			switch resolved {
			case FormatJSON:
				return writeJSON(env.Stdout, templateList{Templates: infos})
			case FormatPlain:
				for _, t := range infos {
					fmt.Fprintf(env.Stdout, "%s\t%s\n", t.ID, t.Desc)
				}
			default:
				table := rich.NewTable("템플릿", "설명")
				for _, t := range infos {
					table.AddRow(t.ID, t.Desc)
				}
				table.Render(env.Stdout)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&format, "format", "", "", formatUsage())
	cmd.Flags().StringVar(&lang, "lang", "", "", fmt.Sprintf("언어로 필터링 (%s)", strings.Join(generator.Languages(), ", ")))
	return cmd
}
