package gitx

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/daviddwlee84/dev-cli/internal/pathx"
)

// SubmoduleCheckout is one initialized submodule checkout below a superproject.
type SubmoduleCheckout struct {
	// Path is relative to the outermost superproject, slash separated, and
	// includes nested parents ("dotfiles-all/dotfiles-unix").
	Path string
	// Parent is the relative path of the immediate superproject ("" for the
	// outermost one).
	Parent string
	// Root is the absolute checkout path.
	Root string
	Name string
}

// InitializedSubmodules lists the initialized submodule checkouts below dir,
// recursing into nested superprojects. It is a listing aid, not lifecycle
// authority: it reads the index and the .git markers only, never runs status
// and never fetches. Uninitialized gitlinks are omitted. A child whose path
// escapes its parent or whose .git marker is not its own root is skipped.
func InitializedSubmodules(ctx context.Context, dir string) ([]SubmoduleCheckout, error) {
	var out []SubmoduleCheckout
	var walk func(root, parent string, depth int) error
	walk = func(root, parent string, depth int) error {
		if depth > 32 || len(out) > 1024 {
			return errors.New("submodule graph exceeds inspection limit")
		}
		if _, err := os.Lstat(filepath.Join(root, ".gitmodules")); err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		entries, err := submoduleEntries(ctx, root)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if validateSubmodulePath(root, entry.Path) != nil {
				continue
			}
			child, err := pathx.CanonicalChild(root, filepath.Join(root, filepath.FromSlash(entry.Path)))
			if err != nil {
				continue
			}
			info, err := os.Lstat(child)
			if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
				continue
			}
			if _, err := os.Lstat(filepath.Join(child, ".git")); err != nil {
				continue
			}
			identity, err := Discover(ctx, child)
			if err != nil || !sameCanonicalPath(identity.Root, child) {
				continue
			}
			rel := filepath.ToSlash(filepath.Join(parent, entry.Path))
			out = append(out, SubmoduleCheckout{Path: rel, Parent: parent, Root: child, Name: entry.Name})
			if err := walk(child, rel, depth+1); err != nil {
				return fmt.Errorf("submodule %s: %w", rel, err)
			}
		}
		return nil
	}
	if err := walk(dir, "", 0); err != nil {
		return out, err
	}
	return out, nil
}
