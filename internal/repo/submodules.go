package repo

import (
	"context"
	"path"
	"sort"
	"strings"

	"github.com/daviddwlee84/dev-cli/internal/gitx"
)

// ExpandSubmodules appends the initialized submodule checkouts of every
// discovered repository, including nested ones, as rows of their own. Discovery
// never descends into a repository, so without this a superproject hides its
// children's dirty work and local-only branches from listings.
//
// Child rows carry Superproject/SubmodulePath and a Category of
// "<superproject display>/<parent directories>" so they sort and filter next to
// their parent. Bare repositories, plain directories and rows already marked as
// submodules are not expanded. A superproject whose graph cannot be read is
// reported through onError and keeps only its own row.
func ExpandSubmodules(ctx context.Context, repos []Repo, onError func(string, error)) []Repo {
	out := append([]Repo(nil), repos...)
	seen := map[string]bool{}
	for _, r := range repos {
		seen[r.Path] = true
	}
	for _, parent := range repos {
		if !parent.HasGit || parent.Bare || parent.Superproject != "" {
			continue
		}
		children, err := gitx.InitializedSubmodules(ctx, parent.Path)
		if err != nil && onError != nil {
			onError(parent.Path, err)
		}
		for _, child := range children {
			if seen[child.Root] {
				continue
			}
			seen[child.Root] = true
			category := parent.Display()
			if dir := path.Dir(child.Path); dir != "." {
				category += "/" + dir
			}
			row := Repo{
				Name: path.Base(child.Path), Path: child.Root, RealPath: child.Root,
				Root: parent.Root, Category: category, HasGit: true,
				Superproject: parent.Path, SubmodulePath: child.Path,
			}
			if identity, err := gitx.Discover(ctx, child.Root); err == nil {
				row.GitDir, row.CommonDir, row.MainRoot = identity.GitDir, identity.GitCommonDir, identity.MainRoot
			}
			out = append(out, row)
		}
		if ctx.Err() != nil {
			return out
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
		}
		return out[i].Path < out[j].Path
	})
	return out
}
