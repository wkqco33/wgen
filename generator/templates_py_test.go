package generator

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// generatePyProject py 템플릿을 임시 디렉토리에 생성하고 프로젝트 경로를 돌려준다.
func generatePyProject(t *testing.T, name, template string, sqlite, grpc bool) string {
	t.Helper()

	outDir := t.TempDir()
	opts := Options{
		Lang:      LangPy,
		Template:  template,
		SQLite:    sqlite,
		GRPC:      grpc,
		OutputDir: outDir,
	}
	if err := Generate(name, opts); err != nil {
		t.Fatalf("Generate(%s, %s, sqlite=%v, grpc=%v) failed: %v", name, template, sqlite, grpc, err)
	}
	return filepath.Join(outDir, name)
}

func assertFileExists(t *testing.T, root, rel string, want bool) {
	t.Helper()

	_, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel)))
	exists := err == nil
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("stat %s failed: %v", rel, err)
	}
	if exists != want {
		t.Errorf("file %s exists=%v, want %v", rel, exists, want)
	}
}

func readGeneratedFile(t *testing.T, root, rel string) string {
	t.Helper()

	content, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("read %s failed: %v", rel, err)
	}
	return string(content)
}

// TestGeneratePython_CoreFilesAndDependencies py 템플릿 3종의 공통 파일과
// 템플릿별 의존성/구성이 계약대로 생성되는지 검증한다.
func TestGeneratePython_CoreFilesAndDependencies(t *testing.T) {
	tests := []struct {
		template   string
		wantDeps   []string
		rejectDeps []string
		wantFiles  []string
		reject     []string
	}{
		{
			template:   "cli",
			wantDeps:   []string{`"wpycli>=0.3.4"`, `"wpyconf"`, `"wpylog"`, `"ruff"`, `"pytest"`},
			rejectDeps: []string{`"PySide6"`, `"fastapi"`},
			wantFiles:  []string{"src/demo_app/main.py"},
			reject:     []string{"src/demo_app/settings.py", "src/demo_app/logging.py"},
		},
		{
			template:   "gui",
			wantDeps:   []string{`"PySide6"`, `"wpyconf"`, `"wpylog"`, `"ruff"`, `"pytest"`},
			rejectDeps: []string{`"wpycli"`, `"fastapi"`},
			wantFiles:  []string{"src/demo_app/settings.py", "src/demo_app/logging.py", "src/demo_app/main.py"},
			reject:     []string{"src/demo_app/database.py"},
		},
		{
			template:   "server",
			wantDeps:   []string{`"fastapi"`, `"uvicorn"`, `"httpx"`, `"wpyconf"`, `"wpylog"`, `"ruff"`, `"pytest"`},
			rejectDeps: []string{`"wpycli"`, `"PySide6"`},
			wantFiles:  []string{"src/demo_app/settings.py", "src/demo_app/logging.py", "src/demo_app/main.py"},
			reject:     []string{"src/demo_app/database.py"},
		},
	}

	commonFiles := []string{
		"pyproject.toml",
		"README.md",
		".gitignore",
		".python-version",
		".env.example",
		".env",
		"config.toml",
		".github/workflows/ci.yml",
		"src/demo_app/__init__.py",
		"tests/test_smoke.py",
	}

	for _, tc := range tests {
		t.Run(tc.template, func(t *testing.T) {
			root := generatePyProject(t, "demo-app", tc.template, false, false)

			for _, rel := range commonFiles {
				assertFileExists(t, root, rel, true)
			}
			for _, rel := range tc.wantFiles {
				assertFileExists(t, root, rel, true)
			}
			for _, rel := range tc.reject {
				assertFileExists(t, root, rel, false)
			}
			assertFileExists(t, root, "src/demo_app/database.py", false)
			assertFileExists(t, root, "proto/demo_app.proto", false)
			assertFileExists(t, root, "tools/generate_grpc.py", false)
			assertFileExists(t, root, "uv.lock", false)

			pyproject := readGeneratedFile(t, root, "pyproject.toml")
			for _, dep := range tc.wantDeps {
				if !strings.Contains(pyproject, dep) {
					t.Errorf("pyproject.toml missing dependency %s:\n%s", dep, pyproject)
				}
			}
			for _, dep := range tc.rejectDeps {
				if strings.Contains(pyproject, dep) {
					t.Errorf("pyproject.toml should not include %s:\n%s", dep, pyproject)
				}
			}
			if !strings.Contains(pyproject, `demo-app = "demo_app.main:main"`) {
				t.Errorf("pyproject.toml missing script entry point:\n%s", pyproject)
			}
			if !strings.Contains(pyproject, "[tool.ruff]") || !strings.Contains(pyproject, "[dependency-groups]") {
				t.Errorf("pyproject.toml missing ruff or dependency-groups section:\n%s", pyproject)
			}

			if tc.template == "cli" {
				mainPy := readGeneratedFile(t, root, "src/demo_app/main.py")
				for _, want := range []string{"CommandContext", "file=ctx.stdout"} {
					if !strings.Contains(mainPy, want) {
						t.Errorf("main.py missing %q for wpycli 0.3.x stream injection:\n%s", want, mainPy)
					}
				}
			}

			config := readGeneratedFile(t, root, "config.toml")
			if strings.Contains(config, "[sqlite]") || strings.Contains(config, "grpc_enabled = true") {
				t.Errorf("config.toml should disable optional features by default:\n%s", config)
			}
		})
	}
}

// TestGeneratePython_ConditionalOptions --sqlite/--grpc 조합에 따라 조건부 파일과
// 내용이 생성되는지 검증한다.
func TestGeneratePython_ConditionalOptions(t *testing.T) {
	for _, template := range []string{"cli", "gui", "server"} {
		for _, sqlite := range []bool{false, true} {
			for _, grpc := range []bool{false, true} {
				name := template
				if sqlite {
					name += "-sqlite"
				}
				if grpc {
					name += "-grpc"
				}
				t.Run(name, func(t *testing.T) {
					projectName := "demo-app"
					root := generatePyProject(t, projectName, template, sqlite, grpc)

					assertFileExists(t, root, "src/demo_app/database.py", sqlite)
					assertFileExists(t, root, "proto/demo_app.proto", grpc)
					assertFileExists(t, root, "src/demo_app/grpc/__init__.py", grpc)
					assertFileExists(t, root, "tools/generate_grpc.py", grpc)

					mainPy := readGeneratedFile(t, root, "src/demo_app/main.py")
					config := readGeneratedFile(t, root, "config.toml")
					envExample := readGeneratedFile(t, root, ".env.example")
					gitignore := readGeneratedFile(t, root, ".gitignore")
					pyproject := readGeneratedFile(t, root, "pyproject.toml")

					if sqlite {
						for _, rel := range []string{"src/demo_app/database.py", "README.md", "config.toml", "pyproject.toml"} {
							if content := readGeneratedFile(t, root, rel); strings.Contains(content, "{{") {
								t.Errorf("%s still contains template markers:\n%s", rel, content)
							}
						}
						if !strings.Contains(mainPy, "initialize_database") {
							t.Errorf("main.py should reference initialize_database when sqlite is enabled:\n%s", mainPy)
						}
						if !strings.Contains(config, "[sqlite]") || !strings.Contains(config, "path = \"data/demo_app.db\"") {
							t.Errorf("config.toml missing sqlite section:\n%s", config)
						}
						if !strings.Contains(envExample, "DEMO_APP_SQLITE__PATH=data/demo_app.db") {
							t.Errorf(".env.example missing sqlite path:\n%s", envExample)
						}
						if !strings.Contains(gitignore, "data/") {
							t.Errorf(".gitignore missing sqlite entries:\n%s", gitignore)
						}
						if !strings.Contains(readGeneratedFile(t, root, "README.md"), "## SQLite") {
							t.Errorf("README.md missing SQLite section")
						}
					} else {
						if strings.Contains(mainPy, "initialize_database") {
							t.Errorf("main.py should not reference initialize_database when sqlite is disabled:\n%s", mainPy)
						}
						if strings.Contains(config, "[sqlite]") {
							t.Errorf("config.toml should not include sqlite section:\n%s", config)
						}
						if strings.Contains(envExample, "SQLITE__PATH") {
							t.Errorf(".env.example should not include sqlite settings:\n%s", envExample)
						}
					}

					grpcBool := "false"
					if grpc {
						grpcBool = "true"
						if !strings.Contains(pyproject, `"grpcio"`) || !strings.Contains(pyproject, `"grpcio-tools"`) {
							t.Errorf("pyproject.toml missing grpc dependencies:\n%s", pyproject)
						}
						proto := readGeneratedFile(t, root, "proto/demo_app.proto")
						if !strings.Contains(proto, "package demo_app;") {
							t.Errorf("proto file missing package declaration:\n%s", proto)
						}
						script := readGeneratedFile(t, root, "tools/generate_grpc.py")
						if !strings.Contains(script, `from . import demo_app_pb2 as `) {
							t.Errorf("generate_grpc.py missing relative import rewrite:\n%s", script)
						}
						if !strings.Contains(readGeneratedFile(t, root, "README.md"), "## gRPC") {
							t.Errorf("README.md missing gRPC section")
						}
					} else {
						if strings.Contains(pyproject, "grpcio") {
							t.Errorf("pyproject.toml should not include grpcio:\n%s", pyproject)
						}
					}
					if !strings.Contains(config, "grpc_enabled = "+grpcBool) {
						t.Errorf("config.toml expected grpc_enabled = %s:\n%s", grpcBool, config)
					}

					for _, rel := range []string{"src/demo_app/main.py", "config.toml", ".env.example", "pyproject.toml", "README.md"} {
						if content := readGeneratedFile(t, root, rel); strings.Contains(content, "{{") {
							t.Errorf("%s still contains template markers:\n%s", rel, content)
						}
					}
				})
			}
		}
	}
}

// TestGeneratePython_PythonBools Python 코드의 설정 기본값은 대소문자를 구분하므로
// TOML 스타일(true/false)이 아니라 Python bool(True/False)로 렌더링돼야 한다.
func TestGeneratePython_PythonBools(t *testing.T) {
	for _, grpc := range []bool{false, true} {
		want := "False"
		if grpc {
			want = "True"
		}
		for _, template := range []string{"cli", "gui", "server"} {
			root := generatePyProject(t, "demo-app", template, false, grpc)
			content := readGeneratedFile(t, root, "src/demo_app/main.py")
			if template != "cli" {
				content = readGeneratedFile(t, root, "src/demo_app/settings.py")
			}
			if !strings.Contains(content, `"grpc_enabled": `+want) {
				t.Errorf("%s: expected Python bool %s for grpc_enabled:\n%s", template, want, content)
			}
			if strings.Contains(content, `"grpc_enabled": true`) || strings.Contains(content, `"grpc_enabled": false`) {
				t.Errorf("%s: rendered TOML bool instead of Python bool:\n%s", template, content)
			}
		}
	}
}

// TestGeneratePython_SyntaxValid 생성된 모든 .py 파일이 Python 파서로 유효한지 검증한다.
func TestGeneratePython_SyntaxValid(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not available; skipping generated Python syntax check")
	}

	const parseScript = `import ast, pathlib, sys
for path in sorted(pathlib.Path(sys.argv[1]).rglob("*.py")):
    ast.parse(path.read_text(encoding="utf-8"), filename=str(path))
`

	for _, template := range []string{"cli", "gui", "server"} {
		for _, sqlite := range []bool{false, true} {
			for _, grpc := range []bool{false, true} {
				name := template
				if sqlite {
					name += "-sqlite"
				}
				if grpc {
					name += "-grpc"
				}
				t.Run(name, func(t *testing.T) {
					root := generatePyProject(t, "demo-app", template, sqlite, grpc)
					cmd := exec.Command(python, "-c", parseScript, root)
					output, err := cmd.CombinedOutput()
					if err != nil {
						t.Fatalf("python3 ast.parse failed for %s (sqlite=%v, grpc=%v): %v\n%s", template, sqlite, grpc, err, output)
					}
				})
			}
		}
	}
}
