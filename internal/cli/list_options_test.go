package cli

import (
	"encoding/json"
	"testing"
)

func TestListCmd_ReportsSupportedOptions(t *testing.T) {
	te := newTestEnv(t)
	if err := te.run(t, listSub, "list", "--format", "json"); err != nil {
		t.Fatalf("list failed: %v", err)
	}
	var got templateList
	if err := json.Unmarshal(te.Stdout.Bytes(), &got); err != nil {
		t.Fatalf("expected valid JSON: %v", err)
	}
	byID := make(map[string]TemplateInfo, len(got.Templates))
	for _, info := range got.Templates {
		byID[info.ID] = info
	}

	cpp, ok := byID["cpp/cli"]
	if !ok {
		t.Fatal("cpp/cli missing from list")
	}
	if !cpp.License || !cpp.CI || !cpp.LLM || !cpp.Wcppcli || !cpp.CPPStandard || !cpp.PkgManager {
		t.Errorf("cpp/cli options not reported: %+v", cpp)
	}
	goFull := byID["go/full"]
	if !goFull.SQLite || goFull.License || goFull.GRPC {
		t.Errorf("unexpected go/full options: %+v", goFull)
	}
	rsLib := byID["rs/library"]
	if !rsLib.License || !rsLib.CI || rsLib.SQLite || rsLib.GRPC {
		t.Errorf("unexpected rs/library options: %+v", rsLib)
	}
	py := byID["py/server"]
	if !py.SQLite || !py.GRPC {
		t.Errorf("unexpected py/server options: %+v", py)
	}
}
