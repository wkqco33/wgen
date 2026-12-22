package ai

import (
	"fmt"
	"strings"

	"github.com/wkqco33/wgen/generator"
)

type Plan struct {
	ProjectName string `json:"project_name" yaml:"project_name"`
	ModuleName  string `json:"module_name" yaml:"module_name"`
	Lang        string `json:"lang" yaml:"lang"`
	Template    string `json:"template" yaml:"template"`
	SQLite      bool   `json:"sqlite" yaml:"sqlite"`
	GRPC        bool   `json:"grpc" yaml:"grpc"`
	Description string `json:"description" yaml:"description"`
	PackageName string `json:"package_name" yaml:"package_name"`
	License     string `json:"license" yaml:"license"`
	CI          bool   `json:"ci" yaml:"ci"`
	CPPStandard string `json:"cpp_standard" yaml:"cpp_standard"`
	PkgManager  string `json:"pkg_manager" yaml:"pkg_manager"`
	Summary     string `json:"summary" yaml:"summary"`
}

// PlanError는 provider 응답이 계획 계약(파싱·템플릿·옵션 검증)을 위반한 오류다.
// CLI는 이를 사용자 입력 오류로 분류하고 provider 장애와 구분한다.
type PlanError struct {
	Err error
}

func (e *PlanError) Error() string { return e.Err.Error() }
func (e *PlanError) Unwrap() error { return e.Err }

func planErrorf(format string, a ...any) error {
	return &PlanError{Err: fmt.Errorf(format, a...)}
}

// NormalizePlan 템플릿 식별자를 "<lang>/<name>" ID로 정규화하고 언어를 확정한다.
// 언어가 없는 이름이 여러 언어에 걸쳐 있으면 오류를 반환한다.
func NormalizePlan(plan Plan) (Plan, error) {
	if strings.TrimSpace(plan.ProjectName) == "" {
		return Plan{}, fmt.Errorf("AI 계획의 프로젝트 이름이 비어 있습니다")
	}
	meta, err := generator.ResolveTemplate(plan.Lang, plan.Template)
	if err != nil {
		return Plan{}, err
	}
	plan.Lang = meta.Lang
	plan.Template = meta.ID()
	return plan, nil
}

// ValidatePlan 계획을 정규화하고 템플릿 지원 옵션과 이름 규칙을 검증한다.
func ValidatePlan(plan Plan) error {
	normalized, err := NormalizePlan(plan)
	if err != nil {
		return err
	}
	plan = normalized
	meta, err := generator.ResolveTemplate(plan.Lang, plan.Template)
	if err != nil {
		return err
	}

	support := generator.SupportedOptions(meta.ID())
	if plan.SQLite && !support.SQLite {
		return fmt.Errorf("%s 템플릿은 --sqlite를 지원하지 않습니다", meta.ID())
	}
	if plan.GRPC && !support.GRPC {
		return fmt.Errorf("%s 템플릿은 --grpc를 지원하지 않습니다", meta.ID())
	}
	if plan.License != "" && !support.License {
		return fmt.Errorf("%s 템플릿은 --license를 지원하지 않습니다", meta.ID())
	}
	if plan.CI && !support.CI {
		return fmt.Errorf("%s 템플릿은 --ci를 지원하지 않습니다", meta.ID())
	}
	if plan.CPPStandard != "" && !support.CPPStandard {
		return fmt.Errorf("%s 템플릿은 --cpp-standard를 지원하지 않습니다", meta.ID())
	}
	if plan.PkgManager != "" && !support.PkgManager {
		return fmt.Errorf("%s 템플릿은 --pkg-manager를 지원하지 않습니다", meta.ID())
	}
	if plan.License != "" && plan.License != "mit" && plan.License != "apache-2.0" {
		return fmt.Errorf("AI 계획의 알 수 없는 라이선스: %s (사용 가능: mit, apache-2.0)", plan.License)
	}
	if plan.CPPStandard != "" && plan.CPPStandard != "17" && plan.CPPStandard != "20" && plan.CPPStandard != "23" {
		return fmt.Errorf("AI 계획의 알 수 없는 C++ 표준: %s (사용 가능: 17, 20, 23)", plan.CPPStandard)
	}
	if plan.PkgManager != "" && plan.PkgManager != "vcpkg" && plan.PkgManager != "conan" && plan.PkgManager != "none" {
		return fmt.Errorf("AI 계획의 알 수 없는 C++ 패키지 매니저: %s (사용 가능: vcpkg, conan, none)", plan.PkgManager)
	}

	if meta.Lang == generator.LangGo {
		if err := generator.ValidateProjectAndModuleName(plan.ProjectName, plan.ModuleName); err != nil {
			return err
		}
		return nil
	}
	_, err = generator.Resolve(plan.ProjectName, generator.Options{
		Lang:        meta.Lang,
		Template:    meta.ID(),
		ModuleName:  plan.ModuleName,
		PackageName: plan.PackageName,
	})
	return err
}
