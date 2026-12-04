package gitx_test

import (
	"path/filepath"
	"testing"

	"github.com/daviddwlee84/dev-cli/internal/gitx"
	"github.com/daviddwlee84/dev-cli/internal/gitx/gittest"
)

func TestInitializedSubmodulesRecursesAndSkipsUninitialized(t *testing.T) {
	t.Setenv("GIT_ALLOW_PROTOCOL", "file")
	leaf, mid, other, top := gittest.New(t), gittest.New(t), gittest.New(t), gittest.New(t)
	mid.Git("submodule", "add", leaf.Root, "libs/leaf")
	mid.Git("commit", "-am", "test: leaf")
	top.Git("submodule", "add", mid.Root, "group/mid")
	top.Git("submodule", "add", other.Root, "absent")
	top.Git("commit", "-am", "test: children")
	top.Git("submodule", "update", "--init", "--recursive")
	top.Git("submodule", "deinit", "-f", "absent")

	got, err := gitx.InitializedSubmodules(t.Context(), top.Root)
	if err != nil {
		t.Fatal(err)
	}
	want := []struct{ path, parent string }{{"group/mid", ""}, {"group/mid/libs/leaf", "group/mid"}}
	if len(got) != len(want) {
		t.Fatalf("checkouts = %+v, want %d", got, len(want))
	}
	for i, w := range want {
		if got[i].Path != w.path || got[i].Parent != w.parent {
			t.Fatalf("checkout %d = %+v, want %+v", i, got[i], w)
		}
		if root, _ := filepath.EvalSymlinks(filepath.Join(top.Root, filepath.FromSlash(w.path))); got[i].Root != root && got[i].Root != filepath.Join(top.Root, filepath.FromSlash(w.path)) {
			t.Fatalf("root = %s", got[i].Root)
		}
	}
}

func TestInitializedSubmodulesWithoutGitmodules(t *testing.T) {
	plain := gittest.New(t)
	got, err := gitx.InitializedSubmodules(t.Context(), plain.Root)
	if err != nil || len(got) != 0 {
		t.Fatalf("got %+v, %v", got, err)
	}
}
