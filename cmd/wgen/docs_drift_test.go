package main

import (
	"io"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/wkqco33/wcli"
	"github.com/wkqco33/wgen/generator"
	"github.com/wkqco33/wgen/internal/cli"
)

// repoFile 저장소 루트의 파일을 읽는다(테스트는 패키지 디렉토리에서 실행된다).
func repoFile(t *testing.T, path string) string {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s failed: %v", path, err)
	}
	return string(content)
}

// TestReadme_DocumentsAllFlags README의 플래그 표가 실제 등록된 플래그를 모두 문서화한다.
func TestReadme_DocumentsAllFlags(t *testing.T) {
	readme := repoFile(t, "../../README.md")

	env := cli.NewEnv(io.Discard, io.Discard, strings.NewReader(""))
	root := newRootCmd(env)

	commands := []*wcli.Command{
		root,
		cli.NewCmd(env),
		cli.ListCmd(env),
		cli.AICmd(env),
		cli.ConfigCmd(env),
	}

	checked := 0
	for _, c := range commands {
		flagSets := []*wcli.FlagSet{c.Flags(), c.PersistentFlags()}
		for _, fs := range flagSets {
			for _, f := range fs.All() {
				checked++
				if !strings.Contains(readme, "--"+f.Name) {
					t.Errorf("README does not document --%s (command %q)", f.Name, c.Use)
				}
			}
		}
	}
	if checked == 0 {
		t.Fatal("no flags found")
	}
}

// TestReadme_DocumentsAllTemplates README가 통합 템플릿 카탈로그를 모두 안내한다.
func TestReadme_DocumentsAllTemplates(t *testing.T) {
	readme := repoFile(t, "../../README.md")

	metas := generator.Templates()
	if len(metas) == 0 {
		t.Fatal("template catalog is empty")
	}
	for _, meta := range metas {
		if !strings.Contains(readme, "`"+meta.ID()+"`") {
			t.Errorf("README does not document template %q", meta.ID())
		}
	}
	for _, lang := range generator.Languages() {
		if !strings.Contains(readme, "`"+lang+"`") {
			t.Errorf("README does not document language %q", lang)
		}
	}
}

// TestReadme_DocumentsAllCommands README가 루트 도움말에 나오는 모든 서브커맨드를 안내한다.
func TestReadme_DocumentsAllCommands(t *testing.T) {
	readme := repoFile(t, "../../README.md")
	stdout, _, code := runCLI("--help")
	if code != exitOK {
		t.Fatalf("expected exit code %d, got %d", exitOK, code)
	}

	const header = "Available Commands:"
	lines := strings.Split(stdout, "\n")
	start := -1
	for i, line := range lines {
		if strings.TrimSpace(line) == header {
			start = i + 1
			break
		}
	}
	if start < 0 {
		t.Fatalf("help output has no %q section:\n%s", header, stdout)
	}

	checked := 0
	for _, line := range lines[start:] {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			break
		}
		name := fields[0]
		checked++
		if !strings.Contains(readme, name) {
			t.Errorf("README does not document command %q", name)
		}
	}
	if checked == 0 {
		t.Fatal("no subcommands found in help output")
	}
}

// TestReadme_DocumentsListOptionFields README가 list JSON의 옵션 지원 필드를 모두 문서화한다.
func TestReadme_DocumentsListOptionFields(t *testing.T) {
	readme := repoFile(t, "../../README.md")
	typ := reflect.TypeOf(generator.OptionSupport{})
	for i := 0; i < typ.NumField(); i++ {
		key := strings.Split(typ.Field(i).Tag.Get("json"), ",")[0]
		if key == "" || key == "-" {
			continue
		}
		if !strings.Contains(readme, "`"+key+"`") {
			t.Errorf("README does not document list JSON option field %q", key)
		}
	}
}

// TestReadme_DocumentsExitCodes README가 문서화된 종료 코드를 모두 안내한다.
func TestReadme_DocumentsExitCodes(t *testing.T) {
	readme := repoFile(t, "../../README.md")
	if !strings.Contains(readme, "### 종료 코드") {
		t.Fatal("README is missing the exit code section")
	}
	for _, code := range []string{"0", "1", "2", "3", "4", "5"} {
		if !strings.Contains(readme, "| "+code+" |") {
			t.Errorf("README does not document exit code %s", code)
		}
	}
}

// TestTaskfileHelp_DelegatesToBinaryHelp task help는 플래그 표를 중복 정의하지 않고
// 바이너리 도움말을 단일 소스로 사용해야 한다.
func TestTaskfileHelp_DelegatesToBinaryHelp(t *testing.T) {
	taskfile := repoFile(t, "../../Taskfile.yml")

	for _, want := range []string{"go run ./cmd/wgen --help", "go run ./cmd/wgen new --help"} {
		if !strings.Contains(taskfile, want) {
			t.Fatalf("expected Taskfile help task to run %q", want)
		}
	}
	for _, duplicated := range []string{"--sqlite", "--dry-run", "--module", "--force"} {
		if strings.Contains(taskfile, duplicated) {
			t.Fatalf("Taskfile must not duplicate flag documentation (%s); use binary --help instead", duplicated)
		}
	}
}
