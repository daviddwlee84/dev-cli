package repo_test

import (
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/daviddwlee84/dev-cli/internal/repo"
)

func TestExpandSubmodulesAddsChildRows(t *testing.T) {
	t.Setenv("GIT_ALLOW_PROTOCOL", "file")
	scan := t.TempDir()
	sources := t.TempDir()
	git := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", "-c", "init.defaultBranch=main"}, args...)...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	child := filepath.Join(sources, "child")
	git(sources, "init", "-q", "child")
	git(child, "commit", "-q", "--allow-empty", "-m", "init")
	top := filepath.Join(scan, "Group", "super")
	git(scan, "init", "-q", filepath.Join("Group", "super"))
	git(top, "commit", "-q", "--allow-empty", "-m", "init")
	git(top, "submodule", "add", "-q", child, "core/child")
	git(top, "commit", "-q", "-m", "child")

	found, err := repo.Discover(t.Context(), []string{scan}, repo.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 {
		t.Fatalf("plain discovery = %+v, want only the superproject", found)
	}
	expanded := repo.ExpandSubmodules(t.Context(), found, nil)
	if len(expanded) != 2 {
		t.Fatalf("expanded = %+v", expanded)
	}
	var row repo.Repo
	for _, r := range expanded {
		if r.Name == "child" {
			row = r
		}
	}
	if row.SubmodulePath != "core/child" || row.Superproject != found[0].Path || !row.HasGit {
		t.Fatalf("child row = %+v", row)
	}
	if row.Display() != "Group/super/core/child" {
		t.Fatalf("display = %q", row.Display())
	}
	if again := repo.ExpandSubmodules(t.Context(), expanded, nil); len(again) != 2 {
		t.Fatalf("expansion is not idempotent: %+v", again)
	}
}
