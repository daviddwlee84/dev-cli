package diskusage

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/daviddwlee84/dev-cli/internal/safefile"
	"github.com/pelletier/go-toml/v2"
)

// Root identifies a scan boundary, with an optional known cache classification.
type Root struct{ Path, Kind, Name, Cost string }

// Finding is a disjoint bucket. Null byte estimates are deliberately unknown.
type Finding struct {
	Path        string    `json:"path"`
	Owner       string    `json:"checkout,omitempty"`
	Kind        string    `json:"kind"`
	Name        string    `json:"name"`
	Cost        string    `json:"rebuild_cost"`
	Logical     int64     `json:"logical_bytes"`
	Allocated   *int64    `json:"allocated_bytes"`
	Estimate    *int64    `json:"estimated_reclaimable_bytes"`
	Modified    time.Time `json:"newest_mtime"`
	Complete    bool      `json:"complete"`
	Activity    string    `json:"activity,omitempty"`
	Advice      string    `json:"advice"`
	Destination string    `json:"suggested_volume,omitempty"`
}

func (f Finding) Size() int64 {
	if f.Allocated != nil {
		return *f.Allocated
	}
	return f.Logical
}

type Report struct {
	Filter   string    `json:"-"`
	Volumes  []Volume  `json:"volumes"`
	Items    []Finding `json:"items"`
	Warnings []string  `json:"warnings"`
	Measured time.Time `json:"measured_at"`
	Cached   bool      `json:"cached"`
}

func (r *Report) Warn(e error) {
	if len(r.Warnings) < 32 {
		r.Warnings = append(r.Warnings, e.Error())
	}
}

// KnownRoots uses local configuration only. It never invokes a package manager.
func KnownRoots(home, cache string) []Root {
	env := func(key, def string) string {
		if s := os.Getenv(key); s != "" {
			return s
		}
		return def
	}
	j := filepath.Join
	cargo := env("CARGO_HOME", j(home, ".cargo"))
	hf := env("HF_HOME", j(cache, "huggingface"))
	roots := []Root{
		{j(cargo, "registry"), "rust", "Cargo registry", "download"},
		{j(cargo, "git"), "rust", "Cargo git", "download"},
		{env("RUSTUP_HOME", j(home, ".rustup")), "rust", "Rustup", "download"},
		{env("UV_CACHE_DIR", j(cache, "uv")), "python", "uv", "download"},
		{env("PIP_CACHE_DIR", j(cache, "pip")), "python", "pip", "download"},
		{env("npm_config_cache", j(home, ".npm")), "node", "npm", "download"},
		{env("YARN_CACHE_FOLDER", j(cache, "yarn")), "node", "Yarn", "download"},
		{j(home, ".local/share/pnpm/store"), "node", "pnpm", "download"},
		{j(home, "Library/pnpm/store"), "node", "pnpm", "download"},
		{env("GOCACHE", j(cache, "go-build")), "go", "Go build", "low"},
		{env("GOMODCACHE", j(filepath.SplitList(env("GOPATH", j(home, "go")))[0], "pkg/mod")), "go", "Go modules", "download"},
		{hf, "data", "Hugging Face", "download"},
		{env("HF_HUB_CACHE", j(hf, "hub")), "data", "HF hub", "download"},
		{env("HF_DATASETS_CACHE", j(hf, "datasets")), "data", "datasets", "preserve"},
	}
	for _, key := range []string{"CARGO_TARGET_DIR", "CARGO_BUILD_TARGET_DIR", "CARGO_BUILD_BUILD_DIR"} {
		if p := os.Getenv(key); p != "" && cargoMarker(p) {
			roots = append(roots, Root{p, "rust", "Cargo build", "build"})
		}
	}
	if mac, err := os.UserCacheDir(); err == nil && mac != cache && mac != "" {
		for _, r := range []Root{{j(mac, "go-build"), "go", "Go build", "low"}, {j(mac, "pip"), "python", "pip", "download"}, {j(mac, "uv"), "python", "uv", "download"}, {j(mac, "Yarn"), "node", "Yarn", "download"}} {
			roots = append(roots, r)
		}
	}
	roots = append(roots, cargoDirs(cargo, filepath.Dir(cargo))...)
	entries, _ := os.ReadDir(cache)
	for _, e := range entries {
		if e.IsDir() && strings.HasSuffix(e.Name(), "-target") {
			p := j(cache, e.Name())
			if cargoMarker(p) {
				roots = append(roots, Root{p, "rust", "Cargo build", "build"})
			}
		}
	}
	return roots
}

func regular(p string) bool {
	st, err := os.Lstat(p)
	return err == nil && st.Mode().IsRegular()
}

func cargoMarker(p string) bool {
	if regular(filepath.Join(p, ".rustc_info.json")) {
		return true
	}
	for _, profile := range []string{"debug", "release"} {
		if st, e := os.Lstat(filepath.Join(p, profile, ".fingerprint")); e == nil && st.IsDir() {
			return true
		}
	}
	return false
}

func cargoDirs(dir, base string) []Root {
	var cfg struct {
		Build struct {
			Target string `toml:"target-dir"`
			Dir    string `toml:"build-dir"`
		} `toml:"build"`
	}
	file := filepath.Join(dir, "config")
	if !regular(file) {
		file += ".toml"
	}
	info, err := os.Lstat(file)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 {
		return nil
	}
	b, err := safefile.ReadRegular(context.Background(), file, 1<<20)
	if err != nil || toml.Unmarshal(b, &cfg) != nil {
		return nil
	}
	var out []Root
	for _, p := range []string{cfg.Build.Target, cfg.Build.Dir} {
		if p == "" || strings.ContainsAny(p, "{}$") {
			continue
		}
		if !filepath.IsAbs(p) {
			p = filepath.Join(base, p)
		}
		if cargoMarker(p) {
			out = append(out, Root{p, "rust", "Cargo build", "build"})
		}
	}
	return out
}

func Checkout(path string) []Root {
	return append([]Root{{Path: path, Kind: "repo"}}, cargoDirs(filepath.Join(path, ".cargo"), path)...)
}

func classify(path string) (kind, name, cost string) {
	base := filepath.Base(path)
	switch strings.ToLower(base) {
	case "target":
		if regular(filepath.Join(filepath.Dir(path), "Cargo.toml")) || cargoMarker(path) {
			return "rust", "Cargo target", "build"
		}
	case ".venv", "venv":
		if regular(filepath.Join(path, "pyvenv.cfg")) {
			return "python", "virtualenv", "build"
		}
	case "__pycache__", ".pytest_cache", ".ruff_cache", ".mypy_cache":
		return "python", base, "low"
	case "node_modules", ".next", ".turbo":
		if regular(filepath.Join(filepath.Dir(path), "package.json")) {
			return "node", base, "build"
		}
	case "data", "datasets", "dataset", "models", "checkpoints", "experiments", "backtests", "outputs", "results":
		return "data", base, "preserve"
	}
	return "other", base, "unknown"
}

type fileID struct{ dev, ino uint64 }

func (f *Finding) add(info fs.FileInfo, n uint64, allocated int64) {
	if t := info.ModTime(); t.After(f.Modified) {
		f.Modified = t
	}
	f.Logical += info.Size()
	if allocated < 0 {
		return
	}
	if f.Allocated == nil {
		f.Allocated = new(int64)
	}
	*f.Allocated += allocated
	if f.Cost == "low" {
		if f.Estimate == nil {
			f.Estimate = new(int64)
		}
		if n == 1 {
			*f.Estimate += allocated
		}
	}
}

func (r *Report) skipRoot(p, kind string) bool {
	if p == filepath.Dir(p) {
		r.Warn(fmt.Errorf("skipped filesystem root %s", p))
		return true
	}
	if vol := volumeAt(r.Volumes, p); vol != nil && kind != "path" && (vol.Location == "network" || vol.Location == "external" || vol.Location == "virtual") {
		r.Warn(fmt.Errorf("skipped non-local storage %s; select with --path", p))
		return true
	}
	return false
}

// Inspect partitions nested roots before walking. Each hard link is charged
// once, in deterministic path order, and excluded from savings estimates.
func (r *Report) Inspect(ctx context.Context, roots []Root) {
	byPath := map[string]Root{}
	var paths []string
	for _, root := range roots {
		if ctx.Err() != nil {
			r.Warn(ctx.Err())
			return
		}
		if root.Path == "" {
			continue
		}
		p, err := filepath.Abs(root.Path)
		if err != nil {
			r.Warn(err)
			continue
		}
		if r.skipRoot(p, root.Kind) {
			continue
		}
		st, err := os.Lstat(p)
		if err != nil {
			if !os.IsNotExist(err) || root.Kind == "repo" || root.Kind == "path" {
				r.Warn(err)
			}
			continue
		}
		if st.Mode()&os.ModeSymlink != 0 {
			r.Warn(fmt.Errorf("skipped link %s", p))
			continue
		}
		p, err = filepath.EvalSymlinks(p)
		if err != nil {
			r.Warn(err)
			continue
		}
		if r.skipRoot(p, root.Kind) {
			continue
		}
		if prev, ok := byPath[p]; ok {
			if root.Kind == "path" || prev.Kind == "repo" {
				continue
			}
		} else {
			paths = append(paths, p)
		}
		root.Path = p
		byPath[p] = root
	}
	sort.Strings(paths)
	links := map[fileID]bool{}
	for _, p := range paths {
		if ctx.Err() != nil {
			r.Warn(ctx.Err())
			return
		}
		r.walkRoot(ctx, byPath[p], byPath, links)
	}
}

func (r *Report) walkRoot(ctx context.Context, root Root, roots map[string]Root, links map[fileID]bool) {
	p := root.Path
	owner := ""
	if root.Kind == "repo" {
		owner = p
	}
	first := len(r.Items)
	buckets := map[string]int{}
	complete := true
	var parentID fileID
	err := filepath.WalkDir(p, func(path string, d fs.DirEntry, e error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if e != nil {
			r.Warn(e)
			complete = false
			return nil
		}
		if path != p {
			if _, ok := roots[path]; ok || d.Name() == ".git" {
				if d.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		// Skip metadata calls for unrelated files during a scoped scan.
		i, found := buckets[filepath.Dir(path)]
		if !found || path == p {
			i = -1
		}
		if !d.IsDir() && path != p && r.Filter != "" && r.Filter != "other" && (i < 0 || r.Items[i].Kind != r.Filter) {
			return nil
		}
		info, e := d.Info()
		if e != nil {
			r.Warn(e)
			complete = false
			return nil
		}
		id, n, allocated := fileUsage(info)
		if path == p {
			parentID = id
		} else if id.dev != parentID.dev {
			r.Warn(fmt.Errorf("skipped mounted path %s", path))
			complete = false
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			if i >= 0 && r.Items[i].Kind == "rust" && r.Items[i].Cost == "build" && d.Name() == "incremental" {
				i = len(r.Items)
				r.Items = append(r.Items, Finding{Path: path, Kind: "rust", Name: "Cargo incremental", Cost: "build", Owner: owner, Complete: true})
			} else if i < 0 || r.Items[i].Kind == "other" || (r.Items[i].Kind == "data" && d.Name() == "target") {
				k, name, cost := classify(path)
				if path == p && root.Kind == "path" && k == "other" && cargoMarker(path) {
					k, name, cost = "rust", "Cargo build", "build"
				}
				if path == p && root.Kind == "repo" {
					k, name, cost = "other", d.Name(), "unknown"
				}
				if path == p && root.Kind != "repo" && root.Kind != "path" {
					k, name, cost = root.Kind, root.Name, root.Cost
				}
				if k != "other" || path == p && root.Kind == "path" || filepath.Dir(path) == p {
					i = len(r.Items)
					r.Items = append(r.Items, Finding{Path: path, Kind: k, Name: name, Cost: cost, Owner: owner, Complete: true})
				}
			}
			if i >= 0 && r.Filter != "" && r.Items[i].Kind != r.Filter && r.Items[i].Kind != "other" && r.Items[i].Kind != "data" {
				return fs.SkipDir
			}
			buckets[path] = i
			return nil
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		if i < 0 && path != p {
			if index, ok := buckets[""]; ok {
				i = index
			} else {
				i = len(r.Items)
				r.Items = append(r.Items, Finding{Path: p, Kind: "other", Name: "root files", Cost: "unknown", Owner: owner, Complete: true})
				buckets[""] = i
			}
		}
		if i < 0 || path == p {
			k, name, cost := "other", d.Name(), "unknown"
			if path == p && root.Kind != "path" && root.Kind != "repo" {
				k, name, cost = root.Kind, root.Name, root.Cost
			}
			i = len(r.Items)
			r.Items = append(r.Items, Finding{Path: path, Kind: k, Name: name, Cost: cost, Owner: owner, Complete: true})
		}
		f := &r.Items[i]
		if n > 1 {
			if links[id] {
				return nil
			}
			links[id] = true
		}
		f.add(info, n, allocated)
		return nil
	})
	if err != nil {
		complete = false
		r.Warn(err)
	}
	if !complete {
		for i := first; i < len(r.Items); i++ {
			r.Items[i].Complete = false
			r.Items[i].Estimate = nil
		}
	}
}
