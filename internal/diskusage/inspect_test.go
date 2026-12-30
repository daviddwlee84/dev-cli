package diskusage

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func fixtureFile(t *testing.T, path, data string) {
	t.Helper()
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(path, []byte(data), 0600); e != nil {
		t.Fatal(e)
	}
}

func TestInspectNestedWorktreeAndCargo(t *testing.T) {
	base := t.TempDir()
	j := filepath.Join
	nested := j(base, "submodules", "a")
	fixtureFile(t, j(base, "Cargo.toml"), "")
	fixtureFile(t, j(base, "target", "debug", "incremental", "x"), "abc")
	fixtureFile(t, j(base, ".git", "state"), "ignore")
	fixtureFile(t, j(nested, "target", "sample"), "fixture")
	fixtureFile(t, j(nested, ".cargo", "config.toml"), "[build]\ntarget-dir='../../shared'")
	fixtureFile(t, j(base, "shared", ".rustc_info.json"), "{}")
	fixtureFile(t, j(base, "shared", "debug", "y"), "hello")
	if runtime.GOOS != "windows" {
		if e := os.Symlink(base, j(nested, "loop")); e != nil {
			t.Fatal(e)
		}
	}
	roots := append(Checkout(base), Checkout(nested)...)
	var r Report
	r.Inspect(t.Context(), append(roots, roots...))
	var rust, other int64
	for _, f := range r.Items {
		if f.Kind == "rust" {
			rust += f.Logical
		} else {
			other += f.Logical
		}
	}
	if rust != 10 || other != int64(len("fixture[build]\ntarget-dir='../../shared'")) || len(r.Warnings) != 0 {
		t.Fatalf("%+v", r)
	}
}

func TestInspectLinkedFileAndCancellation(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a")
	fixtureFile(t, p, "cache")
	if e := os.Link(p, filepath.Join(dir, "b")); e != nil {
		t.Skip(e)
	}
	roots := []Root{{dir, "go", "Go build", "low"}}
	var r Report
	r.Inspect(t.Context(), roots)
	if runtime.GOOS == "linux" || runtime.GOOS == "darwin" {
		if len(r.Items) != 1 || r.Items[0].Logical != 5 || r.Items[0].Estimate == nil || *r.Items[0].Estimate != 0 {
			t.Fatalf("%+v", r)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	r = Report{}
	r.Inspect(ctx, roots)
	if len(r.Warnings) == 0 {
		t.Fatal("cancellation hidden")
	}
}
func TestDiskMeasureRefresh(t *testing.T) {
	dir := t.TempDir()
	cache := filepath.Join(t.TempDir(), "summary")
	p := filepath.Join(dir, "a")
	fixtureFile(t, p, "old")
	roots := Checkout(dir)
	measure := func(force bool) Report {
		r := Report{Measured: time.Now()}
		r.Measure(t.Context(), roots, cache, force)
		return r
	}
	a := measure(false)
	fixtureFile(t, p, "newer")
	b, c := measure(false), measure(true)
	if len(a.Items) != 1 || a.Items[0].Logical != 3 || c.Items[0].Logical != 5 || c.Cached {
		t.Fatalf("%+v %+v", a, c)
	}
	if runtime.GOOS != "windows" && !b.Cached {
		t.Fatalf("cache miss %+v", b)
	}
	if b.Cached {
		b.Advise(time.Now())
		if !strings.Contains(b.Items[0].Advice, "refresh") {
			t.Fatal("trusted stale evidence")
		}
	}
}

func TestDiskPlacement(t *testing.T) {
	now := time.Now()
	src := Volume{Mount: string(filepath.Separator), Physical: "one", Location: "internal"}
	dst := Volume{Mount: "/cold", Physical: "two", Location: "external", Media: "HDD", FS: "ext4", Total: 100 * gib, Free: 50 * gib, Writable: true, Status: "ok"}
	f := Finding{Path: filepath.Join(src.Mount, "datasets"), Logical: 10 * gib, Kind: "data", Cost: "preserve", Complete: true, Modified: now.Add(-30 * 24 * time.Hour)}
	check := func(v Volume, want string) {
		t.Helper()
		r := Report{Volumes: []Volume{src, v}, Items: []Finding{f}}
		r.Advise(now)
		if r.Items[0].Destination != want {
			t.Fatalf("%+v %+v", r.Items[0], v)
		}
	}
	check(dst, dst.Mount)
	for _, change := range []func(*Volume){
		func(v *Volume) { v.Writable = false }, func(v *Volume) { v.Physical = "one" }, func(v *Volume) { v.Backing = "/image" }, func(v *Volume) { v.FS = "exfat" }, func(v *Volume) { v.Free = 23 * gib }, func(v *Volume) { v.Media = "unknown" },
	} {
		v := dst
		change(&v)
		check(v, "")
	}
	f.Modified = now
	check(dst, "")
	dst.Media = "SSD"
	check(dst, dst.Mount)
	f.Activity = "busy"
	check(dst, "")
	if pressure(5000*gib, 130*gib) != "critical" || pressure(100*gib, 19*gib) != "warning" {
		t.Fatal("capacity thresholds")
	}
}
func TestLinuxStorageTopology(t *testing.T) {
	devices := `{"blockdevices":[{"name":"/dev/sda","type":"disk","tran":"usb","ro":false,"rota":true,"children":[{"name":"/dev/mapper/store","type":"lvm","ro":false}]},{"name":"/dev/loop0","type":"loop","ro":false}]}`
	mounts := `{"filesystems":[{"source":"/dev/mapper/store","target":"/mnt/data","fstype":"ext4","options":"rw,noexec","size":100000000000,"avail":"42000000000"},{"source":"/dev/loop0","target":"/mnt/image","fstype":"ext4","options":"ro"},{"source":"host:/data","fstype":"nfs","target":"/mnt/nfs"}]}`
	v, e := parseLinux([]byte(devices), []byte(mounts), nil)
	if e != nil || len(v) != 3 || v[0].Physical != "/dev/sda" || v[0].Media != "HDD" || v[0].Location != "external" || !v[0].Writable || v[0].Status != "ok" || v[1].Physical != "" || v[1].Writable || v[2].Location != "network" {
		t.Fatalf("%+v %v", v, e)
	}
}

func TestDiskScopeExcludesUnrelatedFiles(t *testing.T) {
	root := t.TempDir()
	for _, p := range []string{"Cargo.toml", "target/release/output", "target/debug/incremental/obj", "fixtures/target/data", "node_modules/a", "package.json"} {
		fixtureFile(t, filepath.Join(root, p), "abc")
	}
	for _, filter := range []string{"", "rust"} {
		r := Report{Filter: filter}
		r.Inspect(t.Context(), Checkout(root))
		var rust int64
		for _, f := range r.Items {
			if f.Kind == "rust" {
				rust += f.Logical
			}
		}
		if rust != 6 {
			t.Fatalf("%s: %+v", filter, r)
		}
	}
}
func TestAdviceFailClosed(t *testing.T) {
	now := time.Now()
	f := Finding{Kind: "dev", Name: "size", Cost: "low", Complete: true, Modified: now.Add(-31 * 24 * time.Hour)}
	for _, scenario := range []string{"complete", "partial", "busy", "recent", "cached"} {
		r := Report{Items: []Finding{f}}
		switch scenario {
		case "partial":
			r.Warn(os.ErrPermission)
		case "busy":
			r.Items[0].Activity = "busy"
		case "recent":
			r.Items[0].Modified = now
		case "cached":
			r.Cached = true
		}
		r.Advise(now)
		if strings.Contains(r.Items[0].Advice, "--dry-run") != (scenario == "complete") {
			t.Fatalf("%s: %+v", scenario, r)
		}
	}
}
