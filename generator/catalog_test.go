package generator

import (
	"strings"
	"testing"

	"github.com/wkqco33/wgen/templates"
)

// TestTemplates_CatalogMatchesEmbedFS 카탈로그의 모든 템플릿은
// templates/<lang>/<name>/ 디렉토리를 실제로 가져야 하고, 반대로 임베드된
// 템플릿 디렉토리는 모두 카탈로그에 있어야 한다. (_common 같은 공용 디렉토리는 제외)
func TestTemplates_CatalogMatchesEmbedFS(t *testing.T) {
	catalogIDs := make(map[string]bool, len(Templates()))
	for _, meta := range Templates() {
		catalogIDs[meta.ID()] = true
	}

	seen := 0
	for _, lang := range Languages() {
		entries, err := templates.FS.ReadDir(lang)
		if err != nil {
			t.Fatalf("read embed FS dir %s failed: %v", lang, err)
		}
		for _, e := range entries {
			if !e.IsDir() || strings.HasPrefix(e.Name(), "_") {
				continue
			}
			id := lang + "/" + e.Name()
			seen++
			if !catalogIDs[id] {
				t.Fatalf("embed.FS directory %q is missing from the template catalog", id)
			}
			delete(catalogIDs, id)
		}
	}
	if seen == 0 {
		t.Fatal("no template directories found in embed.FS")
	}
	for id := range catalogIDs {
		t.Fatalf("catalog template %q has no matching directory in embed.FS", id)
	}
}
