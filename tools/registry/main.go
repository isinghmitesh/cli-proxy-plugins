// Command registry records a plugin release in registry.json, the plugin store
// source for this repository.
//
// Each plugin here is released under its own tag, such as fairshare-v1.2.3. The
// store's github-release install type reads only a repository's latest release
// and wants a plain v1.2.3 tag, so it can't tell two plugins in one repository
// apart. The entries therefore use the direct install type: one download URL
// and SHA-256 per platform. Older versions move to the entry's versions list,
// so a core that pinned one can still reinstall it.
//
// The store entry's name, description, logo and other details come from the
// plugin's store.json, so a plugin gets its entry with its first release.
//
// The release workflow runs it after publishing a release:
//
//	go run ./tools/registry -plugin fairshare -version 1.2.3 \
//	    -checksums dist/checksums.txt \
//	    -base-url https://github.com/isinghmitesh/cli-proxy-plugins/releases/download/fairshare-v1.2.3
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
)

type registry struct {
	SchemaVersion int      `json:"schema_version"`
	Plugins       []plugin `json:"plugins"`
}

type plugin struct {
	ID           string                     `json:"id"`
	Name         string                     `json:"name"`
	Description  string                     `json:"description"`
	Author       string                     `json:"author"`
	Version      string                     `json:"version,omitempty"`
	Repository   string                     `json:"repository,omitempty"`
	Logo         string                     `json:"logo,omitempty"`
	Homepage     string                     `json:"homepage,omitempty"`
	License      string                     `json:"license,omitempty"`
	Tags         []string                   `json:"tags,omitempty"`
	Locales      map[string]json.RawMessage `json:"locales,omitempty"`
	AuthRequired bool                       `json:"auth_required,omitempty"`
	Install      *installPlan               `json:"install,omitempty"`
	Versions     []version                  `json:"versions,omitempty"`
}

type installPlan struct {
	Type      string     `json:"type"`
	Artifacts []artifact `json:"artifacts,omitempty"`
}

type artifact struct {
	GOOS   string `json:"goos"`
	GOARCH string `json:"goarch"`
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
}

type version struct {
	Version string      `json:"version"`
	Install installPlan `json:"install"`
}

var versionRe = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)

func main() {
	file := flag.String("registry", "registry.json", "registry file to update")
	id := flag.String("plugin", "", "plugin id, which is also its folder")
	metaFile := flag.String("meta", "", "the plugin's store details (default <plugin>/store.json)")
	ver := flag.String("version", "", "released version, without the tag prefix")
	sums := flag.String("checksums", "", "the release's checksums.txt")
	base := flag.String("base-url", "", "download URL of the release's assets, without a trailing slash")
	flag.Parse()
	if *id == "" || *ver == "" || *sums == "" || *base == "" {
		flag.Usage()
		os.Exit(2)
	}
	if *metaFile == "" {
		*metaFile = *id + "/store.json"
	}
	if err := run(*file, *metaFile, *id, *ver, *sums, *base); err != nil {
		fmt.Fprintln(os.Stderr, "registry:", err)
		os.Exit(1)
	}
}

func run(file, metaFile, id, ver, sumsFile, base string) error {
	raw, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	meta, err := os.ReadFile(metaFile)
	if err != nil {
		return err
	}
	sums, err := os.ReadFile(sumsFile)
	if err != nil {
		return err
	}
	out, err := record(raw, meta, id, ver, sums, base)
	if err != nil {
		return err
	}
	return os.WriteFile(file, out, 0o644)
}

// record returns the registry with ver as the plugin's current version and
// the plugin's details taken from meta, its store.json.
func record(raw, meta []byte, id, ver string, sums []byte, base string) ([]byte, error) {
	if !versionRe.MatchString(ver) {
		return nil, fmt.Errorf("version %q is not like 1.2.3", ver)
	}
	var reg registry
	if err := json.Unmarshal(raw, &reg); err != nil {
		return nil, fmt.Errorf("read registry: %w", err)
	}
	var m plugin
	if err := json.Unmarshal(meta, &m); err != nil {
		return nil, fmt.Errorf("read store.json: %w", err)
	}
	if m.ID != id || m.Name == "" || m.Description == "" || m.Author == "" {
		return nil, fmt.Errorf("store.json needs id %q, name, description and author", id)
	}
	arts, err := artifacts(id, ver, sums, strings.TrimRight(base, "/"))
	if err != nil {
		return nil, err
	}
	idx := -1
	for i, p := range reg.Plugins {
		if p.ID == id {
			idx = i
		}
	}
	if idx < 0 {
		reg.Plugins = append(reg.Plugins, plugin{ID: id})
		idx = len(reg.Plugins) - 1
	}
	// Schema 1 allows only github-release entries. The core refuses a whole
	// schema 1 registry that has a direct entry.
	reg.SchemaVersion = 2
	p := &reg.Plugins[idx]
	p.Name, p.Description, p.Author = m.Name, m.Description, m.Author
	p.Repository, p.Logo, p.Homepage, p.License = m.Repository, m.Logo, m.Homepage, m.License
	p.Tags, p.Locales, p.AuthRequired = m.Tags, m.Locales, m.AuthRequired
	plan := installPlan{Type: "direct", Artifacts: arts}
	// Keep the previous direct release installable. A github-release entry
	// can't go in versions, because every version must use the entry's type.
	if p.Version != "" && p.Version != ver && p.Install != nil && p.Install.Type == "direct" {
		p.Versions = append([]version{{Version: p.Version, Install: *p.Install}}, p.Versions...)
	}
	kept := p.Versions[:0]
	for _, v := range p.Versions {
		if v.Version != ver {
			kept = append(kept, v)
		}
	}
	p.Versions = kept
	p.Version = ver
	p.Install = &plan

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(reg); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// artifacts reads checksums.txt lines ("<sha256>  <file>") for this plugin
// and version, one per platform.
func artifacts(id, ver string, sums []byte, base string) ([]artifact, error) {
	nameRe := regexp.MustCompile(`^` + regexp.QuoteMeta(id+"_"+ver+"_") + `([a-z0-9]+)_([a-z0-9]+)\.zip$`)
	var out []artifact
	sc := bufio.NewScanner(bytes.NewReader(sums))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) != 2 {
			continue
		}
		sum, name := strings.ToLower(fields[0]), strings.TrimPrefix(fields[1], "*")
		m := nameRe.FindStringSubmatch(name)
		if m == nil {
			continue
		}
		if len(sum) != 64 || strings.Trim(sum, "0123456789abcdef") != "" {
			return nil, fmt.Errorf("bad SHA-256 for %s: %q", name, sum)
		}
		out = append(out, artifact{GOOS: m[1], GOARCH: m[2], URL: base + "/" + name, SHA256: sum})
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("checksums list no %s_%s_<os>_<arch>.zip", id, ver)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].GOOS != out[j].GOOS {
			return out[i].GOOS < out[j].GOOS
		}
		return out[i].GOARCH < out[j].GOARCH
	})
	return out, nil
}
