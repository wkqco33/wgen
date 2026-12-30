# Changelog

이 프로젝트의 주요 변경 사항을 기록한다.
형식은 [Keep a Changelog](https://keepachangelog.com/ko/1.1.0/),
버전 규칙은 [Semantic Versioning](https://semver.org/lang/ko/)을 따른다.

## [Unreleased]

## [0.2.2] - 2026-12-30

### Changed

- PyPI `wpycli` 0.3.4 기준으로 Python `cli` 템플릿을 갱신했다.
  `wpycli>=0.3.4` 하한을 추가하고, 핸들러에 `CommandContext` 타입과
  `ctx.stdout` 출력 스트림을 사용한다.

## [0.2.1] - 2026-12-30

### Changed

- `wcli`를 v0.4.0으로, Rust 템플릿의 `wrcli`를 0.6으로 업그레이드 (루트 및 모든 템플릿).

## [0.2.0] - 2026-12-22

### Changed

- 기본 Ollama 모델을 `deepseek-v4.1-flash:1214-cloud`로 변경 (기존 `llama3.1`).

### Fixed

- `wgen new`가 `generation.default_template`·`default_output`·`git`·`confirm` 설정을
  전혀 사용하지 않던 문제. `-t`/`-o`/`--git`/`--yes` 플래그가 항상 우선한다.
- `wgen ai`의 모델 계획 파싱·검증 실패가 provider 장애(종료 코드 4)로 분류되던 문제를
  사용법 오류(종료 코드 2)로 분리하고, `generator.Options`의 이중 검증을 제거했다.
- `wgen new`가 `--sqlite`·`--grpc` 외의 미지원 옵션(`--license`, `--ci`, `--llm`,
  `--cpp-standard`, `--pkg-manager`, `--wcppcli`)을 조용히 무시하던 문제를 경고로 알린다.
- `ai` 결과 출력에 언어·gRPC·라이선스·CI 적용 여부를 표시하고, `new --dry-run --format json`이
  실제 적용된 지원 옵션을 출력한다.
- `wgen ai`가 통합 이후 템플릿에서 Go 전용 가정으로 동작하던 문제.
  - 계획 스키마가 `lang`을 포함하고 템플릿을 `<lang>/<template>` ID로 열거해
    `cli`·`library` 같은 중복 이름이 생성 단계에서 실패하던 경로를 제거했다.
  - `module_name` 요구를 Go 템플릿으로 한정하고, Python·C++·Rust 계획을 생성까지 지원한다.
  - 계획에 `grpc`, `description`, `package_name`, `license`, `ci`, `cpp_standard`, `pkg_manager`를
    반영하고 템플릿별 지원 옵션(`generator.SupportedOptions`)으로 검증한다.
  - `wgen ai`에 `--lang`, `--grpc` 덮어쓰기와 `--format` 값 검증을 추가했다.

### Added

- `generator.ResolveTemplate`·`generator.SupportedOptions`로 템플릿 ID 해석과 옵션 지원 메타데이터를 제공한다.
- `wgen list --format json`이 템플릿별 지원 옵션(`license`, `ci`, `llm`, `wcppcli`,
  `cpp_standard`, `pkg_manager`)을 출력한다.
- `generation.default_template`이 `<lang>/<template>` ID와 유일한 템플릿 이름을 검증한다.
- 환경변수 `WGEN_*` 접두사를 추가하고 기존 `WTEMP_*`는 deprecated 경고와 함께 유지한다.
- `WTEMP_CONFIG` 사용 시에도 deprecated 경고를 출력한다.

### Changed

- `generator/generator.go`(813줄)를 `types.go`·`catalog.go`·`resolve.go`·`generate.go`·`render.go`·`profile.go`로
  책임 단위 분할했다.
- 템플릿별 옵션 지원 메타데이터를 `optionSupportByTemplate` 맵으로 모으고 카탈로그 계약
  테스트로 누락을 막는다.
- `internal/cli`의 설정 로딩을 `loadConfig`/`loadConfigWith`로 통합하고,
  `cli_test.go`를 `new_test.go`·`list_test.go`로 분리했다.

## [0.1.1] - 2026-12-21

### Fixed

- 루트 도움말(`wgen --help`)이 통합 이전 문구("wcli 기반 Go CLI 프로젝트 템플릿 생성기")를
  출력하던 문제. 지원 언어·`--lang` 사용법·언어별 예시를 반영하고,
  README에 `ai` 플래그·전체 템플릿 카탈로그·`completion` 명령을 문서화했다.

### Changed

- `wgen ai`·`wgen config` 도움말에 사용법·문서 링크 추가
- 드리프트 테스트가 `ai`/`config` 플래그, README 템플릿 카탈로그, 루트 서브커맨드 문서를
  검사한다

## [0.1.0] - 2026-12-15

통합 프로젝트 템플릿 생성기 `wgen`의 첫 릴리스. 버전 번호는 새 저장소 기준으로 다시 시작하며,
아래 `0.3.x` 이하는 `wtemp`(cli_template) 시절 이력이다.

### Added

- Go·Python·C++·Rust 통합 템플릿 카탈로그: 템플릿 ID를 `<lang>/<template>`로 정규화하고
  `--lang`(new/list)으로 언어를 선택한다
- `templates/<lang>/_common/` 공용 파일 병합, 빈 렌더 결과를 건너뛰는 조건부 파일 규칙,
  파일·디렉토리 이름의 템플릿 변수(`src/{{.PackageName}}/`) 지원
- Python 템플릿(`py/cli`, `py/gui`, `py/server`, `--grpc`, `--sqlite`) 이식 (wpygen)
- C++ 템플릿(`cpp/cli`, `gui-qt`, `gui-sdl2`, `gui-imgui`, `gui-package`, `gui-minimal`,
  `cpp/library`) 이식 (cpp_generator)
- Rust 템플릿(`rs/cli`, `rs/library`, wrcli 0.5 기반) 신규 추가
- `new` 플래그: `--lang`, `--grpc`, `--package`, `--description`, `--author`,
  `--cpp-standard`, `--pkg-manager`, `--license`, `--ci`, `--llm`, `--wcppcli`
- 자연어 요청으로 기존 Go 템플릿을 선택·생성하는 `wgen ai` 명령
- Ollama 기본 provider 및 OpenAI, OpenAI-compatible, Azure provider 지원
- 플랫폼별 YAML 설정 파일과 `config init|path|show|set|unset|validate` 명령
- `LLM_client_go` 기반 구조화된 AI 생성 계획 검증

### Changed

- 프로젝트 및 템플릿의 Go 버전을 1.26.12로 상향 (net/http 취약점 수정 버전)

---

## [0.3.1] - 2026-09-13

### Fixed

- `go install github.com/wkqco33/wgen/cmd/wgen@vX.Y.Z`로 설치한 바이너리의
  `--version`이 `dev`로 표시되던 문제 (빌드 정보의 모듈 버전으로 폴백)

### Changed

- 릴리스 노트를 `CHANGELOG.md`의 해당 버전 섹션에서 만들고, 없으면 태그 메시지로 폴백한다

## [0.3.0] - 2026-09-13

### Added

- 전역 플래그: `--no-color`, `--no-input`, `-q/--quiet`, `-d/--debug`, `-y/--yes`
- `list`/`new --dry-run`의 `--format table|plain|json` 출력 (비TTY 기본값은 `plain`)
- 문서화된 종료 코드: 0/1/2/3/4/5
- 덮어쓰기 확인 프롬프트(TTY)와 `--force`/`--yes`/`--no-input` 처리
- 서브커맨드 도움말의 전체 실행 경로·예시·문서 링크
- 생성 프로젝트의 `--version` 지원과 `-X main.version` 주입
- `task lint`, `task vuln`, `task coverage-check`, `task bench`
- CI: OS 매트릭스(ubuntu/windows/macos), `govulncheck`, gitleaks, 커버리지 임계값(85%)
- 릴리스: 게시 전 테스트, `-trimpath`, SHA-256 체크섬, SLSA provenance, 릴리스 노트 자동 생성
- `CHANGELOG.md`, `.gitattributes`, 이슈/PR 템플릿, Dependabot 설정

### Changed

- 모듈 경로를 `github.com/wkqco33/wgen`으로 변경하고 메인 패키지를 `cmd/wgen`로 이동
  (`go install github.com/wkqco33/wgen/cmd/wgen@latest`로 `wgen` 바이너리 설치)
- `wcli`를 v0.2.3으로 업그레이드 (루트 및 모든 템플릿)
- 결과는 stdout, 진행·경고·오류는 stderr로 분리
- 템플릿 `go.mod`의 Go 버전을 저장소와 일치(1.26.1)

### Fixed

- `library` 템플릿이 `--module` 경로에 `github.com/`을 중복으로 붙이던 문제
- `--dry-run`이 출력 디렉터리를 실제로 생성하던 문제
- `--force`가 렌더링 실패 시 기존 디렉터리를 복구할 수 없게 삭제하던 문제 (백업·복원으로 변경)
- 오류 메시지가 중복 출력되던 문제
- 여분 위치 인자를 조용히 무시하던 문제
- `--version`이 하드코딩된 `0.1.0`을 출력하던 문제

### Removed

- 템플릿과 드리프트된 생성 예제 `super_cli/`
