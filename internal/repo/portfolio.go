package repo

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/daviddwlee84/dev-cli/internal/catalog"
	"github.com/daviddwlee84/dev-cli/internal/gitx"
	"go.yaml.in/yaml/v3"
)

// Portfolio describes portable intent joined with this host's observations.
// It is deliberately separate from the writable asset catalog.
type Portfolio struct {
	SchemaVersion int             `json:"schema_version"`
	Roots         []PortfolioRoot `json:"roots"`
	Diagnostics   []string        `json:"diagnostics"`
	clones        map[string][]string
	children      map[string]bool
}

type PortfolioRoot struct {
	Repo  string          `json:"repo" yaml:"repo"`
	Kind  string          `json:"kind" yaml:"-"`
	State string          `json:"state" yaml:"-"`
	Paths []string        `json:"paths" yaml:"-"`
	Nodes []PortfolioNode `json:"nodes" yaml:"-"`
}

type PortfolioNode struct {
	Parent   string `json:"parent"`
	Path     string `json:"path"`
	Name     string `json:"name"`
	Repo     string `json:"repo,omitempty"`
	Gitlink  string `json:"gitlink"`
	Update   string `json:"update,omitempty"`
	State    string `json:"state"`
	Expanded bool   `json:"expanded"`
	gitx.ModuleMetadata
}

var portableKey = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9.-]*(/[a-zA-Z0-9_.-]+){2,}$`)

func validKey(key string) bool {
	if !portableKey.MatchString(key) {
		return false
	}
	for part := range strings.SplitSeq(key, "/") {
		if part == "." || part == ".." {
			return false
		}
	}
	return true
}

// A match is a discovery hint, not an assertion of remote availability.
func PortfolioKey(raw string) string {
	if !strings.HasPrefix(raw, "https://") && !strings.HasPrefix(raw, "ssh://") && !strings.HasPrefix(raw, "git@") {
		return ""
	}
	key := catalog.NormalizeRemoteIdentity(raw)
	if !validKey(key) {
		return ""
	}
	return key
}

func readPortfolio(r io.Reader) ([]PortfolioRoot, error) {
	var manifest struct {
		Version       int             `yaml:"schema_version"`
		Superprojects []PortfolioRoot `yaml:"superprojects"`
		Standalone    []PortfolioRoot `yaml:"standalone"`
	}
	dec := yaml.NewDecoder(r)
	dec.KnownFields(true)
	if dec.Decode(&manifest) != nil || dec.Decode(new(any)) != io.EOF {
		return nil, errors.New("expected a single catalog YAML document with schema_version, superprojects and/or standalone")
	}
	roots := append(manifest.Superprojects, manifest.Standalone...)
	if manifest.Version != 1 || len(roots) == 0 {
		return nil, errors.New("catalog requires schema_version: 1 and at least one entry")
	}
	seen := map[string]bool{}
	for i := range roots {
		root := &roots[i]
		if !validKey(root.Repo) {
			return nil, fmt.Errorf("catalog entry %d: expected host/owner/repo", i+1)
		}
		root.Repo = catalog.NormalizeRemoteIdentity(root.Repo)
		if !validKey(root.Repo) || seen[root.Repo] {
			return nil, fmt.Errorf("catalog entry %d: invalid or duplicate repository", i+1)
		}
		seen[root.Repo] = true
		root.Kind = "standalone"
		if i < len(manifest.Superprojects) {
			root.Kind = "superproject"
		}
		root.Nodes = []PortfolioNode{}
	}
	return roots, nil
}

func DiscoverPortfolio(ctx context.Context, file string, roots []string) (Portfolio, error) {
	ctx = gitx.WithReadOnlyObservations(ctx)
	p := Portfolio{SchemaVersion: 1, Diagnostics: []string{}, clones: map[string][]string{}, children: map[string]bool{}}
	f, err := os.Open(file)
	if err != nil {
		return p, err
	}
	defer f.Close()
	p.Roots, err = readPortfolio(f)
	if err != nil {
		return p, err
	}
	opts := DefaultOptions()
	opts.Workers = 4
	opts.OnError = func(path string, _ error) { p.Diagnostics = append(p.Diagnostics, "discovery incomplete: "+path) }
	local, err := Discover(ctx, roots, opts)
	if err != nil {
		return p, err
	}
	for _, r := range local {
		if r.Bare || !r.HasGit {
			continue
		}
		if r.CommonDir == "" || r.MainRoot == "" {
			p.Diagnostics = append(p.Diagnostics, "invalid checkout: "+r.Path)
			continue
		}
		key := PortfolioKey(gitx.Remote(ctx, r.MainRoot, "origin"))
		if key != "" {
			p.clones[key] = append(p.clones[key], r.MainRoot)
		}
	}
	incomplete := len(p.Diagnostics) > 0
	for i := range p.Roots {
		root := &p.Roots[i]
		root.Paths = append([]string{}, p.clones[root.Repo]...)
		slices.Sort(root.Paths)
		switch len(root.Paths) {
		case 0:
			root.State = "not_found_locally"
			if incomplete {
				root.State = "unknown"
			}
		case 1:
			root.State = "available"
			if root.Kind == "superproject" {
				p.expand(ctx, root)
			}
		default:
			root.State = "ambiguous"
		}
	}
	return p, ctx.Err()
}

func (p *Portfolio) expand(ctx context.Context, root *PortfolioRoot) {
	edges, err := gitx.ModuleEdges(ctx, root.Paths[0])
	if err != nil {
		root.State = "partial"
		p.Diagnostics = append(p.Diagnostics, root.Repo+": incomplete indexed gitlink graph; inspect submodule status")
	}
	for _, e := range edges {
		key := PortfolioKey(e.Source)
		if e.State == "unknown" || key == "" {
			root.State = "partial"
			p.Diagnostics = append(p.Diagnostics, root.Repo+"/"+e.Path+": checkout or source identity unknown")
		}
		if e.Root != "" {
			p.children[e.Root] = true
		}
		root.Nodes = append(root.Nodes, PortfolioNode{Path: e.Path, Parent: e.Parent, Name: e.Name, Repo: key, Gitlink: e.Gitlink, Update: e.Update, State: e.State, Expanded: e.Expanded, ModuleMetadata: e.ModuleMetadata})
	}
}

type Membership struct {
	Superproject string `json:"superproject"`
	Root         string `json:"root"`
	Path         string `json:"path"`
	State        string `json:"state"`
}

type Duplicate struct {
	Repo        string       `json:"repo"`
	Path        string       `json:"path"`
	Memberships []Membership `json:"memberships"`
}

// Duplicates preserves every declaration, even if the gitlink isn't initialized.
func (p Portfolio) Duplicates() []Duplicate {
	keep := map[string]bool{}
	memberships := map[string][]Membership{}
	for _, r := range p.Roots {
		keep[r.Repo] = true
		for _, n := range r.Nodes {
			if n.Repo != "" {
				memberships[n.Repo] = append(memberships[n.Repo], Membership{r.Repo, r.Paths[0], n.Path, n.State})
			}
		}
	}
	var out []Duplicate
	for key, paths := range p.clones {
		if keep[key] || len(memberships[key]) == 0 {
			continue
		}
		for _, path := range paths {
			if p.children[path] {
				continue
			}
			// Never nominate a checkout inside a declared superproject, including
			// worktrees or unknown children reached through an extra scan root.
			nested := false
			for _, root := range p.Roots {
				for _, parent := range root.Paths {
					if rel, err := filepath.Rel(parent, path); err == nil && filepath.IsLocal(rel) {
						nested = true
					}
				}
			}
			if !nested {
				out = append(out, Duplicate{key, path, memberships[key]})
			}
		}
	}
	slices.SortFunc(out, func(a, b Duplicate) int { return strings.Compare(a.Path, b.Path) })
	return out
}
