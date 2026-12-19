package main

import (
	"encoding/json"
	"strings"
	"testing"
)

const start = `{
  "schema_version": 1,
  "plugins": [
    {"id": "other", "name": "Other", "description": "d", "author": "a"}
  ]
}`

var meta = []byte(`{"id": "demo", "name": "Demo", "description": "Does things.", "author": "a", "logo": "https://example.com/demo.svg", "tags": ["X"]}`)

func sums(ver string) []byte {
	return []byte(strings.Join([]string{
		strings.Repeat("a", 64) + "  demo_" + ver + "_linux_amd64.zip",
		strings.Repeat("b", 64) + "  demo_" + ver + "_darwin_arm64.zip",
		strings.Repeat("c", 64) + "  other_" + ver + "_linux_amd64.zip",
		"",
	}, "\n"))
}

func decode(t *testing.T, raw []byte) registry {
	t.Helper()
	var reg registry
	if err := json.Unmarshal(raw, &reg); err != nil {
		t.Fatal(err)
	}
	return reg
}

func TestRecordReleases(t *testing.T) {
	base := "https://example.com/releases/download/demo-v"
	raw, err := record([]byte(start), meta, "demo", "1.0.0", sums("1.0.0"), base+"1.0.0/")
	if err != nil {
		t.Fatal(err)
	}
	p := decode(t, raw).Plugins[1]
	if p.Version != "1.0.0" || p.Install == nil || p.Install.Type != "direct" || len(p.Versions) != 0 {
		t.Fatalf("first release: %+v", p)
	}
	if p.Name != "Demo" || p.Description != "Does things." || p.Logo != "https://example.com/demo.svg" || len(p.Tags) != 1 {
		t.Fatalf("first release did not take the details from store.json: %+v", p)
	}
	if got := p.Install.Artifacts; len(got) != 2 || got[0].GOOS != "darwin" || got[0].URL != base+"1.0.0/demo_1.0.0_darwin_arm64.zip" || got[0].SHA256 != strings.Repeat("b", 64) {
		t.Fatalf("artifacts: %+v", got)
	}
	if decode(t, raw).Plugins[0].Install != nil {
		t.Fatal("another plugin's entry changed")
	}
	if v := decode(t, raw).SchemaVersion; v != 2 {
		t.Fatalf("direct entries need schema_version 2, got %d", v)
	}

	raw, err = record(raw, meta, "demo", "1.1.0", sums("1.1.0"), base+"1.1.0")
	if err != nil {
		t.Fatal(err)
	}
	p = decode(t, raw).Plugins[1]
	if p.Version != "1.1.0" || len(p.Versions) != 1 || p.Versions[0].Version != "1.0.0" || p.Versions[0].Install.Artifacts[0].URL != base+"1.0.0/demo_1.0.0_darwin_arm64.zip" {
		t.Fatalf("second release: %+v", p)
	}

	// Recording the same version again replaces it instead of listing it twice.
	raw, err = record(raw, meta, "demo", "1.1.0", sums("1.1.0"), base+"1.1.0")
	if err != nil {
		t.Fatal(err)
	}
	if p = decode(t, raw).Plugins[1]; len(p.Versions) != 1 {
		t.Fatalf("rerun: %+v", p.Versions)
	}
	if !strings.HasSuffix(string(raw), "}\n") || strings.Contains(string(raw), `\u0026`) {
		t.Fatalf("formatting: %s", raw)
	}
}

func TestRecordReplacesGitHubReleaseEntry(t *testing.T) {
	in := `{"schema_version":1,"plugins":[{"id":"demo","name":"Demo","description":"d","author":"a","version":"0.9.0","repository":"https://github.com/x/y"}]}`
	raw, err := record([]byte(in), meta, "demo", "1.0.0", sums("1.0.0"), "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	if p := decode(t, raw).Plugins[0]; len(p.Versions) != 0 || p.Install.Type != "direct" {
		t.Fatalf("a github-release version must not move into versions: %+v", p)
	}
}

func TestRecordRefuses(t *testing.T) {
	for name, c := range map[string]struct {
		id, ver string
		meta    []byte
		sums    []byte
	}{
		"store.json for another plugin": {"nope", "1.0.0", meta, sums("1.0.0")},
		"store.json without a name":     {"demo", "1.0.0", []byte(`{"id":"demo","description":"d","author":"a"}`), sums("1.0.0")},
		"bad version":                   {"demo", "v1.0.0", meta, sums("1.0.0")},
		"no matching zip":               {"demo", "2.0.0", meta, sums("1.0.0")},
		"bad checksum":                  {"demo", "1.0.0", meta, []byte("xyz  demo_1.0.0_linux_amd64.zip\n")},
	} {
		if _, err := record([]byte(start), c.meta, c.id, c.ver, c.sums, "https://example.com"); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
