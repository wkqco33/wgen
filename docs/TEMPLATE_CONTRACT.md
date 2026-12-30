# 템플릿 계약 (TEMPLATE_CONTRACT)

`wgen`은 언어별 템플릿을 임베드 파일시스템(`templates/embed.go`)에서 읽어 렌더링한다.
새 템플릿을 추가하거나 기존 템플릿을 고칠 때는 이 계약을 따른다.

## 디렉토리 레이아웃

```text
templates/
  <lang>/_common/          # 해당 언어의 모든 템플릿이 공유하는 파일
  <lang>/<template>/       # 템플릿 전용 파일 (같은 상대 경로면 _common을 덮어쓴다)
```

- `<lang>`: `go`, `py`, `cpp`, `rs`
- `<template>`: `generator/generator.go`의 `templateCatalog`에 등록된 이름
  (`go`는 `minimal`·`full`·`gin`·`fiber`·`echo`·`fyne`·`library`,
  `py`는 `cli`·`gui`·`server`,
  `cpp`는 `cli`·`gui-qt`·`gui-sdl2`·`gui-imgui`·`gui-package`·`gui-minimal`·`library`,
  `rs`는 `cli`·`library`)

## 파일 이름 규칙

| 규칙 | 결과 |
| --- | --- |
| `main.go.tmpl` | `text/template`으로 렌더링해 `main.go` 생성 |
| `main.go` (`.tmpl` 없음) | 내용을 그대로 복사 (템플릿 문법 해석 안 함) |
| `.gitignore.tmpl`, `.github/workflows/ci.yml.tmpl` | 점으로 시작하는 이름도 그대로 지원 (`//go:embed all:...`) |
| `gitignore.tmpl` (레거시) | `.gitignore`로 매핑 |
| 이름이 `_`로 시작하는 파일·디렉토리 | 무시 (공용 조각, 자리표시자) |

## 조건부 파일

파일 전체를 `{{if .옵션}}...{{end}}`로 감싸면 옵션이 꺼졌을 때 렌더 결과가 비어
**해당 파일은 생성되지 않는다**.

```text
{{if .SQLITE}}from .db import Database
{{end}}...
```

`_common/`에 파일을 두고 템플릿별로 같은 경로의 파일로 덮어쓰는 방식도 쓸 수 있다.

## 렌더링 데이터 (`generator.TemplateData`)

모든 언어가 아래 평면 스키마 하나를 공유한다. Go 템플릿에서는 `{{.필드}}`로 쓴다.

| 필드 | 타입 | 의미 |
| --- | --- | --- |
| `ProjectName` | string | 사용자가 입력한 프로젝트 이름 (예: `my-app`) |
| `ModuleName` | string | Go 모듈 경로 (`--module` 또는 프로젝트 이름) |
| `PackageName` | string | Python 패키지 디렉토리 / Rust 크레이트 이름 (`-` → `_`) |
| `Lang` | string | `go` \| `py` \| `cpp` \| `rs` |
| `Template` | string | 템플릿 이름 (언어 제외) |
| `Description` | string | 프로젝트 설명 (기본: `<name> 프로젝트`) |
| `Author` | string | 저작자 (기본: `git config user.name`) |
| `Year` | int | 생성 연도 |
| `SQLite` | bool | SQLite 지원 (`go`, `py`) |
| `GRPC` | bool | gRPC 지원 (`py`) |
| `CPPStandard` | string | `17` \| `20` \| `23` |
| `PkgManager` | string | `vcpkg` \| `conan` \| `none` |
| `License` | string | `mit` \| `apache-2.0` \| `""` |
| `CI` | bool | CI 워크플로 포함 |
| `LLM` | bool | `LLM_client` 연동 코드 포함 |
| `Wcppcli` | bool | `wcppcli` 연동 코드 포함 (기본 `true`) |

## 템플릿 함수 (`FuncMap`)

| 함수 | 예 | 결과 |
| --- | --- | --- |
| `upper` | `{{upper .ProjectName}}` | `MY-APP` |
| `lower` | `{{lower .PackageName}}` | `my_app` |
| `pkgname` | `{{pkgname .ProjectName}}` | `my_app` |
| `pascal` | `{{pascal .ProjectName}}` | `MyApp` |
| `camel` | `{{camel .ProjectName}}` | `myApp` |
| `kebab` | `{{kebab .ProjectName}}` | `my-app` |

## 사내 라이브러리 사용 규칙

생성되는 프로젝트는 사내 라이브러리를 기본 의존성으로 사용한다.

| 언어 | 라이브러리 | 적용 범위 |
| --- | --- | --- |
| `go` | `github.com/wkqco33/wcli` v0.4.0 | 모든 CLI/웹/GUI 템플릿 (`library` 제외) |
| `py` | `wpycli` 0.3.4, `wpyconf`, `wpylog` (PyPI) | `cli`는 `wpycli` 포함, 전 템플릿 `wpyconf`+`wpylog` |
| `cpp` | `wcppcli` (FetchContent) | 모든 템플릿(`Wcppcli=true`), `library`는 테스트에서 사용 |
| `rs` | `wrcli` (crates.io 0.6) | `cli` 템플릿의 CLI 프레임워크 |

`go` 템플릿의 `go.mod.tmpl`은 루트 `go.mod`의 Go 버전·`wcli` 버전과 일치해야 한다
(`generator/template_contract_test.go`가 검사한다).

## 검증

```bash
go test ./...                                       # 템플릿 렌더링·계약 테스트
go run ./cmd/wgen list --lang py                    # 언어별 템플릿 ID 확인
go run ./cmd/wgen new demo --lang py -t server --grpc --sqlite --dry-run
go run ./cmd/wgen new demo --lang cpp -t cli --dry-run
go run ./cmd/wgen new demo --lang rs -t library --dry-run
```
