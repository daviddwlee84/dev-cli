package triage

import (
	"context"
	"errors"
	"path/filepath"
	"slices"

	"github.com/daviddwlee84/dev-cli/internal/catalog"
	"github.com/daviddwlee84/dev-cli/internal/config"
	"github.com/daviddwlee84/dev-cli/internal/diskusage"
	"github.com/daviddwlee84/dev-cli/internal/gitx"
	"github.com/daviddwlee84/dev-cli/internal/pathx"
	"github.com/daviddwlee84/dev-cli/internal/repo"
)

const backupCaveat = "Not a backup or removal authorization. LFS, reflogs, external dependencies and restore are unverified."

type DuplicateReport struct {
	SchemaVersion int                    `json:"schema_version"`
	Duplicates    []DuplicateObservation `json:"duplicates"`
	Diagnostics   []string               `json:"diagnostics"`
	Limitations   string                 `json:"limitations"`
}

type DuplicateObservation struct {
	repo.Duplicate
	Usage       *diskusage.Usage        `json:"usage"`
	Checkouts   []DuplicateCheckout     `json:"checkouts"`
	Refs        gitx.DuplicateRefReport `json:"ref_inventory"`
	Diagnostics []string                `json:"diagnostics"`
}

type DuplicateCheckout struct {
	Path         string        `json:"path"`
	Status       *gitx.Status  `json:"status"`
	Tasks        int           `json:"tasks"`
	Sessions     int           `json:"sessions"`
	Ignored      []IgnoredFile `json:"ignored"`
	IgnoredCount *int          `json:"ignored_count"`
	Findings     []string      `json:"findings"`
}
type IgnoredFile struct {
	Path  string `json:"path"`
	Bytes int64  `json:"bytes"`
}

// InspectDuplicates never turns evidence from linked-worktree cleanup into
// permission to dispose of a clone. The only optional network action is scoped
// to an exact, independently discovered checkout.
func (s *Service) InspectDuplicates(ctx context.Context, p repo.Portfolio, checkPath, remote string) (DuplicateReport, error) {
	ctx = gitx.WithReadOnlyObservations(ctx)
	out := DuplicateReport{SchemaVersion: 1, Duplicates: []DuplicateObservation{}, Diagnostics: p.Diagnostics, Limitations: backupCaveat}
	if remote != "" && checkPath == "" {
		return out, errors.New("--remote requires --check-remote PATH")
	}
	if checkPath != "" && !filepath.IsAbs(checkPath) {
		return out, errors.New("--check-remote requires the absolute clone path shown by duplicates")
	}
	for _, r := range p.Roots {
		if r.State != "available" && r.Kind == "superproject" {
			out.Diagnostics = append(out.Diagnostics, r.Repo+": "+r.State)
		}
	}
	candidates := p.Duplicates()
	targets := []Target{}
	identities := map[string]gitx.Repo{}
	for _, d := range candidates {
		inside, err := pathx.Contains(config.Expand(s.cfg.Config.Paths.TriesRoot), d.Path)
		if err != nil {
			out.Diagnostics = append(out.Diagnostics, "Try ownership unknown: "+d.Path)
			continue
		}
		if inside {
			continue
		}
		g, err := gitx.Discover(ctx, d.Path)
		if err != nil || g.Root != d.Path || g.Bare || g.IsLinkedWorktree || repo.PortfolioKey(gitx.Remote(ctx, d.Path, "origin")) != d.Repo {
			out.Diagnostics = append(out.Diagnostics, "checkout identity changed: "+d.Path)
			continue
		}
		// A separately configured scan root may be a child of a superproject
		// not listed in this manifest. A matching origin alone is insufficient.
		parent, err := gitx.RunReadOnly(ctx, d.Path, "rev-parse", "--show-superproject-working-tree")
		if err != nil {
			out.Diagnostics = append(out.Diagnostics, "superproject ownership unknown: "+d.Path)
			continue
		}
		if parent != "" {
			continue
		}
		identities[d.Path] = g
		targets = append(targets, Target{Path: d.Path, RepositoryID: g.GitCommonDir, Kind: "repo"})
	}
	if checkPath != "" && identities[checkPath].Root == "" {
		return out, errors.New("--check-remote must match a listed independent clone exactly")
	}
	if len(targets) == 0 {
		return out, ctx.Err()
	}
	local, err := s.Collect(ctx, Options{Selection: targets})
	if err != nil {
		return out, err
	}
	for _, src := range local.Sources {
		if !src.Complete {
			out.Diagnostics = append(out.Diagnostics, "incomplete source: "+src.Name)
			if src.Name == "catalog" && checkPath != "" {
				return out, errors.New("cannot verify clone ownership: local catalog incomplete")
			}
		}
	}
	checked := false
	for _, d := range candidates {
		g, ok := identities[d.Path]
		if !ok {
			continue
		}
		row := DuplicateObservation{Duplicate: d, Checkouts: []DuplicateCheckout{}, Diagnostics: []string{}}
		isTry := false
		for _, item := range local.Items {
			if item.RepositoryID != g.GitCommonDir && item.RepositoryPath != d.Path {
				continue
			}
			if item.Kind == "try" {
				isTry = true
				break
			}
			if !item.Complete {
				row.Diagnostics = append(row.Diagnostics, "incomplete observation: "+item.Path)
			}
			if item.Scope != "checkout" {
				if len(item.Tasks) > 0 {
					row.Diagnostics = append(row.Diagnostics, "additional task claim")
				}
				continue
			}
			co := DuplicateCheckout{Path: item.Path, Status: item.Status, Tasks: len(item.Tasks), Sessions: len(item.Runtimes), Ignored: []IgnoredFile{}, Findings: []string{}}
			if item.Status != nil {
				co.IgnoredCount = new(len(item.Ignored))
			} else {
				co.Ignored = nil
			}
			for _, f := range item.Findings {
				co.Findings = append(co.Findings, f.Code)
			}
			for _, f := range item.Ignored {
				co.Ignored = append(co.Ignored, IgnoredFile{f.Path, f.Bytes})
			}
			row.Checkouts = append(row.Checkouts, co)
		}
		if isTry {
			continue
		}
		if !slices.ContainsFunc(row.Checkouts, func(c DuplicateCheckout) bool { return c.Path == d.Path }) {
			out.Diagnostics = append(out.Diagnostics, "checkout unavailable: "+d.Path)
			continue
		}
		usage, err := diskusage.Scan(ctx, diskusage.FromGit(g, len(row.Checkouts)))
		if err == nil {
			row.Usage = &usage
		}
		if err != nil || !usage.Complete {
			row.Diagnostics = append(row.Diagnostics, "size incomplete")
		}
		if len(row.Checkouts) > 1 {
			row.Diagnostics = append(row.Diagnostics, "linked worktrees share this Git store")
		}
		selected := checkPath == d.Path
		name := ""
		if selected {
			name = remote
		}
		row.Refs, err = gitx.DuplicateRefs(ctx, d.Path, d.Repo, name, selected, catalog.NormalizeRemoteIdentity)
		if err != nil {
			if selected || ctx.Err() != nil {
				return out, err
			}
			row.Refs = gitx.DuplicateRefReport{State: "unknown", Diagnostic: "local refs unavailable"}
		}
		checked = checked || selected
		out.Duplicates = append(out.Duplicates, row)
	}
	if checkPath != "" && !checked {
		return out, errors.New("selected path is not an observed independent clone")
	}
	return out, ctx.Err()
}
