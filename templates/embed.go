package templates

import "embed"

// FS 모든 언어 템플릿을 담은 임베드 파일시스템.
// 레이아웃: templates/<lang>/_common/ (공통 파일) + templates/<lang>/<template>/ (템플릿별 파일)
// all: 접두사는 .gitignore·.github 처럼 점으로 시작하는 파일도 포함한다.
//
//go:embed all:go all:py all:cpp all:rs
var FS embed.FS
