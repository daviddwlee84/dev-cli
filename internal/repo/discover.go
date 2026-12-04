// Package repo discovers the repositories a user actually owns by walking the
// configured scan roots. It answers "what projects do I have?", which is a
// different question from "what am I working on?" — that one belongs to
// package task.
package repo

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/daviddwlee84/dev-cli/internal/gitx"
	"github.com/daviddwlee84/dev-cli/internal/pathx"
)

// Repo is one discovered repository.
type Repo struct {
	// Name is the directory basename, which is how users refer to it.
	Name string
	// Path is the absolute path reached through the scan root. It may be a
	// symlink from a bootstrap index; commands intentionally keep that human
	// navigation path rather than replacing it with the physical one.
	Path string
	// RealPath is the physical checkout path.
	RealPath string
	// Symlink reports that Path is an alias to RealPath.
	Symlink bool
	// Root is the scan root it was found under.
	Root string
	// Category is the path between the scan root and the repo ("Quant",
	// "Web/Frontend"), empty for a repo sitting directly in the root. It is
	// human organisation metadata, preserved for `dev graduate` to place new
	// projects consistently.
	Category string
	// GitDir is this checkout's administrative directory; CommonDir is shared
	// by every linked worktree of the clone.
	GitDir    string
	CommonDir string
	MainRoot  string
	// Bare reports a bare repository (a worktree hub).
	Bare bool
	// HasGit distinguishes a real repo from a plain directory that was found
	// in a scan root; non-repos are reported so `dev repo list` can offer to
	// initialise them.
	HasGit bool
	// Superproject is the discovered outermost repository path when this row
	// is an initialized submodule checkout added by ExpandSubmodules.
	Superproject string
	// SubmodulePath is the slash-separated path relative to Superproject.
	SubmodulePath string
}

// Display renders "Category/Name" or just "Name".
func (r Repo) Display() string {
	if r.Category == "" {
		return r.Name
	}
	return r.Category + "/" + r.Name
}

// Options tunes discovery.
type Options struct {
	// Workers bounds Git identity probes; zero retains serial CLI behavior.
	Workers int
	// OnCandidate reports a filesystem candidate before Git identity is known.
	// It must never be used as authority for a mutation.
	OnCandidate func(Repo)

	// OnError optionally reports skipped filesystem observations to auditing callers.
	OnError func(string, error)

	// MaxDepth limits how deep below a scan root a repo may be found. The
	// default layout is <root>/<Category>/<Repo>, so 2 suffices; 3 leaves room
	// for a nested grouping without walking an entire home directory.
	MaxDepth int
	// IncludeNonRepos reports plain directories alongside repositories.
	IncludeNonRepos bool
	// Fast avoids per-repository git subprocesses. It is intended for shell
	// completion: direct .git-file checkouts are skipped as linked worktrees and
	// symlink aliases are deduplicated by their physical path.
	Fast bool
}

// DefaultOptions is the discovery configuration used by dev's commands.
func DefaultOptions() Options { return Options{MaxDepth: 3} }

// CompletionOptions trades full Git metadata for interactive latency.
func CompletionOptions() Options { return Options{MaxDepth: 3, Fast: true} }

// skipDirs are never descended into. These are large, never contain a project
// the user organises by hand, and walking them dominates scan time.
var skipDirs = map[string]bool{
	"node_modules": true, ".venv": true, "venv": true, "target": true,
	"vendor": true, "__pycache__": true, ".tox": true, "dist": true,
	"build": true, ".next": true, ".cache": true, ".terraform": true,
	"Library": true, ".Trash": true,
}

// PathDiscoverableFromRoot reports whether the normal discovery walk can reach
// a repository at candidate from root. It mirrors the walk's depth and skipped
// directory policy without requiring the not-yet-created repository to exist.
func PathDiscoverableFromRoot(root, candidate string, opts Options) (bool, error) {
	if opts.MaxDepth <= 0 {
		opts.MaxDepth = DefaultOptions().MaxDepth
	}
	canonicalRoot, err := pathx.Canonical(root)
	if err != nil {
		return false, err
	}
	canonicalCandidate, err := pathx.Canonical(candidate)
	if err != nil {
		return false, err
	}
	absoluteRoot, err := filepath.Abs(root)
	if err != nil {
		return false, err
	}
	if info, lstatErr := os.Lstat(absoluteRoot); lstatErr == nil && info.Mode()&os.ModeSymlink != 0 && canonicalCandidate != canonicalRoot {
		// WalkDir can inspect a symlinked root itself, but it never follows that
		// symlink into child repositories.
		return false, nil
	}
	if alias, err := discoverableSymlinkAlias(absoluteRoot, canonicalCandidate, opts); err != nil || alias {
		return alias, err
	}
	rel, err := filepath.Rel(canonicalRoot, canonicalCandidate)
	if err != nil || rel == ".." || filepath.IsAbs(rel) || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false, nil
	}
	if rel == "." {
		return true, nil
	}
	components := strings.Split(rel, string(filepath.Separator))
	if len(components) > opts.MaxDepth {
		return false, nil
	}
	for _, component := range components {
		if skipDirs[component] || (strings.HasPrefix(component, ".") && component != ".bare") {
			return false, nil
		}
	}
	return true, nil
}

func canonicalSymlinkTarget(path string) (string, error) {
	target, err := os.Readlink(path)
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(path), target)
	}
	return pathx.Canonical(filepath.Clean(target))
}

func discoverableSymlinkAlias(root, canonicalCandidate string, opts Options) (bool, error) {
	if _, err := os.Lstat(root); err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	found := false
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		isRoot := path == root
		rel := "."
		depth := 0
		if !isRoot {
			rel, _ = filepath.Rel(root, path)
			depth = len(strings.Split(rel, string(filepath.Separator)))
		}
		name := entry.Name()
		if !isRoot && (skipDirs[name] || (strings.HasPrefix(name, ".") && name != ".bare")) {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 {
			if depth <= opts.MaxDepth {
				if target, err := canonicalSymlinkTarget(path); err == nil && target == canonicalCandidate {
					found = true
					return fs.SkipAll
				}
			}
			return nil
		}
		if entry.IsDir() && isRepoDir(path) {
			return filepath.SkipDir
		}
		if entry.IsDir() && depth >= opts.MaxDepth {
			return filepath.SkipDir
		}
		return nil
	})
	if err == fs.SkipAll {
		return found, nil
	}
	return found, err
}

// Discover walks every root and returns the repositories found, sorted by
// display name. Unreadable directories are skipped rather than fatal — a scan
// root that has been unmounted must not break `dev ls`.
func Discover(ctx context.Context, roots []string, opts Options) ([]Repo, error) {
	if opts.MaxDepth <= 0 {
		opts.MaxDepth = DefaultOptions().MaxDepth
	}
	seen := map[string]bool{}
	// clone identities stop a physical path and a symlink index from showing
	// the same repository twice. The first scan root wins, which lets users
	// choose whether the curated index or the physical hierarchy is their UI
	// simply by ordering scan_roots.
	identities := map[string]bool{}
	var out []Repo

	for _, root := range roots {
		info, err := os.Stat(root)
		if err != nil || !info.IsDir() {
			if opts.OnError != nil && err != nil {
				opts.OnError(root, err)
			}
			continue // a missing scan root is normal on a fresh machine
		}
		rootClean := filepath.Clean(root)

		err = filepath.WalkDir(rootClean, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				if opts.OnError != nil {
					opts.OnError(path, err)
				}
				return nil // unreadable entry: skip, keep walking
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			isRoot := path == rootClean
			name := d.Name()
			isLink := d.Type()&os.ModeSymlink != 0
			isDir := d.IsDir()
			if isLink {
				// WalkDir does not follow symlinks. Inspect a direct symlink to
				// a repository, but do not recurse through arbitrary symlinked
				// containers — bootstrap does that with cycle detection.
				if info, err := os.Stat(path); err == nil {
					isDir = info.IsDir()
				}
			}
			if !isDir {
				return nil
			}
			if !isRoot && (skipDirs[name] || (strings.HasPrefix(name, ".") && name != ".bare")) {
				return filepath.SkipDir
			}

			rel := "."
			depth := 0
			if !isRoot {
				rel, _ = filepath.Rel(rootClean, path)
				depth = len(strings.Split(rel, string(filepath.Separator)))
			}

			if isRepoDir(path) {
				real, _ := filepath.EvalSymlinks(path)
				if real == "" {
					real = path
				}
				bare := isBareDir(path)
				identity, gitDir, commonDir, mainRoot := real, real, real, real
				if !bare && opts.Fast && gitEntryIsFile(path) {
					// A direct .git file at a discovered root is a linked
					// worktree. Submodules are already hidden below their parent
					// repository because discovery never descends into one.
					return filepath.SkipDir
				}

				if !seen[path] && !identities[identity] {
					seen[path], identities[identity] = true, true
					out = append(out, Repo{
						Name:      name,
						Path:      path,
						RealPath:  real,
						Symlink:   isLink,
						Root:      rootClean,
						Category:  filepath.ToSlash(filepath.Dir(rel)),
						GitDir:    gitDir,
						CommonDir: commonDir,
						MainRoot:  mainRoot,
						Bare:      bare,
						HasGit:    true,
					})
				}
				if opts.OnCandidate != nil && !gitEntryIsFile(path) {
					category := filepath.ToSlash(filepath.Dir(rel))
					if category == "." {
						category = ""
					}
					opts.OnCandidate(Repo{Name: name, Path: path, RealPath: real, Root: rootClean, Category: category, HasGit: true, Bare: bare})
				}
				// Never descend into a repo: its subdirectories are source
				// code, and any nested .git is a submodule or a worktree that
				// belongs to this repo, not a project of its own.
				return filepath.SkipDir
			}
			if depth >= opts.MaxDepth {
				return filepath.SkipDir
			}
			if opts.IncludeNonRepos && depth == 1 {
				if !seen[path] {
					seen[path] = true
					out = append(out, Repo{Name: name, Path: path, Root: rootClean, Category: ""})
				}
			}
			return nil
		})
		if err != nil && ctx.Err() != nil {
			return out, ctx.Err()
		}
	}

	if !opts.Fast {
		workers := min(max(1, opts.Workers), 8)
		jobs := make(chan int)
		linked := make([]bool, len(out))
		var wg sync.WaitGroup
		for n := 0; n < workers; n++ {
			wg.Go(func() {
				for i := range jobs {
					r := &out[i]
					if !r.HasGit || r.Bare {
						continue
					}
					if g, err := gitx.Discover(ctx, r.Path); err == nil {
						linked[i] = g.IsLinkedWorktree
						r.GitDir, r.CommonDir, r.MainRoot, r.RealPath = g.GitDir, g.GitCommonDir, g.MainRoot, g.MainRoot
					}
				}
			})
		}
		for i := range out {
			jobs <- i
		}
		close(jobs)
		wg.Wait()
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		accepted := make([]Repo, 0, len(out))
		ids := map[string]bool{}
		for i, r := range out {
			key := r.CommonDir
			if key == "" {
				key = r.Path
			}
			if linked[i] || ids[key] {
				continue
			}
			ids[key] = true
			accepted = append(accepted, r)
		}
		out = accepted
	}

	for i := range out {
		if out[i].Category == "." {
			out[i].Category = ""
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
		}
		return out[i].Path < out[j].Path
	})
	return out, nil
}

// isRepoDir reports whether path is a repository root: it holds a .git entry
// (directory for a normal clone, file for a linked worktree or submodule).
func isRepoDir(path string) bool {
	if _, err := os.Lstat(filepath.Join(path, ".git")); err == nil {
		return true
	}
	return isBareDir(path)
}

func gitEntryIsFile(path string) bool {
	info, err := os.Lstat(filepath.Join(path, ".git"))
	return err == nil && info.Mode().IsRegular()
}

// isBareDir recognises a bare repository by its skeleton, without shelling out.
func isBareDir(path string) bool {
	for _, marker := range []string{"HEAD", "objects", "refs"} {
		if _, err := os.Stat(filepath.Join(path, marker)); err != nil {
			return false
		}
	}
	return true
}

// Resolve finds a repo by name, display name, or path.
//
// Matching is deliberately layered: an exact name or path wins outright, and
// only then does a substring search run — so a repo literally named "web"
// is never shadowed by "web-frontend".
func Resolve(ctx context.Context, roots []string, ref string) (Repo, []Repo, error) {
	return resolve(ctx, roots, ref, DefaultOptions())
}

// ResolveCompletion resolves the same references without launching one Git
// process per repository in the scan roots.
func ResolveCompletion(ctx context.Context, roots []string, ref string) (Repo, []Repo, error) {
	return resolve(ctx, roots, ref, CompletionOptions())
}

func resolve(ctx context.Context, roots []string, ref string, opts Options) (Repo, []Repo, error) {
	if abs, err := filepath.Abs(ref); err == nil {
		if g, err := gitx.Discover(ctx, abs); err == nil {
			real, _ := filepath.EvalSymlinks(abs)
			if real == "" {
				real = g.MainRoot
			}
			// Preserve an explicit navigation alias. The caller named this
			// path on purpose; resolving it to the physical checkout would
			// defeat a bootstrap symlink catalog.
			return Repo{
				Name: filepath.Base(abs), Path: abs, RealPath: real,
				Symlink: real != abs, CommonDir: g.GitCommonDir, HasGit: true, Bare: g.Bare,
			}, nil, nil
		}
	}
	all, err := Discover(ctx, roots, opts)
	if err != nil {
		return Repo{}, nil, err
	}
	for _, r := range all {
		if r.Name == ref || r.Display() == ref || r.Path == ref {
			return r, nil, nil
		}
	}
	needle := strings.ToLower(ref)
	var hits []Repo
	for _, r := range all {
		if strings.Contains(strings.ToLower(r.Display()), needle) {
			hits = append(hits, r)
		}
	}
	switch len(hits) {
	case 1:
		return hits[0], nil, nil
	case 0:
		return Repo{}, nil, &NotFoundError{Ref: ref}
	default:
		return Repo{}, hits, &AmbiguousError{Ref: ref, Candidates: hits}
	}
}

// NotFoundError reports a repo reference that matched nothing.
type NotFoundError struct{ Ref string }

func (e *NotFoundError) Error() string { return "no repository matching " + e.Ref }

// AmbiguousError reports a repo reference that matched several repos.
type AmbiguousError struct {
	Ref        string
	Candidates []Repo
}

func (e *AmbiguousError) Error() string {
	names := make([]string, len(e.Candidates))
	for i, c := range e.Candidates {
		names[i] = c.Display()
	}
	return e.Ref + " is ambiguous: " + strings.Join(names, ", ")
}
