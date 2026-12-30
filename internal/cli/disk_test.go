package cli_test

import (
	"encoding/json"
	"github.com/daviddwlee84/dev-cli/internal/diskusage"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiskCLIExplicitScope(t *testing.T) {
	dir := t.TempDir()
	for _, p := range []string{"Cargo.toml", "target/x", "models/x"} {
		path := filepath.Join(dir, p)
		if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(path, []byte("keep"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	for _, mode := range []string{"scan", "advise"} {
		out, stderr, e := runCLI(t, "--config", filepath.Join(t.TempDir(), "missing.toml"), "disk", mode, "--path", dir, "--json", "--kind", "rust", "--min-size", "1B", "--top", "1")
		var report diskusage.Report
		if e != nil || json.Unmarshal([]byte(out), &report) != nil || len(report.Items) != 1 || report.Items[0].Logical != 4 || report.Items[0].Kind != "rust" {
			t.Fatalf("%s %s %v", out, stderr, e)
		}
	}
	for _, flag := range []string{"--older-than=-1d", "--top=-1", "--kind=invalid", "--min-size=oops"} {
		if _, _, e := runCLI(t, "disk", "scan", flag); e == nil {
			t.Fatal(flag)
		}
	}
}
func TestCacheDryRunPreservesBytes(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", root)
	dir := filepath.Join(root, "dev")
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"notes.db", "notes.db-wal", "notes.db-shm", "sizes-v1.json"} {
		if e := os.WriteFile(filepath.Join(dir, name), []byte("keep"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	out, _, e := runCLI(t, "--config", filepath.Join(t.TempDir(), "missing.toml"), "self", "cache", "clear", "notes", "--dry-run")
	if e != nil || !strings.Contains(out, "notes.db-wal") || strings.Contains(out, "sizes-v1") {
		t.Fatalf("%q %v", out, e)
	}
	for _, name := range []string{"notes.db", "notes.db-wal", "notes.db-shm", "sizes-v1.json"} {
		if b, e := os.ReadFile(filepath.Join(dir, name)); e != nil || string(b) != "keep" {
			t.Fatal(name, e)
		}
	}
}
