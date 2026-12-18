package gitx

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/daviddwlee84/dev-cli/internal/gitx/gittest"
)

const duplicateURL = "https://example.test/group/old.git"

func duplicateFixture(t *testing.T) *gittest.Repo {
	t.Helper()
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	r := gittest.New(t)
	r.Git("remote", "add", "origin", duplicateURL)
	return r
}

func duplicateTestKey(s string) string {
	return strings.TrimSuffix(strings.TrimPrefix(s, "https://"), ".git")
}

func TestDuplicateRefs(t *testing.T) {
	r := duplicateFixture(t)
	id := r.Git("rev-parse", "HEAD")
	for _, ref := range []string{"refs/heads/other", "refs/tags/v1", "refs/notes/commits", "refs/custom/state", "refs/stash", "refs/remotes/origin/main"} {
		r.Git("update-ref", ref, id)
	}
	initial := r.Git("show-ref")
	calls := 0
	probe := func(ctx context.Context, dir, name string) (string, error) {
		calls++
		if _, ok := ctx.Deadline(); !ok || dir != r.Root || name != "origin" {
			t.Fatal("unbounded or wrong probe")
		}
		return id + "\trefs/heads/main\n" + strings.Repeat("a", 40) + "\trefs/heads/other\n" + id + "\trefs/notes/commits\n" + id + "\trefs/stash\n", nil
	}
	key := duplicateTestKey(duplicateURL)
	local, err := duplicateRefs(t.Context(), r.Root, key, "", false, duplicateTestKey, probe)
	if err != nil || local.State != "not_checked" || calls != 0 || len(local.Refs) != 6 {
		t.Fatalf("local: %+v %v", local, err)
	}
	for _, ref := range local.Refs {
		if ref.Comparison != "not_checked" || ref.OID != id {
			t.Fatalf("local ref %+v", ref)
		}
	}
	report, err := duplicateRefs(t.Context(), r.Root, key, "", true, duplicateTestKey, probe)
	if err != nil || report.State != "checked" || report.CheckedAt.IsZero() || calls != 1 || len(report.Refs) != 6 {
		t.Fatalf("remote: %+v %v", report, err)
	}
	want := map[string]string{"refs/heads/main": "match", "refs/heads/other": "different", "refs/tags/v1": "not_advertised", "refs/notes/commits": "match", "refs/custom/state": "not_checked", "refs/stash": "not_checked"}
	for _, ref := range report.Refs {
		if want[ref.Name] != ref.Comparison {
			t.Fatalf("unexpected comparison: %+v", ref)
		}
	}
	if r.Git("show-ref") != initial {
		t.Fatal("inspection changed refs")
	}
}

func TestDuplicateRefsRequiresKnownEndpoint(t *testing.T) {
	r := duplicateFixture(t)
	key := duplicateTestKey(duplicateURL)
	r.Git("remote", "add", "backup", "https://example.test/group/another.git")
	refuse := func(remote string) {
		t.Helper()
		_, err := duplicateRefs(t.Context(), r.Root, key, remote, true, duplicateTestKey, func(context.Context, string, string) (string, error) {
			t.Fatal("unexpected network")
			return "", nil
		})
		if err == nil || strings.Contains(err.Error(), "secret") {
			t.Fatalf("unsafe error: %v", err)
		}
	}
	for _, remote := range []string{"", "--help", "https://secret@example.test/x", "backup", "missing"} {
		refuse(remote)
	}
	r.Git("remote", "set-url", "--add", "origin", duplicateURL)
	refuse("origin")
	r.Git("config", "--unset-all", "remote.origin.url")
	for _, url := range []string{"file:///tmp/project", "https://user:secret@example.test/group/old.git", "ext::unsupported", "http://example.test/group/old.git"} {
		r.Git("config", "remote.origin.url", url)
		refuse("origin")
	}
	r.Git("config", "remote.origin.url", duplicateURL)
	r.Git("config", "url.file:///tmp/project.insteadOf", duplicateURL)
	refuse("origin")
}

func TestDuplicateRefsUncertain(t *testing.T) {
	for _, kind := range []string{"timeout", "access denied", "changed endpoint", "changed local refs", "malformed"} {
		t.Run(kind, func(t *testing.T) {
			r := duplicateFixture(t)
			id := r.Git("rev-parse", "HEAD")
			probe := func(context.Context, string, string) (string, error) {
				switch kind {
				case "timeout":
					return "", context.DeadlineExceeded
				case "access denied":
					return "", errors.New("secret")
				case "malformed":
					return "secret", nil
				case "changed endpoint":
					r.Git("remote", "set-url", "origin", "https://example.test/group/old")
				case "changed local refs":
					r.Git("branch", "new")
				}
				return id + "\trefs/heads/main", nil
			}
			report, err := duplicateRefs(t.Context(), r.Root, duplicateTestKey(duplicateURL), "origin", true, duplicateTestKey, probe)
			if err != nil || report.State != "unknown" || report.Diagnostic == "" || strings.Contains(report.Diagnostic, "secret") || report.Refs[0].Comparison != "unknown" {
				t.Fatalf("%+v %v", report, err)
			}
		})
	}
}
