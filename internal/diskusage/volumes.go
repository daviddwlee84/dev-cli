package diskusage

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Volume describes a mount. Physical identifies shared backing, when known.
type Volume struct {
	Mount    string `json:"mount"`
	Device   string `json:"device"`
	Physical string `json:"physical,omitempty"`
	Backing  string `json:"backing_mount,omitempty"`
	FS       string `json:"filesystem"`
	Bus      string `json:"transport"`
	Location string `json:"location"`
	Media    string `json:"media"`
	Evidence string `json:"media_source"`
	Writable bool   `json:"writable"`
	Total    int64  `json:"total_bytes"`
	Free     int64  `json:"available_bytes"`
	Status   string `json:"status"`
}

func probe(ctx context.Context, bin string, args ...string) ([]byte, error) {
	c, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	return exec.CommandContext(c, bin, args...).Output()
}

const gib = 1 << 30

func pressure(total, free int64) string {
	switch {
	case total <= 0 || free < 0:
		return "unknown"
	case free < 10*gib || free < total/20:
		return "critical"
	case free < 20*gib || free < total/10:
		return "warning"
	default:
		return "ok"
	}
}

func volumeAt(vols []Volume, p string) *Volume {
	var match *Volume
	best := -1
	for i := range vols {
		v := &vols[i]
		m := v.Mount
		if m == "/System/Volumes/Data" && (strings.HasPrefix(p, "/Users/") || strings.HasPrefix(p, "/private/")) {
			m = "/"
		}
		if m != "" && (p == m || strings.HasPrefix(p, strings.TrimSuffix(m, string(filepath.Separator))+string(filepath.Separator))) && (len(m) > best || len(m) == best && v.Mount == "/System/Volumes/Data") {
			match = v
			best = len(m)
		}
	}
	return match
}

// Advise never treats observed usage as permission to clean or relocate.
func (r *Report) Advise(now time.Time) {
	for i := range r.Items {
		f := &r.Items[i]
		f.Destination = ""
		recent := f.Modified.IsZero() || now.Sub(f.Modified) < 14*24*time.Hour
		switch {
		case r.Cached:
			f.Advice = "Cached measurement; run --refresh for advice"
			f.Estimate = nil
		case !f.Complete || len(r.Warnings) > 0 && f.Cost == "low":
			f.Advice = "Review: incomplete observation"
			f.Estimate = nil
		case f.Activity == "busy":
			f.Advice = "Keep: active checkout"
			f.Estimate = nil
		case f.Cost == "preserve" || f.Kind == "data":
			f.Advice = "Preserve and back up; review storage"
		case f.Cost == "unknown":
			f.Advice = "Inspect: unknown contents"
		case recent:
			f.Advice = "Keep: recently modified or age unknown"
			f.Estimate = nil
		case f.Name == "Rustup":
			f.Advice = "Review pinned toolchains with rustup toolchain list"
		case f.Name == "Go build":
			f.Advice = "Inspect with go env GOCACHE; check for active builds"
			f.Estimate = nil
		case f.Name == "uv":
			f.Advice = "Inspect with uv cache dir; preserve offline packages"
		case f.Name == "pip":
			f.Advice = "Inspect with pip cache info; preserve offline packages"
		case f.Cost == "download":
			f.Advice = "Keep: expensive download"
		case f.Cost == "build":
			f.Advice = "Review rebuild cost; prefer SSD for active builds"
		case f.Activity != "idle" && f.Kind != "dev":
			f.Advice = "Review cache: activity unknown"
			f.Estimate = nil
		case f.Kind == "dev":
			f.Advice = "Preview: dev self cache clear " + f.Name + " --dry-run"
		default:
			f.Advice = "Review with native tool: low rebuild cost"
		}
		if r.Cached || !f.Complete || f.Activity == "busy" || f.Kind != "data" && f.Cost != "build" {
			continue
		}
		src := volumeAt(r.Volumes, f.Path)
		if src == nil || src.Physical == "" || src.Location != "internal" {
			continue
		}
		hot := recent || f.Cost == "build" || f.Name == "models" || f.Cost == "download"
		best := bestVolume(r.Volumes, src, hot, max(f.Logical, f.Size()))
		if best != nil {
			f.Destination = best.Mount
			if hot {
				f.Advice += "; consider SSD for frequent I/O"
			} else {
				f.Advice += "; consider external storage for cold data"
			}
		} else {
			f.Advice += "; no verified destination with safe headroom"
		}
	}
}

func bestVolume(vols []Volume, src *Volume, hot bool, required int64) *Volume {
	var best *Volume
	for j := range vols {
		v := &vols[j]
		if v.Physical == "" || v.Physical == src.Physical || v.Location != "external" || !v.Writable || v.Backing != "" || v.Status != "ok" || pressure(v.Total, v.Free-required) != "ok" {
			continue
		}
		switch v.FS {
		case "apfs", "ext4", "xfs", "btrfs", "hfs":
		default:
			continue
		}
		if v.Media != "SSD" && (hot || v.Media != "HDD") {
			continue
		}
		if best == nil || !hot && best.Media == "SSD" && v.Media == "HDD" || best.Media == v.Media && v.Free > best.Free {
			best = v
		}
	}
	return best
}
