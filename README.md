# wgen

Go·Python·C++·Rust 프로젝트 템플릿을 하나의 CLI로 생성하는 통합 생성기입니다.
언어별 사내 라이브러리(`wcli`, `wpycli`/`wpyconf`/`wpylog`, `wcppcli`, `wrcli`)를 기본 의존성으로 넣은 스캐폴드를 만듭니다.

| 언어 | CLI 라이브러리 | 템플릿 |
| --- | --- | --- |
| `go` | [`wcli`](https://github.com/wkqco33/wcli) | `minimal` `full` `gin` `fiber` `echo` `fyne` `library` |
| `py` | [`wpycli`](https://pypi.org/project/wpycli/) + `wpyconf` + `wpylog` | `cli` `gui` `server` (+ `--grpc`, `--sqlite`) |
| `cpp` | [`wcppcli`](https://github.com/wkqco33/wcppcli) | `cli` `gui-qt` `gui-sdl2` `gui-imgui` `gui-package` `gui-minimal` `library` |
| `rs` | [`wrcli`](https://crates.io/crates/wrcli) | `cli` `library` |

- 패키지 메타데이터: [`ppm.json`](ppm.json)
- 기여 방법: [`CONTRIBUTING.md`](CONTRIBUTING.md)
- 보안 신고: [`SECURITY.md`](SECURITY.md)
- 라이선스: [`LICENSE`](LICENSE)

## 설치

### ppm

```bash
ppm install wkqco33/wgen
```

릴리스 아카이브마다 `.sha256` 체크섬 파일이 함께 제공됩니다. 운영 환경에서는 패키지 관리자의 무결성 검증을 활성화하세요.

### go install

```bash
go install github.com/wkqco33/wgen/cmd/wgen@latest
```

메인 패키지는 `cmd/wgen`에 있으므로 위 경로로 설치하면 바이너리 이름이 `wgen`가 된다.

> `wtemp` 시절(`0.3.x` 이하) 릴리스는 모듈 경로가 저장소 URL과 달라 `go install`이 실패하고 메인 패키지가 루트에 있었다. `v0.1.0`부터 위 명령이 동작한다.

### 직접 빌드

```bash
git clone https://github.com/wkqco33/wgen.git
cd wgen
task install
```

## 출력 규칙

결과는 stdout, 진행·경고·오류·프로파일은 stderr로 출력한다.
파이프·CI에서 결과만 받아 쓰려면 stdout을 그대로 사용한다.

```bash
# 생성될 파일 목록만 받기 (헤더/안내는 stderr)
wgen new myapp -t minimal --dry-run | while read -r f; do echo "check $f"; done
```

`wgen --version`은 릴리스 빌드 시 `-ldflags "-X main.version=<tag>"`로 주입된 값을 출력한다.

## 기본 확인 명령

```bash
go run ./cmd/wgen --help
go run ./cmd/wgen list
task help
```

## 명령

| 명령 | 설명 |
| --- | --- |
| `wgen new` | 프로젝트 생성 |
| `wgen list` | 템플릿 목록 출력 (`--lang`, `--format`) |
| `wgen ai` | 자연어 요청으로 템플릿 생성 계획 수립·생성 (go, py, cpp, rs) |
| `wgen config` | 설정 파일 관리 (`init` · `path` · `show` · `set` · `unset` · `validate`) |
| `wgen completion` | 셸 자동 완성 스크립트 생성 (`bash` · `zsh` · `fish` · `powershell`) |

## 사용법

```bash
# 템플릿 목록
wgen list

# 프로젝트 생성 (언어별 기본 템플릿: go/full, py/cli, cpp/cli, rs/cli)
wgen new <project-name>

# 템플릿 지정 ("<lang>/<template>" 또는 --lang + -t)
wgen new <project-name> -t go/minimal
wgen new <project-name> --lang go --template gin
wgen new <project-name> --lang py -t server --grpc --sqlite
wgen new <project-name> --lang cpp -t gui-qt --license mit --ci
wgen new <project-name> --lang rs -t cli

# 언어별 템플릿 목록
wgen list --lang py

# Go 모듈 경로 지정 (기본값: 프로젝트 이름)
wgen new <project-name> --module github.com/user/<project-name>

# 대상 디렉토리가 이미 존재해도 덮어쓰기
wgen new <project-name> --force

# 생성 위치 지정
wgen new <project-name> -o ./sub/dir

# 실제 생성 없이 생성될 파일 목록만 미리 보기
wgen new <project-name> --dry-run
wgen new <project-name> --dry-run --format json

# 생성 후 git 저장소 초기화
wgen new <project-name> --git

# SQLite + GORM 포함 생성
wgen new <project-name> --sqlite
wgen new <project-name> --sqlite -t gin

# 생성 단계별 성능 측정
wgen new <project-name> --lang go -t library --profile

# 셸 자동 완성 스크립트 생성
wgen completion bash
```

`--profile`을 사용하면 생성 단계 시간(`render`, `postprocess`, `total`)이 stderr로 출력된다.

### 플래그

전역 플래그는 서브커맨드 앞뒤 어디에나 쓸 수 있다. (`wgen --quiet new app`)

| 플래그 | 단축 | 대상 | 설명 |
| --- | --- | --- | --- |
| `--lang` | | `new`, `list`, `ai` | 대상 언어 `go` · `py` · `cpp` · `rs` (기본값: `go`) |
| `--template` | `-t` | `new` | 템플릿 이름 또는 `<lang>/<template>` (기본값: 언어별 기본값) |
| `--sqlite` | | `new`, `ai` | SQLite 지원 추가 (go, py) |
| `--grpc` | | `new`, `ai` | gRPC 지원 추가 (py) |
| `--package` | | `new` | Python 패키지 이름 (기본값: 프로젝트 이름에서 파생) |
| `--description` | | `new` | 프로젝트 설명 |
| `--author` | | `new` | 저작자 (기본값: `git config user.name`) |
| `--cpp-standard` | | `new` | C++ 표준 `17` · `20` · `23` (기본값: `20`) |
| `--pkg-manager` | | `new` | C++ 패키지 매니저 `vcpkg` · `conan` · `none` (기본값: `vcpkg`) |
| `--license` | | `new` | 라이선스 `mit` · `apache-2.0` |
| `--ci` | | `new` | CI 워크플로 파일 포함 |
| `--llm` | | `new` | `LLM_client` 연동 코드 포함 (cpp) |
| `--wcppcli` | | `new` | `wcppcli` 연동 코드 포함 (cpp, 기본값 `true`) |
| `--profile` | | `new` | 생성 단계별 성능 프로파일 출력 |
| `--module` | | `new`, `ai` | Go 모듈 경로 (기본값: 프로젝트 이름) |
| `--name` | | `ai` | 프로젝트 이름을 직접 지정 |
| `--provider` | | `ai` | AI provider를 덮어쓰기 (`ollama` · `openai` · `openai-compatible` · `azure`) |
| `--model` | | `ai` | AI 모델을 덮어쓰기 |
| `--force` | `-f` | `new` | 대상이 이미 존재해도 확인 없이 덮어쓰기 |
| `--output` | `-o` | `new`, `ai` | 생성 위치 (기본값: 현재 디렉토리) |
| `--dry-run` | `-n` | `new`, `ai` | 생성 없이 파일 목록·계획만 출력 |
| `--git` | | `new`, `ai` | 생성 후 git 저장소 초기화 |
| `--format` | | `new`, `list`, `ai` | 출력 형식 `table` · `plain` · `json` |
| `--no-color` | | 전역 | 색상 출력 사용 안 함 (`NO_COLOR` 환경변수도 동일) |
| `--no-input` | | 전역 | 대화형 입력 금지 (프롬프트가 필요하면 종료 코드 5로 실패) |
| `--quiet` | `-q` | 전역 | 진행 메시지 억제 (결과·오류는 유지) |
| `--debug` | `-d` | 전역 | 추가 진단 메시지 출력 |
| `--config` | | 전역 | 설정 파일 경로 |
| `--yes` | `-y` | 전역 | 확인 프롬프트에 자동으로 yes |
| `--help` | `-h` | 전역 | 도움말 |
| `--version` | | 전역 | 버전 출력 |

### 출력 스트림

- **stdout**: 결과 (템플릿 목록, dry-run 파일 목록, JSON)
- **stderr**: 진행·경고·안내·오류·프로파일

파이프·CI에서는 stdout이 터미널이 아니면 `--format` 기본값이 `plain`이 된다.

```bash
wgen list --format json | jq -r '.templates[].id'
wgen new myapp --dry-run | while read -r f; do echo "check $f"; done
```

### 종료 코드

| 코드 | 의미 |
| --- | --- |
| 0 | 성공 (사용자가 프롬프트에서 취소한 경우 포함) |
| 1 | 일반·내부 오류 |
| 2 | 사용법·입력 검증 오류 (인자 누락, 잘못된 이름/템플릿/플래그) |
| 3 | 대상 경로 충돌 |
| 4 | 외부 도구(git)·AI provider 실행 실패 |
| 5 | 비대화형 환경에서 확인 입력이 필요 |

### 덮어쓰기 확인

대상 디렉토리가 이미 존재하면 덮어쓸지 확인한다.

- TTY: `y/N` 프롬프트로 확인 (기본값 N)
- 비TTY(파이프·CI): `--force` 또는 `--yes` 없이는 종료 코드 5로 실패
- `--no-input`을 주면 프롬프트를 띄우지 않고 같은 방식으로 실패
- 확인 후 교체는 원자적으로 수행되며, 생성이 실패하면 기존 디렉토리가 복원된다

## 템플릿 목록

템플릿 ID/설명의 기준은 `wgen list` 출력이다. 템플릿 ID는 `<lang>/<template>` 형식이다.
`--format plain`은 `ID<TAB>설명`, `--format json`은 `{"templates":[...]}` 형태의 JSON 한 줄이다.
JSON 항목은 `id`, `lang`, `name`, `desc`, `sqlite`, `grpc`, `license`, `ci`, `llm`,
`wcppcli`, `cpp_standard`, `pkg_manager` 필드를 가진다.
`new --dry-run --format json`은 `project`, `lang`, `template`, `module`, `sqlite`, `files`와
해당 템플릿이 지원하는 옵션(`grpc`, `description`, `package_name`, `license`, `ci`,
`cpp_standard`, `pkg_manager`)을 함께 출력한다.

현재 템플릿:

- `go/minimal` — Go 루트 커맨드만 있는 최소 구조
- `go/full` — Go 서브커맨드 + wcli 설정이 포함된 전체 구조 (기본값)
- `go/gin` — Go CLI + Gin 웹서버 (REST API 스켈레톤)
- `go/fiber` — Go CLI + Fiber 웹서버 (REST API 스켈레톤)
- `go/echo` — Go CLI + Echo 웹서버 (REST API 스켈레톤)
- `go/fyne` — Go CLI + Fyne GUI 앱
- `go/library` — Go 라이브러리 스켈레톤
- `py/cli` — Python CLI (wpycli + wpyconf + wpylog, 기본값)
- `py/gui` — Python GUI (PySide6 + wpyconf + wpylog)
- `py/server` — Python API 서버 (FastAPI + wpyconf + wpylog)
- `cpp/cli` — C++ CLI (wcppcli + CMakePresets, 기본값)
- `cpp/gui-qt` — C++ Qt GUI
- `cpp/gui-sdl2` — C++ SDL2 GUI
- `cpp/gui-imgui` — C++ Dear ImGui GUI
- `cpp/gui-package` — C++ GUI 패키지 모드
- `cpp/gui-minimal` — C++ 최소 GUI 스캐폴드
- `cpp/library` — C++ 라이브러리 (static/shared/header-only)
- `rs/cli` — Rust CLI (wrcli, 기본값)
- `rs/library` — Rust 라이브러리

## AI 기반 생성

기본 provider는 로컬 Ollama입니다. 먼저 Ollama가 실행 중이고 모델이 설치되어 있는지 확인하세요.

```bash
ollama pull deepseek-v4.1-flash:1214-cloud
wgen ai "Gin 기반 SQLite TODO REST API"
```

AI 설정은 플랫폼별 기본 설정 경로에 저장합니다.

```bash
wgen config init
wgen config path
wgen config show
wgen config set ai.model deepseek-v4.1-flash:1214-cloud
wgen config set ai.provider ollama
```

설정 파일은 YAML 형식이며 기본 경로는 운영체제별 사용자 설정 디렉터리의
`wgen/config.yaml`입니다. `--config` 또는 `WGEN_CONFIG`로 경로를 바꿀 수 있습니다.
`WTEMP_CONFIG`는 deprecated 별칭으로 계속 지원합니다.

지원 provider는 `ollama`, `openai`, `openai-compatible`, `azure`입니다.
API 키를 사용하는 provider의 키는 `config show`에서 마스킹됩니다.
환경변수는 `WGEN_AI_PROVIDER`, `WGEN_AI_MODEL`, `WGEN_AI_BASE_URL`, `WGEN_AI_TIMEOUT`,
`WGEN_AI_MAX_RETRIES`, `WGEN_AI_ENDPOINT`, `WGEN_AI_API_VERSION`, `WGEN_AI_API_KEY`로
설정 파일을 덮어쓸 수 있습니다. 기존 `WTEMP_*` 이름은 deprecated 경고와 함께 계속 동작합니다.
`generation.default_template`에는 `go/full` 같은 템플릿 ID나 유일한 이름(`full`, `minimal` 등)을
지정할 수 있고, 언어를 생략한 이름은 기존 기본값인 `go` 템플릿으로 해석됩니다.
`wgen new`는 `-t`/`--template`이 없으면 `generation.default_template`을, `-o`가 없으면
`generation.default_output`을 기본값으로 사용합니다. `--lang`이 기본 템플릿의 언어와 다른 경우 해당 언어의 기본 템플릿을 사용합니다. `generation.git`은 `--git` 미지정 시,
`generation.confirm: false`는 `--yes` 미지정 시 확인 프롬프트 생략으로 적용됩니다.
명령행 플래그가 항상 설정값보다 우선합니다.

```bash
wgen config set ai.provider openai
wgen config set ai.model gpt-4o-mini
wgen config set ai.api_key "$OPENAI_API_KEY"
wgen ai "작은 Go CLI 도구" --dry-run
```

`wgen list --format json`은 템플릿별 지원 옵션(`sqlite`, `grpc`, `license`, `ci`, `llm`,
`wcppcli`, `cpp_standard`, `pkg_manager`)을 함께 출력합니다.

`wgen ai`는 자연어 요청을 기존 템플릿 선택 계획으로 변환하고, 실제 파일 생성은
generator의 검증 및 원자적 생성 경로를 사용합니다. 계획의 템플릿은 `go/gin`,
`py/server`, `cpp/cli`, `rs/cli` 같은 정규화된 `<lang>/<template>` ID로 기록됩니다.
Go 템플릿은 `module_name`이 필요하고, 다른 언어는 비워 둘 수 있습니다.
provider 통신 실패는 종료 코드 4, 모델이 만든 계획의 파싱·검증 실패는 종료 코드 2로 분류됩니다.

```bash
wgen ai "FastAPI 서버"
wgen ai "Python CLI" --lang py --grpc
wgen ai "Qt GUI 앱" --lang cpp --license mit --ci
wgen ai "Rust 라이브러리" --lang rs -t library
```

`--name`, `--module`, `--lang`, `--provider`, `--model`, `--output`, `--sqlite`, `--grpc`,
`--dry-run`, `--git`, `--format json`으로 계획과 생성을 덮어쓸 수 있습니다.
지원하지 않는 옵션을 계획에 넣으면 생성 전에 검증 오류로 거부됩니다.

## `--sqlite`·`--grpc` 옵션

- `--sqlite`는 `go/minimal`, `go/full`, `go/gin`, `go/fiber`, `go/echo`와
  `py/cli`, `py/gui`, `py/server`에서 실제 코드·의존성에 반영된다.
- 지원하지 않는 템플릿(`go/fyne`, `go/library`, cpp·rs 전체)에 지정하면 경고가 출력되고 무시된다.
- `--grpc`는 `py/cli`, `py/gui`, `py/server`에서만 지원한다.
- Go SQLite 드라이버(`gorm.io/driver/sqlite`)는 CGO가 필요하므로 `gcc`가 설치되어 있어야 한다.

## 생성 후 시작

```bash
# Go
wgen new my-tool
cd my-tool && go mod tidy && go build . && ./my-tool --help

# Python · C++ · Rust
wgen new my-app --lang py -t cli
wgen new my-app --lang cpp -t cli
wgen new my-app --lang rs -t cli
```

사용한 언어의 사내 라이브러리(`wcli`, `wpycli`/`wpyconf`/`wpylog`, `wcppcli`, `wrcli`)를 기본 의존성으로 사용한다.

## 빌드

[Task](https://taskfile.dev)를 빌드 도구로 사용한다.

```bash
task           # 사용 가능한 태스크 목록 출력
task build     # 로컬 빌드
task install   # 빌드 후 ~/.local/bin 에 설치
task release   # 전체 플랫폼 릴리스 빌드 (dist/)
task test            # 단위 테스트 실행
task test-race       # 데이터 레이스 탐지 포함
task lint            # gofmt + go vet
task coverage-check  # 커버리지 임계값(85%) 검증
task vuln            # govulncheck (별도 설치 필요)
task bench           # 생성 성능 벤치마크
task smoke           # 생성된 Go 템플릿의 go build 검증
task clean           # 빌드 산출물 삭제
task uninstall
task help            # wgen 사용법 출력 (바이너리 --help 기반)
```

## 개발 (TDD)

이 프로젝트는 **TDD(Test-Driven Development)** 방식으로 개발한다.
에이전트/개발자를 위한 상세 규칙은 [`AGENTS.md`](AGENTS.md)를 참고한다.

```bash
task test          # 단위 테스트 (캐시 무시)
task test-race     # 데이터 레이스 탐지 포함
task test-watch    # 파일 변경 시 자동 재실행 (watchexec 필요)
task coverage      # 커버리지 측정 + 요약 (coverage.out)
task coverage-check # 커버리지 임계값(85%) 검증
task coverage-html # HTML 리포트 생성 (coverage.html)
task lint          # gofmt + go vet
task vuln          # 알려진 취약점 검사
```

- 기능 추가/버그 수정은 **테스트를 먼저 작성**하고(Red), 최소 구현(Green), 리팩터링(Refactor) 순서로 진행한다.
- 커밋 전 `task test`가 통과해야 하며, 템플릿/생성 로직 변경 시 `task smoke`도 확인한다.
- 템플릿 계약 테스트가 `templates/*/go.mod.tmpl`의 Go/wcli 버전을 루트 `go.mod`와 대조하고,
  README·`task help` 드리프트도 테스트로 감지한다.
- 커버리지 임계값은 85%이며, 집계는 Go 툴체인에 따라 다르다(go.mod의 Go 버전 기준).

## 스모크 검증

핵심 Go 템플릿 생성 후 `go build ./...` 컴파일 가능 여부를 자동 검증한다.

- 커버리지: `minimal/full` 기본 + sqlite on/off, `gin`/`fiber`/`echo` 기본, `library` 기본,
  `--module` 경로 지정 케이스(`full`, `library`)
- `fyne`은 GUI 빌드에 X11/OpenGL 등 시스템 헤더가 필요해 스모크 매트릭스에서 제외(수동 빌드로 확인)
- sqlite 케이스는 `CGO_ENABLED=0`, `gcc` 미설치, windows 환경에서 skip 사유를 명시
- 각 케이스는 `t.TempDir()`를 사용해 생성 산출물을 자동 정리

```bash
task smoke
# 또는
go test -tags=smoke ./generator -run TestSmokeGeneratedTemplatesBuild -count=1
```

## 성능 측정

생성 경로는 서브밀리초 수준이며, 회귀 감지를 위해 벤치마크를 둔다.

```bash
task bench

# 단계별 시간을 포함한 수동 측정
go build -o ./wgen ./cmd/wgen
./wgen new perf-lib --lang go -t library --profile
```

측정된 기준값(로컬):

- `--profile`(CLI 전체): total 234~594µs / render 193~520µs
- `task bench`(`library`): 약 191µs/op (`full` 약 226µs/op, `minimal` 약 115µs/op)

실제 지연의 대부분은 생성 후 사용자가 실행하는 `go mod tidy`(네트워크)에 있으므로,
생성 경로는 벤치마크로 회귀만 감시하고 렌더링 병렬화 같은 최적화는 하지 않는다.
