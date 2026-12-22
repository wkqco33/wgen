package config

import (
	"fmt"
	"os"
	"path/filepath"
)

const configDirName = "wgen"
const configFileName = "config.yaml"

func DefaultPath() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("사용자 설정 디렉터리 확인 실패: %w", err)
	}
	return filepath.Join(base, configDirName, configFileName), nil
}

func ResolvePath(override string) (string, error) {
	return ResolvePathWithWarn(override, nil)
}

// ResolvePathWithWarn resolves the config path, preferring WGEN_CONFIG and
// reporting the deprecated WTEMP_CONFIG fallback through warn.
func ResolvePathWithWarn(override string, warn func(format string, a ...any)) (string, error) {
	if override != "" {
		return override, nil
	}
	if env := os.Getenv("WGEN_CONFIG"); env != "" {
		return env, nil
	}
	if env := os.Getenv("WTEMP_CONFIG"); env != "" {
		if warn != nil {
			warn("[yellow]주의:[/yellow] WTEMP_CONFIG 환경변수는 deprecated입니다. WGEN_CONFIG를 사용하세요.")
		}
		return env, nil
	}
	return DefaultPath()
}
