package gitx

import (
	"context"
	"errors"
	"fmt"
	"io"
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
	edges, err := walkCheckouts(ctx, dir, false)
	var out []SubmoduleCheckout
	for _, edge := range edges {
		out = append(out, edge.SubmoduleCheckout)
	}
	return out, err
}

type ModuleMetadata struct {
	Policy string `json:"x_policy,omitempty"`
	Tier   string `json:"x_tier,omitempty"`
	Role   string `json:"x_role,omitempty"`
}

// ModuleEdge is a listing observation, never evidence for cleanup or updates.
type ModuleEdge struct {
	SubmoduleCheckout
	ModuleMetadata
	Gitlink, Update, State string
	Expanded               bool
	Source                 string `json:"-"`
}

// ModuleEdges includes uninitialized gitlinks and reads each parent's own index.
func ModuleEdges(ctx context.Context, dir string) ([]ModuleEdge, error) {
	return walkCheckouts(ctx, dir, true)
}

func walkCheckouts(ctx context.Context, dir string, all bool) ([]ModuleEdge, error) {
	var out []ModuleEdge
	var partial error
	var walk func(string, string, int) error
	walk = func(root, parent string, depth int) error {
		if depth > 32 {
			return errors.New("submodule graph exceeds inspection limit")
		}
		var metadata map[string]ModuleMetadata
		if all {
			metadata = make(map[string]ModuleMetadata)
		} else if _, err := os.Lstat(filepath.Join(root, ".gitmodules")); err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		entries, err := indexedSubmodules(ctx, root, metadata)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if err := ctx.Err(); err != nil {
				return err
			}
			child, state := checkoutState(ctx, root, entry.Path)
			if !all && state != "available" {
				continue
			}
			if len(out) >= 1024 {
				return errors.New("submodule graph exceeds inspection limit")
			}
			rel := filepath.ToSlash(filepath.Join(parent, entry.Path))
			edge := ModuleEdge{SubmoduleCheckout: SubmoduleCheckout{Path: rel, Parent: parent, Root: child, Name: entry.Name}, State: state, ModuleMetadata: metadata[entry.Name], Gitlink: entry.Gitlink, Update: entry.Update}
			if all {
				edge.Source, _ = SubmoduleSourceURL(ctx, root, entry.URL)
			}
			index := len(out)
			out = append(out, edge)
			if state == "available" {
				if err := walk(child, rel, depth+1); err != nil {
					if !all || ctx.Err() != nil || len(out) >= 1024 {
						return fmt.Errorf("submodule %s: %w", rel, err)
					}
					// A broken nested index does not hide independent siblings.
					if partial == nil {
						partial = fmt.Errorf("submodule %s: %w", rel, err)
					}
				} else {
					out[index].Expanded = true
				}
			}
		}
		return nil
	}
	err := walk(dir, "", 0)
	return out, errors.Join(err, partial)
}

func checkoutState(ctx context.Context, root, path string) (string, string) {
	if validateSubmodulePath(root, path) != nil {
		return "", "unknown"
	}
	child, err := pathx.CanonicalChild(root, filepath.Join(root, filepath.FromSlash(path)))
	if err != nil {
		return "", "unknown"
	}
	info, err := os.Lstat(child)
	if os.IsNotExist(err) {
		return "", "uninitialized"
	}
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", "unknown"
	}
	marker, err := os.Lstat(filepath.Join(child, ".git"))
	if os.IsNotExist(err) {
		dir, e := os.Open(child)
		if e != nil {
			return "", "unknown"
		}
		defer dir.Close()
		if _, e = dir.Readdirnames(1); e == io.EOF {
			return "", "uninitialized"
		}
		return "", "unknown"
	}
	if err != nil || marker.Mode()&os.ModeSymlink != 0 {
		return "", "unknown"
	}
	identity, err := Discover(ctx, child)
	if err != nil || !sameCanonicalPath(identity.Root, child) {
		return "", "unknown"
	}
	return child, "available"
}
