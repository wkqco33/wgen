package generator

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// generateRsProject rs 템플릿을 임시 디렉토리에 생성하고 프로젝트 경로를 돌려준다.
func generateRsProject(t *testing.T, name, template string, ci bool, license string) string {
	t.Helper()

	outDir := t.TempDir()
	opts := Options{
		Lang:      LangRust,
		Template:  template,
		CI:        ci,
		License:   license,
		OutputDir: outDir,
	}
	if err := Generate(name, opts); err != nil {
		t.Fatalf("Generate(%s, %s, ci=%v, license=%q) failed: %v", name, template, ci, license, err)
	}
	return filepath.Join(outDir, name)
}

// TestGenerateRs_CoreFilesAndDependencies rs 템플릿 2종의 공통 파일과
// 템플릿별 Cargo.toml 의존성 구성을 검증한다.
func TestGenerateRs_CoreFilesAndDependencies(t *testing.T) {
	tests := []struct {
		template       string
		wantFiles      []string
		reject         []string
		wantWrcli      bool
		wantCargoLines []string
	}{
		{
			template:       "cli",
			wantFiles:      []string{"src/main.rs", "tests/cli_test.rs"},
			reject:         []string{"src/lib.rs", "tests/library_test.rs"},
			wantWrcli:      true,
			wantCargoLines: []string{`name = "demo_rs"`, `edition = "2024"`, `wrcli = "0.5"`},
		},
		{
			template:       "library",
			wantFiles:      []string{"src/lib.rs", "tests/library_test.rs"},
			reject:         []string{"src/main.rs", "tests/cli_test.rs"},
			wantWrcli:      false,
			wantCargoLines: []string{`name = "demo_rs"`, `edition = "2024"`},
		},
	}

	commonFiles := []string{
		"Cargo.toml",
		"README.md",
		".gitignore",
	}

	for _, tc := range tests {
		t.Run(tc.template, func(t *testing.T) {
			root := generateRsProject(t, "demo-rs", tc.template, false, "")

			for _, rel := range commonFiles {
				assertFileExists(t, root, rel, true)
			}
			for _, rel := range tc.wantFiles {
				assertFileExists(t, root, rel, true)
			}
			for _, rel := range tc.reject {
				assertFileExists(t, root, rel, false)
			}

			// 옵션을 켜지 않으면 조건부 파일은 생성되지 않는다.
			assertFileExists(t, root, ".github/workflows/ci.yml", false)
			assertFileExists(t, root, "LICENSE", false)

			cargoToml := readGeneratedFile(t, root, "Cargo.toml")
			for _, line := range tc.wantCargoLines {
				if !strings.Contains(cargoToml, line) {
					t.Errorf("Cargo.toml missing %q:\n%s", line, cargoToml)
				}
			}
			hasWrcli := strings.Contains(cargoToml, "wrcli")
			if hasWrcli != tc.wantWrcli {
				t.Errorf("Cargo.toml wrcli dependency present=%v, want %v:\n%s", hasWrcli, tc.wantWrcli, cargoToml)
			}

			for _, rel := range []string{"Cargo.toml", "README.md", ".gitignore"} {
				if content := readGeneratedFile(t, root, rel); strings.Contains(content, "{{") {
					t.Errorf("%s still contains template markers:\n%s", rel, content)
				}
			}
			for _, rel := range tc.wantFiles {
				if content := readGeneratedFile(t, root, rel); strings.Contains(content, "{{") {
					t.Errorf("%s still contains template markers:\n%s", rel, content)
				}
			}
		})
	}
}

// TestGenerateRs_ConditionalOptions --ci 와 --license 조합에 따라 조건부 파일이
// 생성되는지 검증한다.
func TestGenerateRs_ConditionalOptions(t *testing.T) {
	for _, template := range []string{"cli", "library"} {
		for _, ci := range []bool{false, true} {
			for _, license := range []string{"", "mit", "apache-2.0"} {
				name := template
				if ci {
					name += "-ci"
				}
				if license != "" {
					name += "-" + license
				}
				t.Run(name, func(t *testing.T) {
					root := generateRsProject(t, "demo-rs", template, ci, license)

					assertFileExists(t, root, ".github/workflows/ci.yml", ci)
					assertFileExists(t, root, "LICENSE", license != "")

					readme := readGeneratedFile(t, root, "README.md")
					cargoToml := readGeneratedFile(t, root, "Cargo.toml")

					if ci {
						ciYAML := readGeneratedFile(t, root, ".github/workflows/ci.yml")
						for _, want := range []string{"cargo fmt", "cargo clippy", "cargo test"} {
							if !strings.Contains(ciYAML, want) {
								t.Errorf("ci.yml missing %q:\n%s", want, ciYAML)
							}
						}
						if !strings.Contains(readme, "## CI") {
							t.Errorf("README.md missing CI section:\n%s", readme)
						}
					} else if strings.Contains(readme, "## CI") {
						t.Errorf("README.md should not include CI section when --ci is off:\n%s", readme)
					}

					switch license {
					case "mit":
						licenseText := readGeneratedFile(t, root, "LICENSE")
						if !strings.Contains(licenseText, "MIT License") {
							t.Errorf("LICENSE missing MIT text:\n%s", licenseText)
						}
						if !strings.Contains(cargoToml, `license = "MIT"`) {
							t.Errorf("Cargo.toml missing MIT license field:\n%s", cargoToml)
						}
					case "apache-2.0":
						licenseText := readGeneratedFile(t, root, "LICENSE")
						if !strings.Contains(licenseText, "Apache License") {
							t.Errorf("LICENSE missing Apache text:\n%s", licenseText)
						}
						if !strings.Contains(cargoToml, `license = "Apache-2.0"`) {
							t.Errorf("Cargo.toml missing Apache-2.0 license field:\n%s", cargoToml)
						}
					default:
						if strings.Contains(cargoToml, "license =") {
							t.Errorf("Cargo.toml should not include license field when license is unset:\n%s", cargoToml)
						}
					}

					for _, rel := range []string{"README.md", "Cargo.toml"} {
						if content := readGeneratedFile(t, root, rel); strings.Contains(content, "{{") {
							t.Errorf("%s still contains template markers:\n%s", rel, content)
						}
					}
				})
			}
		}
	}
}

// TestGenerateRs_CargoCheck 생성된 Rust 프로젝트가 실제로 컴파일되는지 확인한다.
// cargo 가 없으면 건너뛴다.
func TestGenerateRs_CargoCheck(t *testing.T) {
	cargo, err := exec.LookPath("cargo")
	if err != nil {
		t.Skip("cargo not available; skipping generated Rust compile check")
	}

	for _, template := range []string{"cli", "library"} {
		t.Run(template, func(t *testing.T) {
			root := generateRsProject(t, "demo-rs", template, true, "mit")

			cmd := exec.Command(cargo, "check", "--all-targets")
			cmd.Dir = root
			if output, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("cargo check failed for %s: %v\n%s", template, err, output)
			}
		})
	}
}
