package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// generateCPPProject cpp 템플릿을 임시 디렉토리에 생성하고 프로젝트 경로를 돌려준다.
func generateCPPProject(t *testing.T, name, template string, tweak func(*Options)) string {
	t.Helper()

	outDir := t.TempDir()
	opts := Options{Lang: LangCPP, Template: template, OutputDir: outDir, Wcppcli: true}
	if tweak != nil {
		tweak(&opts)
	}
	if err := Generate(name, opts); err != nil {
		t.Fatalf("Generate(%s, %s) failed: %v", template, name, err)
	}
	return filepath.Join(outDir, name)
}

func readProjectFile(t *testing.T, root, rel string) string {
	t.Helper()

	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("read %s failed: %v", rel, err)
	}
	return string(b)
}

// TestCPPTemplates_AllTemplatesGenerate 모든 C++ 템플릿은 CMakeLists.txt와
// src/main.cpp(또는 library 소스)를 만들고 wcppcli 설정을 포함해야 한다.
func TestCPPTemplates_AllTemplatesGenerate(t *testing.T) {
	for _, meta := range TemplatesForLang(LangCPP) {
		t.Run(meta.Name, func(t *testing.T) {
			root := generateCPPProject(t, "demo-cpp", meta.Name, nil)

			cmake := readProjectFile(t, root, "CMakeLists.txt")
			if !strings.Contains(cmake, "project(demo-cpp") {
				t.Errorf("CMakeLists.txt missing project() declaration:\n%s", cmake)
			}
			if !strings.Contains(cmake, "CMAKE_CXX_STANDARD 20") {
				t.Errorf("CMakeLists.txt missing default C++ standard 20:\n%s", cmake)
			}
			if !strings.Contains(cmake, "https://github.com/wkqco33/wcppcli.git") {
				t.Errorf("CMakeLists.txt missing wcppcli FetchContent:\n%s", cmake)
			}
			assertFileExists(t, root, "CMakePresets.json", true)
			assertFileExists(t, root, ".clang-format", true)
			assertFileExists(t, root, "README.md", true)
			assertFileExists(t, root, "tests/CMakeLists.txt", true)

			if meta.Name == "library" {
				assertFileExists(t, root, "include/demo_cpp/demo_cpp.hpp", true)
				assertFileExists(t, root, "src/library.cpp", true)
			} else {
				assertFileExists(t, root, "src/main.cpp", true)
			}
		})
	}
}

// TestCPPTemplates_Options 옵션에 따라 조건부 파일·설정이 반영되어야 한다.
func TestCPPTemplates_Options(t *testing.T) {
	t.Run("license-mit", func(t *testing.T) {
		root := generateCPPProject(t, "demo-cpp", "cli", func(o *Options) {
			o.License = "mit"
			o.Author = "Tester"
		})
		lic := readProjectFile(t, root, "LICENSE")
		if !strings.Contains(lic, "MIT License") || !strings.Contains(lic, "Tester") {
			t.Errorf("unexpected LICENSE:\n%s", lic)
		}
	})

	t.Run("ci-and-conan", func(t *testing.T) {
		root := generateCPPProject(t, "demo-cpp", "cli", func(o *Options) {
			o.CI = true
			o.PkgManager = "conan"
			o.CPPStandard = "23"
		})
		assertFileExists(t, root, ".github/workflows/ci.yml", true)
		assertFileExists(t, root, "conanfile.txt", true)
		assertFileExists(t, root, "vcpkg.json", false)
		cmake := readProjectFile(t, root, "CMakeLists.txt")
		if !strings.Contains(cmake, "CMAKE_CXX_STANDARD 23") {
			t.Errorf("expected C++23 in CMakeLists.txt:\n%s", cmake)
		}
	})

	t.Run("no-wcppcli", func(t *testing.T) {
		root := generateCPPProject(t, "demo-cpp", "cli", func(o *Options) {
			o.Wcppcli = false
		})
		cmake := readProjectFile(t, root, "CMakeLists.txt")
		if strings.Contains(cmake, "wcppcli") {
			t.Errorf("wcppcli must be omitted when disabled:\n%s", cmake)
		}
		main := readProjectFile(t, root, "src/main.cpp")
		if strings.Contains(main, "wcppcli") {
			t.Errorf("main.cpp must not reference wcppcli when disabled:\n%s", main)
		}
	})

	t.Run("llm", func(t *testing.T) {
		root := generateCPPProject(t, "demo-cpp", "cli", func(o *Options) {
			o.LLM = true
		})
		assertFileExists(t, root, ".env.example", true)
		cmake := readProjectFile(t, root, "CMakeLists.txt")
		if !strings.Contains(cmake, "LLM_client") {
			t.Errorf("expected LLM_client FetchContent:\n%s", cmake)
		}
	})

	t.Run("package-manager-none", func(t *testing.T) {
		root := generateCPPProject(t, "demo-cpp", "cli", func(o *Options) {
			o.PkgManager = "none"
		})
		assertFileExists(t, root, "vcpkg.json", false)
		assertFileExists(t, root, "conanfile.txt", false)
	})
}

// TestCPPTemplates_BalancedDelimiters 생성된 CMakeLists·소스의 괄호/중괄호 균형을 확인한다.
func TestCPPTemplates_BalancedDelimiters(t *testing.T) {
	for _, meta := range TemplatesForLang(LangCPP) {
		t.Run(meta.Name, func(t *testing.T) {
			root := generateCPPProject(t, "demo-cpp", meta.Name, nil)
			err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return err
				}
				ext := filepath.Ext(path)
				if ext != ".cpp" && ext != ".hpp" {
					return nil
				}
				b, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				text := string(b)
				if strings.Count(text, "{") != strings.Count(text, "}") {
					t.Errorf("unbalanced braces in %s", path)
				}
				return nil
			})
			if err != nil {
				t.Fatalf("walk failed: %v", err)
			}
		})
	}
}
