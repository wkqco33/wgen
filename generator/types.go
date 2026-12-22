package generator

import "io"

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
