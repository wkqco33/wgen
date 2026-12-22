package cli

import (
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/wkqco33/wgen/generator"
)

func TestListCmd_Structure(t *testing.T) {
	cmd := ListCmd(NewEnv(io.Discard, io.Discard, nil))

	if cmd.Use != "list" {
		t.Fatalf("expected Use %q, got %q", "list", cmd.Use)
	}
	if cmd.Short == "" {
		t.Fatal("expected non-empty Short description")
	}
	names := make(map[string]bool)
	for _, f := range cmd.Flags().All() {
		names[f.Name] = true
	}
	if !names["format"] {
		t.Fatalf("expected --format flag, got %v", names)
	}
}

func TestListCmd_DefaultFormatIsPlainWhenNotTerminal(t *testing.T) {
	te := newTestEnv(t)

	if err := te.run(t, listSub, "list"); err != nil {
		t.Fatalf("list 실행 실패: %v", err)
	}
	for _, name := range []string{"minimal", "full", "gin", "fiber", "echo", "fyne", "library"} {
		if !strings.Contains(te.Stdout.String(), name) {
			t.Fatalf("expected list output to contain %q, got:\n%s", name, te.Stdout.String())
		}
	}
	if strings.Contains(te.Stdout.String(), "\x1b[") {
		t.Fatalf("expected no ANSI escape in non-terminal output, got:\n%q", te.Stdout.String())
	}
	if strings.Contains(te.Stdout.String(), "│") || strings.Contains(te.Stdout.String(), "+--") {
		t.Fatalf("expected plain output without box drawing, got:\n%s", te.Stdout.String())
	}
	if te.Stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got:\n%s", te.Stderr.String())
	}
}

func TestListCmd_JSONFormatSchema(t *testing.T) {
	te := newTestEnv(t)

	if err := te.run(t, listSub, "list", "--format", "json"); err != nil {
		t.Fatalf("list --format json 실행 실패: %v", err)
	}

	var got templateList
	if err := json.Unmarshal(te.Stdout.Bytes(), &got); err != nil {
		t.Fatalf("expected valid JSON, got %q: %v", te.Stdout.String(), err)
	}
	if len(got.Templates) != len(generator.Templates()) {
		t.Fatalf("expected %d templates, got %d", len(generator.Templates()), len(got.Templates))
	}
	want := make(map[string]bool)
	for _, meta := range generator.Templates() {
		want[meta.ID()] = true
	}
	for _, info := range got.Templates {
		if !want[info.ID] {
			t.Fatalf("unexpected template %q in JSON output", info.ID)
		}
		if info.Desc == "" {
			t.Fatalf("expected non-empty description for %q", info.Name)
		}
	}
}

func TestListCmd_TableFormatHasBoxDrawing(t *testing.T) {
	te := newTestEnv(t)

	if err := te.run(t, listSub, "list", "--format", "table"); err != nil {
		t.Fatalf("list --format table 실행 실패: %v", err)
	}
	if !strings.Contains(te.Stdout.String(), "템플릿") {
		t.Fatalf("expected table header, got:\n%s", te.Stdout.String())
	}
}

func TestListCmd_UnknownFormatRejected(t *testing.T) {
	te := newTestEnv(t)

	err := te.run(t, listSub, "list", "--format", "yaml")
	var usageErr *generator.UsageError
	if !errors.As(err, &usageErr) {
		t.Fatalf("expected *UsageError, got %T: %v", err, err)
	}
}
