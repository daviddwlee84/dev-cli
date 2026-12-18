package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/daviddwlee84/dev-cli/internal/catalog"
	"github.com/daviddwlee84/dev-cli/internal/config"
	"github.com/daviddwlee84/dev-cli/internal/gitx/gittest"
	"github.com/daviddwlee84/dev-cli/internal/repo"
	"github.com/daviddwlee84/dev-cli/internal/task"
	"github.com/daviddwlee84/dev-cli/internal/triage"
)

func TestRepoPortfolio(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_ALLOW_PROTOCOL", "file")
	outer, second, old := gittest.New(t), gittest.New(t), gittest.New(t)
	outer.Git("remote", "add", "origin", "git@github.com:sample/top.git")
	second.Git("remote", "add", "origin", "https://github.com/sample/other")
	old.Git("remote", "add", "origin", "git@github.com:sample/lib.git")
	old.Commit(".gitignore", ".env\n", "ignore local data")
	old.Write(".env", "do-not-print")
	old.Write("scratch", "unsaved")
	old.Branch("additional")
	old.Git("worktree", "add", "--detach", filepath.Join(filepath.Dir(old.Root), "linked"))
	child := filepath.Join(outer.Root, "core", "nested")
	outer.Git("init", "-q", child)
	link := func(r *gittest.Repo, dir, path, name, source string) {
		r.GitIn(dir, "config", "-f", ".gitmodules", "submodule."+name+".path", path)
		r.GitIn(dir, "config", "-f", ".gitmodules", "submodule."+name+".url", source)
		r.GitIn(dir, "config", "-f", ".gitmodules", "submodule."+name+".x-policy", "lazy")
		r.GitIn(dir, "config", "-f", ".gitmodules", "submodule."+name+".update", "none")
		r.GitIn(dir, "add", ".gitmodules")
		r.GitIn(dir, "update-index", "--add", "--cacheinfo", "160000,"+old.Git("rev-parse", "HEAD")+","+path)
	}
	link(outer, outer.Root, "core/nested", "nested.project", "../nested.git")
	link(outer, child, "pkg/lib", "lib", "https://redacted:credential@github.com/sample/lib.git")
	link(second, second.Root, "extra", "alias", "../lib.git")
	second.Git("config", "-f", ".gitmodules", "submodule.alias.x-policy", "pin")
	cfg := config.Default()
	cfg.Paths.ScanRoots = []string{filepath.Dir(outer.Root), filepath.Dir(second.Root), filepath.Dir(old.Root)}
	cfg.Paths.RepoPaths = nil
	cfg.Paths.TriesRoot = t.TempDir()
	cfg.Paths.StateDir = t.TempDir()
	var out bytes.Buffer
	app := &App{Cfg: cfg, Tasks: task.NewStore(cfg.TasksDir()), Catalog: catalog.NewStore(cfg.AssetsDir()), Out: &out, Err: &bytes.Buffer{}, noRuntime: true}
	file := filepath.Join(t.TempDir(), "catalog.yaml")
	manifest := "schema_version: 1\nsuperprojects:\n  - repo: github.com/sample/top\n  - repo: github.com/sample/other\nstandalone:\n  - repo: github.com/sample/missing\n"
	write := func(body string) {
		if err := os.WriteFile(file, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(manifest)
	run := func(args ...string) error {
		out.Reset()
		cmd := newRepoCmd(app)
		cmd.SetArgs(append(args, "--catalog", file))
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		cmd.SilenceUsage = true
		return cmd.Execute()
	}
	before := outer.Git("ls-files", "--stage")
	if err := run("tree", "--json"); err != nil {
		t.Fatal(err)
	}
	var p repo.Portfolio
	if err := json.Unmarshal(out.Bytes(), &p); err != nil || len(p.Roots) != 3 || len(p.Roots[0].Nodes) != 2 || len(p.Roots[1].Nodes) != 1 || strings.Contains(out.String(), "credential") {
		t.Fatal(out.String(), err)
	}
	n := p.Roots[0].Nodes[1]
	if n.Parent != "core/nested" || n.Path != "core/nested/pkg/lib" || n.State != "uninitialized" || n.Expanded || n.Update != "none" || p.Roots[1].Nodes[0].Policy != "lazy" || p.Roots[2].State != "not_found_locally" {
		t.Fatal(out.String())
	}
	if err := run("tree"); err != nil || !strings.Contains(out.String(), "\n    core/nested/pkg/lib [uninitialized · not expanded") {
		t.Fatal(out.String(), err)
	}
	if err := run("duplicates", "--json"); err != nil {
		t.Fatal(err)
	}
	var d triage.DuplicateReport
	if err := json.Unmarshal(out.Bytes(), &d); err != nil || len(d.Duplicates) != 1 || strings.Contains(out.String(), "do-not-print") {
		t.Fatal(out.String(), err)
	}
	row := d.Duplicates[0]
	if len(row.Memberships) != 2 || row.Path != old.Root || row.Refs.State != "not_checked" || len(row.Checkouts) != 2 || row.Usage == nil {
		t.Fatal(out.String())
	}
	found := false
	for _, c := range row.Checkouts {
		if c.Path == old.Root && c.Status != nil && c.Status.Untracked == 1 && c.IgnoredCount != nil && *c.IgnoredCount == 1 && c.Ignored[0].Path == ".env" && c.Ignored[0].Bytes == 12 {
			found = true
		}
	}
	if !found {
		t.Fatal(out.String())
	}
	if err := run("duplicates", "--check-remote", outer.Root); err == nil {
		t.Fatal("unrelated remote accepted")
	}
	if err := run("duplicates"); err != nil || !strings.Contains(out.String(), "ignored .env (12 B)") {
		t.Fatal(out.String(), err)
	}
	t.Run("advertisement does not clear ignored findings", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("POSIX git shim")
		}
		real, err := exec.LookPath("git")
		if err != nil {
			t.Fatal(err)
		}
		shim := t.TempDir()
		log := filepath.Join(shim, "queries")
		t.Setenv("PORTFOLIO_TEST_GIT", real)
		t.Setenv("PORTFOLIO_TEST_LOG", log)
		script := `#!/bin/sh
for arg in "$@"; do
  case "$arg" in
    ls-remote)
      pwd -P >> "$PORTFOLIO_TEST_LOG"
      exec "$PORTFOLIO_TEST_GIT" for-each-ref --format='%(objectname)%09%(refname)' refs/heads ;;
    fetch|push|clone) exit 99 ;;
  esac
done
exec "$PORTFOLIO_TEST_GIT" "$@"
`
		if err := os.WriteFile(filepath.Join(shim, "git"), []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", shim+string(os.PathListSeparator)+os.Getenv("PATH"))
		if err := run("duplicates", "--json", "--check-remote", old.Root, "--remote", "origin"); err != nil {
			t.Fatal(err)
		}
		queries, err := os.ReadFile(log)
		if err != nil || string(queries) != old.Root+"\n" || !strings.Contains(out.String(), `"comparison":"match"`) || !strings.Contains(out.String(), `"path":".env"`) || strings.Contains(out.String(), "do-not-print") {
			t.Fatalf("queries %q: %v, report %s", queries, err, out.String())
		}
	})
	t.Run("exclude independent Try and separately scanned foreign child", func(t *testing.T) {
		foreign := gittest.New(t)
		foreign.Git("-c", "protocol.file.allow=always", "submodule", "add", "-q", old.Root, "lib")
		member := filepath.Join(foreign.Root, "lib")
		foreign.GitIn(member, "remote", "set-url", "origin", "git@github.com:sample/lib.git")
		original := app.Cfg.Paths
		defer func() { app.Cfg.Paths = original }()
		app.Cfg.Paths.ScanRoots = append(app.Cfg.Paths.ScanRoots, member)
		app.Cfg.Paths.TriesRoot = filepath.Dir(old.Root)
		if err := run("duplicates"); err != nil || !strings.Contains(out.String(), "0 possible") {
			t.Fatal(out.String(), err)
		}
	})
	write(manifest + "  - repo: github.com/sample/lib\n")
	if err := run("duplicates"); err != nil || !strings.Contains(out.String(), "0 possible") {
		t.Fatal(out.String(), err)
	}
	if outer.Git("ls-files", "--stage") != before {
		t.Fatal("index changed")
	}
}
