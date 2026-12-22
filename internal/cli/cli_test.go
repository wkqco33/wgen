package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wkqco33/wcli"
)

// testEnv 실행 환경과 출력 버퍼를 묶어 커맨드 실행을 돕는다.
type testEnv struct {
	Env    *Env
	Stdout *bytes.Buffer
	Stderr *bytes.Buffer
}

// newTestEnv 비TTY(파이프) 환경을 기본으로 만든다.
func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	var stdout, stderr bytes.Buffer
	env := NewEnv(&stdout, &stderr, strings.NewReader(""))
	env.ConfigPath = filepath.Join(t.TempDir(), "config.yaml")
	return &testEnv{
		Env:    env,
		Stdout: &stdout,
		Stderr: &stderr,
	}
}

// interactive 테스트 환경을 대화형(TTY)으로 바꾸고 stdin을 주입한다.
func (te *testEnv) interactive(input string) *testEnv {
	te.Env.Interactive = true
	te.Env.Stdin = strings.NewReader(input)
	return te
}

// run 커맨드를 격리된 루트에 붙여 실행한다.
func (te *testEnv) run(t *testing.T, newSub func(*Env) *wcli.Command, args ...string) error {
	t.Helper()

	root := &wcli.Command{
		Use:           "wgen",
		OutWriter:     te.Stdout,
		ErrWriter:     te.Stderr,
		SilenceErrors: true,
	}
	root.AddCommand(newSub(te.Env))
	return root.Execute(args)
}

// listSub ListCmd를 run 팩토리 시그니처에 맞춘다.
func listSub(env *Env) *wcli.Command { return ListCmd(env) }

// chdirTemp 테스트를 임시 디렉토리로 이동하고 종료 시 원복한다.
func chdirTemp(t *testing.T) string {
	t.Helper()

	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd failed: %v", err)
	}
	tmp := t.TempDir()
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("chdir failed: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(cwd) })
	return tmp
}
