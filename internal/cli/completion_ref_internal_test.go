package cli

import (
	"testing"

	"github.com/daviddwlee84/dev-cli/internal/repo"
)

func TestRepoCompletionRefMatchesNameAndCaseInsensitiveDisplay(t *testing.T) {
	printing := repo.Repo{Name: "3d-printing", Category: "Personal", Path: "/p/Personal/3d-printing"}
	tools := repo.Repo{Name: "tools", Category: "Work", Path: "/p/Work/tools"}
	dupA := repo.Repo{Name: "demo", Category: "Personal", Path: "/p/Personal/demo"}
	dupB := repo.Repo{Name: "demo", Category: "Work", Path: "/p/Work/demo"}
	all := []repo.Repo{printing, tools, dupA, dupB}

	cases := []struct {
		target repo.Repo
		typed  string
		want   string
		ok     bool
	}{
		{printing, "3d-", "3d-printing", true},
		{printing, "3D-", "3D-printing", true},
		{printing, "per", "personal/3d-printing", true},
		{tools, "work/t", "work/tools", true},
		// A duplicate bare name would resolve to the first exact match, so it
		// must not be offered as a shortcut.
		{dupA, "dem", "", false},
		{printing, "print", "", false},
	}
	for _, tc := range cases {
		got, ok := repoCompletionRef(all, tc.target, tc.typed)
		if got != tc.want || ok != tc.ok {
			t.Errorf("repoCompletionRef(%s, %q) = %q, %v; want %q, %v", tc.target.Display(), tc.typed, got, ok, tc.want, tc.ok)
		}
	}
}
