package cli

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/daviddwlee84/dev-cli/internal/config"
	"github.com/daviddwlee84/dev-cli/internal/diskusage"
	"github.com/daviddwlee84/dev-cli/internal/gitx"
	"github.com/daviddwlee84/dev-cli/internal/inventory"
	"github.com/daviddwlee84/dev-cli/internal/repo"
	"github.com/daviddwlee84/dev-cli/internal/runtime"
	"github.com/daviddwlee84/dev-cli/internal/triage"
	"github.com/dustin/go-humanize"
	"github.com/spf13/cobra"
)

type diskOptions struct {
	ref, kind, minSize, age string
	paths                   []string
	top                     int
	refresh, json           bool
}

func newDiskCmd(app *App) *cobra.Command {
	create := func(name, desc string, top int) *cobra.Command {
		var opts diskOptions
		cmd := &cobra.Command{Use: name, Short: desc, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error { return opts.run(cmd.Context(), app, name) }}
		flags := cmd.Flags()
		flags.BoolVar(&opts.json, "json", false, "Emit a structured disk report")
		if name != "volumes" {
			flags.StringVar(&opts.ref, "repo", "", "Limit discovery to this repository and its worktrees")
			flags.StringArrayVar(&opts.paths, "path", nil, "Inspect an explicit path instead of default roots (repeatable)")
			flags.StringVar(&opts.kind, "kind", "", "Filter by rust, python, node, go, data, dev or other")
			flags.IntVar(&opts.top, "top", top, "Largest entries to show (0 for all)")
			flags.StringVar(&opts.minSize, "min-size", "0", "Minimum allocated size, e.g. 500MiB")
			flags.StringVar(&opts.age, "older-than", "", "Filter by newest file modification, e.g. 14d or 48h")
			flags.BoolVar(&opts.refresh, "refresh", false, "Bypass the two-minute local measurement cache")
		}
		return cmd
	}
	root := create("disk", "Inspect development storage and placement options", 10)
	root.AddCommand(create("volumes", "Show mounted storage, physical drives and free space", 0), create("scan", "Measure project outputs and developer caches", 0), create("advise", "Review rebuild costs and external storage options", 20))
	return root
}
func diskAge(s string) (time.Duration, error) {
	if s == "" {
		return 0, nil
	}
	if days, ok := strings.CutSuffix(s, "d"); ok {
		n, e := strconv.ParseUint(days, 10, 32)
		if e == nil && n <= 106751 {
			return time.Duration(n) * 24 * time.Hour, nil
		}
	}
	if d, e := time.ParseDuration(s); e == nil && d >= 0 {
		return d, nil
	}
	return 0, fmt.Errorf("invalid --older-than %q", s)
}

func (o diskOptions) roots(ctx context.Context, app *App, r *diskusage.Report) ([]diskusage.Root, error) {
	var roots []diskusage.Root
	for _, p := range o.paths {
		if strings.TrimSpace(p) == "" {
			return nil, fmt.Errorf("empty --path")
		}
		// Treat paths literally, including filenames containing dollar signs.
		if p == "~" || strings.HasPrefix(p, "~/") {
			home, e := os.UserHomeDir()
			if e != nil {
				return nil, e
			}
			p = filepath.Join(home, strings.TrimPrefix(strings.TrimPrefix(p, "~"), "/"))
		}
		roots = append(roots, diskusage.Root{Path: p, Kind: "path"})
	}
	if len(roots) > 0 && o.ref == "" {
		return roots, nil
	}
	all, err := repo.Discover(ctx, app.Cfg.DiscoveryRoots(), repo.DefaultOptions())
	if err != nil {
		return nil, err
	}
	all = repo.ExpandSubmodules(ctx, all, func(_ string, e error) { r.Warn(e) })
	if o.ref != "" {
		var matches []repo.Repo
		for _, x := range all {
			if o.ref == x.Name || o.ref == x.Display() || o.ref == x.Path {
				matches = append(matches, x)
			}
		}
		if len(matches) > 1 {
			return nil, fmt.Errorf("ambiguous --repo %q, use a full path", o.ref)
		}
		if len(matches) == 0 {
			x, _, e := repo.Resolve(ctx, app.Cfg.DiscoveryRoots(), o.ref)
			if e != nil {
				return nil, e
			}
			matches = []repo.Repo{x}
		}
		all = repo.ExpandSubmodules(ctx, matches, func(_ string, e error) { r.Warn(e) })
	} else {
		home, e := os.UserHomeDir()
		if e != nil {
			return nil, e
		}
		roots = append(roots, diskusage.KnownRoots(home, config.CacheHome())...)
		for _, item := range cacheItems() {
			roots = append(roots, diskusage.Root{Path: item.path, Kind: "dev", Name: item.name, Cost: "low"})
		}
	}
	for _, x := range all {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if !x.HasGit {
			if !x.Bare {
				roots = append(roots, diskusage.Checkout(x.Path)...)
			}
			continue
		}
		trees, e := gitx.Worktrees(ctx, x.Path)
		if e != nil {
			r.Warn(e)
			if !x.Bare {
				roots = append(roots, diskusage.Checkout(x.Path)...)
			}
			continue
		}
		for _, wt := range trees {
			if wt.Prunable || wt.Bare {
				continue
			}
			roots = append(roots, diskusage.Checkout(wt.Path)...)
		}
	}
	return roots, nil
}

func diskActivity(ctx context.Context, app *App, path string) string {
	if path == "" {
		return "unknown"
	}
	if ctx.Err() != nil {
		return "unknown"
	}
	g, err := gitx.Discover(ctx, path)
	if err != nil {
		return "unknown"
	}
	if inventory.IsClaudeHarnessWorktree(g.MainRoot, path) {
		return "busy"
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	st, e := gitx.StatusOf(ctx, path)
	if e != nil {
		return "unknown"
	}
	if st.Dirty() {
		return "busy"
	}
	occ, e := runtime.InspectOccupancy(ctx, app.Runtime(), path, runtime.OccupancyOptions{InspectProcesses: true})
	if len(occ.Sessions) > 0 || len(occ.Agents) > 0 {
		return "busy"
	}
	if e != nil || !occ.SessionList.Observed() || occ.SessionCoverageErr != nil || !occ.AgentActivityList.Observed() {
		return "unknown"
	}
	return "idle"
}

func (o diskOptions) run(ctx context.Context, app *App, mode string) error {
	if o.top < 0 {
		return fmt.Errorf("--top must be non-negative")
	}
	if !slices.Contains([]string{"", "rust", "python", "node", "go", "data", "dev", "other"}, o.kind) {
		return fmt.Errorf("unknown --kind %q", o.kind)
	}
	minSize, err := humanize.ParseBytes(o.minSize)
	if err != nil && mode != "volumes" {
		return fmt.Errorf("--min-size: %w", err)
	}
	age, err := diskAge(o.age)
	if err != nil {
		return err
	}
	now := time.Now()
	r := diskusage.Report{Filter: o.kind, Measured: now, Items: []diskusage.Finding{}, Volumes: []diskusage.Volume{}, Warnings: []string{}}
	probeCtx, stop := context.WithTimeout(ctx, 15*time.Second)
	r.Probe(probeCtx)
	stop()
	if mode != "volumes" {
		roots, e := o.roots(ctx, app, &r)
		if e != nil {
			return e
		}
		if o.kind != "" {
			roots = slices.DeleteFunc(roots, func(root diskusage.Root) bool {
				return root.Kind != "path" && root.Kind != "repo" && root.Kind != o.kind
			})
		}
		cache := filepath.Join(cacheRoot(), "disk-report-v1.json")
		scanCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
		defer cancel()
		r.Measure(scanCtx, roots, cache, o.refresh || mode == "advise" || len(o.paths) > 0)
		r.Items = slices.DeleteFunc(r.Items, func(f diskusage.Finding) bool {
			return f.Logical == 0 || o.kind != "" && o.kind != f.Kind || uint64(f.Size()) < minSize || age > 0 && (f.Modified.IsZero() || now.Sub(f.Modified) < age)
		})
		slices.SortStableFunc(r.Items, func(a, b diskusage.Finding) int { return cmp.Compare(b.Size(), a.Size()) })
		if o.top > 0 && len(r.Items) > o.top {
			r.Items = r.Items[:o.top]
		}
		activity := map[string]string{}
		budget, end := context.WithTimeout(ctx, 10*time.Second)
		defer end()
		for i := range r.Items {
			f := &r.Items[i]
			if f.Cost != "build" && f.Cost != "low" {
				continue
			}
			if r.Cached {
				f.Activity = "unknown"
				continue
			}
			if _, ok := activity[f.Owner]; !ok {
				activity[f.Owner] = diskActivity(budget, app, f.Owner)
			}
			f.Activity = activity[f.Owner]
		}
		r.Advise(now)
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if o.json {
		return json.NewEncoder(app.Out).Encode(r)
	}
	renderDiskReport(app, mode, r)
	return nil
}

func renderDiskReport(app *App, mode string, r diskusage.Report) {
	safe := triage.SafeText
	t := app.newTable("VOLUME", "DEVICE", "PHYSICAL", "MEDIA", "SOURCE", "LOCATION", "BUS", "FS", "MODE", "TOTAL", "FREE", "STATUS")
	for _, v := range r.Volumes {
		free := "?"
		if v.Free >= 0 {
			free = humanBytes(v.Free)
		}
		access := "RO/?"
		if v.Writable {
			access = "RW"
		}
		location := v.Location
		if v.Backing != "" {
			location += " on " + v.Backing
		}
		t.Add(safe(v.Mount), safe(v.Device), safe(v.Physical), v.Media, v.Evidence, safe(location), safe(v.Bus), safe(v.FS), access, humanBytes(v.Total), free, v.Status)
	}
	t.Render(app.Out)
	if r.Cached {
		fmt.Fprintln(app.Out, "Cached measurements from", r.Measured.Format(time.RFC3339))
	}
	if mode != "volumes" {
		t = app.newTable("SIZE", "KIND", "TYPE", "NEWEST", "PATH", "ADVICE")
		for _, f := range r.Items {
			advice := f.Advice
			if f.Destination != "" {
				advice += " → " + f.Destination
			}
			size := humanBytes(f.Size())
			if f.Allocated == nil {
				size += "*"
			}
			t.Add(size, safe(f.Kind), safe(f.Name), f.Modified.Local().Format("2006-01-02"), safe(config.Contract(f.Path)), safe(advice))
		}
		t.Render(app.Out)
		fmt.Fprintln(app.Out, "Allocated file sizes (* logical). Shared blocks may reduce savings. Newest is modification time, not last use.")
	}
	for _, w := range r.Warnings {
		fmt.Fprintln(app.Err, "disk:", safe(w))
	}
}
