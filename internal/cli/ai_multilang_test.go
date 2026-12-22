package cli

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wkqco33/wgen/ai"
	"github.com/wkqco33/wgen/config"
	"github.com/wkqco33/wgen/generator"
)

// startAIPlanServer 주어진 계획 JSON을 단일 응답으로 돌려주는 provider 서버를 띄운다.
func startAIPlanServer(t *testing.T, planJSON string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		resp := map[string]any{
			"choices": []map[string]any{{
				"message": map[string]string{"role": "assistant", "content": planJSON},
			}},
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	t.Cleanup(server.Close)
	return server
}

// newAIEnv provider 서버를 가리키는 설정으로 테스트 환경을 만든다.
func newAIEnv(t *testing.T, baseURL string) *testEnv {
	t.Helper()
	root := t.TempDir()
	path := filepath.Join(root, "config.yaml")
	cfg := config.Defaults()
	cfg.AI.Provider = "openai-compatible"
	cfg.AI.BaseURL = baseURL
	cfg.AI.Model = "test-model"
	if err := config.Save(path, cfg); err != nil {
		t.Fatalf("save config failed: %v", err)
	}
	te := newTestEnv(t)
	te.Env.ConfigPath = path
	te.Env.Yes = true
	return te
}

func TestAICmd_GeneratesPythonProjectFromPlan(t *testing.T) {
	planJSON := `{"project_name":"py-demo","module_name":"","lang":"py","template":"py/server","sqlite":false,"grpc":true,"description":"FastAPI demo","package_name":"py_demo","license":"","ci":false,"cpp_standard":"","pkg_manager":"","summary":"FastAPI server"}`
	te := newAIEnv(t, startAIPlanServer(t, planJSON).URL)
	chdirTemp(t)

	if err := te.run(t, AICmd, "ai", "FastAPI 서버", "--name", "py-demo"); err != nil {
		t.Fatalf("AI generation failed: %v\nstderr=%s", err, te.Stderr.String())
	}
	if _, err := os.Stat("py-demo/pyproject.toml"); err != nil {
		t.Fatalf("expected generated pyproject.toml: %v", err)
	}
	if !strings.Contains(te.Stderr.String(), "py/server") {
		t.Errorf("expected template ID in progress output, got %q", te.Stderr.String())
	}
}

func TestAICmd_LangOverrideResolvesBareTemplate(t *testing.T) {
	planJSON := `{"project_name":"py-demo","module_name":"","template":"cli","sqlite":false,"summary":"Python CLI"}`
	te := newAIEnv(t, startAIPlanServer(t, planJSON).URL)
	chdirTemp(t)

	if err := te.run(t, AICmd, "ai", "Python CLI", "--name", "py-demo", "--lang", "py", "--dry-run"); err != nil {
		t.Fatalf("AI dry-run failed: %v\nstderr=%s", err, te.Stderr.String())
	}
	if !strings.Contains(te.Stderr.String(), "py/cli") {
		t.Errorf("expected resolved py/cli in output, got %q", te.Stderr.String())
	}
}

func TestAICmd_DryRunJSONReportsLangAndTemplateID(t *testing.T) {
	planJSON := `{"project_name":"py-demo","module_name":"","lang":"py","template":"py/server","sqlite":false,"grpc":false,"description":"","package_name":"","license":"","ci":false,"cpp_standard":"","pkg_manager":"","summary":"FastAPI"}`
	te := newAIEnv(t, startAIPlanServer(t, planJSON).URL)
	chdirTemp(t)

	if err := te.run(t, AICmd, "ai", "FastAPI", "--name", "py-demo", "--dry-run", "--format", "json"); err != nil {
		t.Fatalf("AI dry-run failed: %v\nstderr=%s", err, te.Stderr.String())
	}
	var got aiResult
	if err := json.Unmarshal(te.Stdout.Bytes(), &got); err != nil {
		t.Fatalf("expected valid JSON: %v", err)
	}
	if got.Plan.Lang != "py" || got.Plan.Template != "py/server" {
		t.Fatalf("unexpected plan in JSON: %+v", got.Plan)
	}
	if len(got.Files) == 0 {
		t.Fatal("expected planned files")
	}
}

func TestAICmd_RejectsUnknownFormat(t *testing.T) {
	planJSON := `{"project_name":"minimal","module_name":"github.com/example/minimal","lang":"go","template":"go/minimal","sqlite":false,"summary":"minimal"}`
	te := newAIEnv(t, startAIPlanServer(t, planJSON).URL)
	chdirTemp(t)

	err := te.run(t, AICmd, "ai", "minimal", "--format", "xml")
	if err == nil {
		t.Fatal("expected usage error for unknown format")
	}
	var usageErr *generator.UsageError
	if !errors.As(err, &usageErr) {
		t.Fatalf("expected *UsageError, got %T: %v", err, err)
	}
}

func TestAICmd_HelpNoLongerClaimsGoOnly(t *testing.T) {
	cmd := AICmd(NewEnv(&strings.Builder{}, &strings.Builder{}, nil))
	if strings.Contains(cmd.Long, "Go 템플릿으로 한정") {
		t.Fatalf("ai help must not claim Go-only support: %s", cmd.Long)
	}
	for _, want := range []string{"py/server", "cpp/cli", "rs/cli"} {
		if !strings.Contains(cmd.Long, want) {
			t.Errorf("ai help missing example template %q", want)
		}
	}
}

var _ = ai.Plan{}
