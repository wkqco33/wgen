# AGENTS.md — Project Development Guide

This document is the **shared guide for every agent (human or LLM)** working in this repository.
Read it before changing code and follow the rules below.

---

## 1. Project Overview

- **wgen**: a unified CLI that generates Go, Python, C++, and Rust project templates.
  - Provides Go (`wcli`), Python (`wpycli`/`wpyconf`/`wpylog`), C++ (`wcppcli`), and Rust (`wrcli`) templates.
- **Language/tools**: Go 1.26+, [Task](https://taskfile.dev) build tool.
- **Core packages**:
  - `internal/cli/` — CLI command definitions (`new`, `list`) and the execution environment (`Env`).
  - `cmd/wgen/` — main package (`run`/exit code mapping).
  - `generator/` — template rendering, name validation, atomic generation logic.
  - `templates/` — template files embedded via `embed.FS`. Layout and rules follow
    [`docs/TEMPLATE_CONTRACT.md`](docs/TEMPLATE_CONTRACT.md).
    (`templates/<lang>/_common/` + `templates/<lang>/<template>/`)
  - `ai/` — the `wgen ai` planner that turns natural-language requests into a generation plan (Go templates only)
- **External dependency**: `github.com/wkqco33/wcli` (CLI library).

---

## 2. Development Principles: TDD (Test-Driven Development)

This project is **developed with TDD**. Do not write code first and attach tests later.

### TDD Cycle (Red → Green → Refactor)

1. **Red**: write a failing test first (express the feature/bug as a test).
2. **Green**: write the **minimum code** that makes the test pass.
3. **Refactor**: remove duplication, improve names, tidy structure. Tests must keep passing.

### Mandatory Rules

- **Feature additions/bug fixes are committed together with tests.** Code changes without tests are not allowed.
- **Write the test first** and confirm it fails before implementing.
- `task test` (the full unit suite) must pass before every commit.
- Core logic in `generator/` (validation, generation, cleanup) **must be protected by tests**.

---

## 3. How to Run Tests

```bash
task test            # unit tests (ignore cache, -count=1)
task test-race       # include data race detection
task test-watch      # auto re-run on file change (requires watchexec)
task coverage        # coverage measurement + summary (coverage.out)
task coverage-check  # verify coverage threshold (85%)
task coverage-html   # generate HTML report (coverage.html)
task lint            # gofmt + go vet
task vuln            # govulncheck (separate installation required)
task bench           # generation performance benchmark
task smoke           # go build verification of generated Go templates (-tags=smoke)
```

- **While developing**: keep `task test-watch` running to auto-verify each edit.
- **Before committing**: confirm `task test` + `task smoke` pass.
- **Coverage check**: use `task coverage` to review per-package coverage.

---

## 4. Test Authoring Conventions

### File/Function Naming

- Test files are `*_test.go`, placed in the **same package** as the source under test.
  - e.g. `generator/generator.go` → `generator/generator_test.go`
- Test functions follow `Test<Subject>_<Scenario>`.
  - e.g. `TestValidateProjectAndModuleName_InvalidProjectName`
- **Table-driven tests** are the default (inputs/expectations as a slice of structs).
- Split sub-scenarios with `t.Run(name, ...)`.

### Assertion Style

- `t.Fatalf`/`t.Errorf` must print **both the actual and expected values**.
  - e.g. `t.Fatalf("expected %q, got %q", want, got)`
- Assert error messages with `strings.Contains` on the **key phrase** only.
  - Avoid brittle equality comparisons against the full message.

### Isolation

- Tests that touch the filesystem must use `t.TempDir()`, and if they use `os.Chdir` they must restore it with `t.Cleanup`.
- Tests that change global state (e.g. `renderTemplatesFunc`) must restore it with `t.Cleanup`.
- Tests requiring the network or external tools skip explicitly with `t.Skip`.

### Example

```go
func TestSomething_Scenario(t *testing.T) {
    tests := []struct {
        name  string
        input string
        want  string
    }{
        {name: "valid", input: "my-cli", want: ""},
        {name: "invalid", input: "My App", want: "공백 문자가 포함"},
    }
    for _, tc := range tests {
        t.Run(tc.name, func(t *testing.T) {
            err := DoSomething(tc.input)
            if tc.want == "" {
                if err != nil {
                    t.Fatalf("unexpected error: %v", err)
                }
                return
            }
            if err == nil || !strings.Contains(err.Error(), tc.want) {
                t.Fatalf("expected error containing %q, got %v", tc.want, err)
            }
        })
    }
}
```

---

## 5. Per-Package Test Guide

### `generator/`

Core logic, so it gets **the highest testing priority**.

- `ValidateProjectAndModuleName` / `Resolve` — valid/invalid name cases, error messages, typed errors (`UsageError`).
- `Generate` — output structure on success, temp directory cleanup on failure, existing directory preserved on `--force` failure (atomicity).
- `DryRun` — produces the same file list as a real generation without modifying the filesystem.
- `planFiles` — the single plan source shared by dry-run and real generation. Includes the SQLite skip rule.
- `Templates` / `TemplateNamesCSV` — catalog integrity.
- `template_contract_test.go` — template contract (version injectable, Go and wcli versions in `templates/*/go.mod.tmpl` match the root `go.mod`).
- `benchmark_test.go` — detects generation performance regressions.
- `smoke_build_test.go` — `//go:build smoke` tag. Verifies generated templates actually compile.

### `internal/cli/`

- Verify command structure (`Use`, `Short`, registered flags and shorthands).
- Execution paths: errors on missing arguments/validation failure, `list` output content.
- Output is injected through `Env` (`internal/cli/env.go`). `Env.Stdout` is for results, `Env.Stderr` for progress, warnings, and errors.
  Tests inject buffers and a `strings.Reader` via `newTestEnv()`, and build interactive paths with `interactive("y\n")`.
  Terminal detection uses `isTerminalFD` (ioctl), so `/dev/null` is not mistaken for a TTY.
- Verify error types (`generator.UsageError`, etc.) with `errors.As`. Do not compare message strings alone.

### Main (`cmd/wgen/main.go`)

- `run(args, stdout, stderr)` returns the exit code. Update tests whenever the exit code table changes.
- `cmd/wgen/docs_drift_test.go` — fails when the README flag documentation and `task help` drift from the actual flag list.

### `templates/`

- Template files themselves are embedded via `embed.FS`. Template syntax errors are caught by
  `generator` rendering tests/smoke tests.
- When bumping dependencies or the Go version, update the root `go.mod` and `templates/*/go.mod.tmpl` **together**
  (the contract test enforces this).

---

## 6. Coverage Criteria

- **Goal**: keep core logic coverage high for the `generator/` and `cmd/` packages.
- **Minimum bar**: newly added code must be **covered by tests**.
  (New code with low coverage is a review finding.)
- Check with `task coverage` and confirm key branches (including error paths) are not missing.

---

## 7. Commit Rules

- **One logical change = one commit**. Commit tests and implementation together.
- Commit messages use an English Conventional Commits prefix plus a Korean summary (e.g. `fix(generator): ...`).
- Pre-commit checklist:
  - [ ] `task test` passes
  - [ ] `task coverage-check` passes (total coverage 85% or higher)
  - [ ] `task smoke` passes (when template logic changed)
  - [ ] `task lint` reports no warnings (gofmt + go vet)
  - [ ] `README.md` and `CHANGELOG.md` updated if flags, exit codes, or output formats changed

---

## 8. Security and Repository Hygiene

- Never put API keys, tokens, passwords, personal data, or private keys in code, templates, tests, or commits.
- Do not commit `.env`, key files, binaries, or release archives. Generated example binaries are not distributed with the source.
- Keep path validation and atomicity in file delete/overwrite features, and test the related failure paths.
- After dependency changes, run `go mod verify`, `go vet ./...`, and `task test`.
- Report security vulnerabilities via the `SECURITY.md` process, not public issues.

## 9. Documentation and Quality Gates

- When changing user-facing behavior, flags, or the template list, update `README.md` and the relevant template READMEs together.
- Comments explain only reasons and constraints not visible in the code. Do not add verbose comments that restate the implementation or record the work process. Comments are written in English.
- Apply `gofmt` to Go code and run the following before committing.

```bash
gofmt -w .
go mod verify
go vet ./...
task test
task test-race
task coverage-check
```

- `task smoke` must also pass when template or generation logic changes.
- Before a release, finalize `CHANGELOG.md`'s `Unreleased` section into a version section.
  Release notes are generated from that section, falling back to the tag message if missing (`CONTRIBUTING.md` release procedure).
- Releases provide platform archives and SHA-256 checksums matching `ppm.json`'s `bin_name`, and
  publish build provenance alongside them. The release pipeline runs the tests on the tag commit first.

## 10. CLI Contract (Check Before Changing)

- **Output streams**: results to stdout; progress, warnings, errors, and profiles to stderr. Follow this rule when adding messages.
- **Exit codes**: 0 success / 1 general / 2 usage·validation / 3 conflict / 4 external tool / 5 input required.
  Express new errors with `generator`'s typed errors (`UsageError`, `ConflictError`, `ExternalError`).
- **Destructive operations**: overwrites ask for confirmation on a TTY, and fail on a non-TTY without `--force`/`--yes`.
  Prompts appear only when `Env.canPrompt()` (TTY and not `--no-input`) and use `rich.FConfirm` with stderr/stdin.
- **Machine-readable output**: `--format plain|json` always writes to stdout only. Update the README when the JSON schema changes.
- **Compatibility**: keep flags and subcommands additive. Add a deprecation warning before removing or renaming.

## 11. Cautions

- **The `smoke` tests are slow**: they fetch dependencies over the network and run `go build`.
  They cover the Go template matrix only; validate Python, C++, and Rust templates with
  `wgen new ... --dry-run` and the rendering tests.
  Run them only when changing template/generation logic, not on every commit.
- **sqlite case**: the smoke test skips with `t.Skip` when `CGO_ENABLED=0`, `gcc` is missing, or on Windows. (Intended behavior.)
- **`fyne` template**: excluded from the smoke matrix because the GUI build needs system headers (X11/OpenGL).
- **`.tmpl` files in `templates/`**: Go `text/template` syntax. After editing, always verify with `task smoke` that the generated output compiles.
- **Global state**: `rich.NoColor` is set by the root `--no-color`. Restore it with `t.Cleanup` if a test changes it.

---

## 12. Checklist When Starting Work

1. Check the working tree with `git status`.
2. Confirm the current tests all pass with `task test` (the Green baseline).
3. Express the feature/bug as a test first (Red).
4. Minimal implementation (Green) → refactoring (Refactor).
5. Run `task test` + `task coverage-check` (+ `task smoke` when needed) and commit after they pass.
