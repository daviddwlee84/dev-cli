package repo

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/daviddwlee84/dev-cli/internal/gitx/gittest"
)

func TestPortfolioManifest(t *testing.T) {
	const body = "schema_version: 1\nsuperprojects: [{repo: example.test/group/team/hub}]\n"
	if r, err := readPortfolio(strings.NewReader(body)); err != nil || r[0].Repo != "example.test/group/team/hub" {
		t.Fatal(r, err)
	}
	for _, invalid := range []string{"schema_version: 1", strings.Replace(body, "1", "2", 1), body + "bogus: true", body + "---\n{}", body + "standalone: [{repo: EXAMPLE.test/group/team/hub.git}]", body + "standalone: [{repo: example.test/a/b, state: available}]", body + "standalone: [{repo: https://key@example.test/a/b}]", body + "standalone: [{repo: example.test/../x}]"} {
		if _, err := readPortfolio(strings.NewReader(invalid)); err == nil {
			t.Errorf("accepted %q", invalid)
		}
	}
}

func TestPortfolioPartialAndAmbiguous(t *testing.T) {
	r, other := gittest.New(t), gittest.New(t)
	for _, g := range []*gittest.Repo{r, other} {
		g.Git("remote", "add", "origin", "https://example.test/org/top.git")
	}
	file := filepath.Join(t.TempDir(), "catalog.yaml")
	if err := os.WriteFile(file, []byte("schema_version: 1\nsuperprojects: [{repo: example.test/org/top}]"), 0600); err != nil {
		t.Fatal(err)
	}
	top := filepath.Dir(r.Root)
	read := func(roots ...string) PortfolioRoot {
		p, err := DiscoverPortfolio(t.Context(), file, roots)
		if err != nil {
			t.Fatal(err)
		}
		return p.Roots[0]
	}
	if root := read(top, filepath.Dir(other.Root)); root.State != "ambiguous" || len(root.Paths) != 2 {
		t.Fatal(root)
	}
	if root := read(filepath.Join(top, "absent")); root.State != "unknown" {
		t.Fatal(root)
	}
	r.Git("update-index", "--add", "--cacheinfo", "160000,"+other.Git("rev-parse", "HEAD")+",pkg")
	if root := read(top); root.State != "partial" {
		t.Fatal(root)
	}
	r.Write(".gitmodules", "[submodule \"child\"]\npath = pkg\nurl = ../child.git\n")
	r.Git("add", ".gitmodules")
	if err := os.Symlink(other.Root, filepath.Join(r.Root, "pkg")); err != nil {
		t.Skip(err)
	}
	if root := read(top); root.State != "partial" || len(root.Nodes) != 1 || root.Nodes[0].Expanded || root.Nodes[0].State != "unknown" {
		t.Fatal(root)
	}
}

func TestPortfolioBrokenNestedIndexPreservesSibling(t *testing.T) {
	r := gittest.New(t)
	r.Git("remote", "add", "origin", "https://example.test/group/hub")
	r.Write(".gitmodules", `[submodule "a"]
 path = a
 url = ../a.git
[submodule "b"]
 path = b
 url = ../b.git
`)
	r.Git("add", ".gitmodules")
	oid := r.Git("rev-parse", "HEAD")
	for _, path := range []string{"a", "b"} {
		r.Git("update-index", "--add", "--cacheinfo", "160000,"+oid+","+path)
	}
	r.Git("init", "-q", "a")
	// The nested gitlink has no indexed .gitmodules mapping.
	r.Git("-C", "a", "update-index", "--add", "--cacheinfo", "160000,"+oid+",lost")
	file := filepath.Join(t.TempDir(), "catalog.yaml")
	if err := os.WriteFile(file, []byte("schema_version: 1\nsuperprojects: [{repo: example.test/group/hub}]"), 0600); err != nil {
		t.Fatal(err)
	}
	p, err := DiscoverPortfolio(t.Context(), file, []string{filepath.Dir(r.Root)})
	if err != nil {
		t.Fatal(err)
	}
	root := p.Roots[0]
	if root.State != "partial" || len(root.Nodes) != 2 || root.Nodes[0].Expanded || root.Nodes[1].Path != "b" || root.Nodes[1].State != "uninitialized" {
		t.Fatal(root)
	}
}
