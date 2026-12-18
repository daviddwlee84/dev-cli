package gitx

import (
	"context"
	"errors"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// DuplicateRef compares a local ref with the exact same advertised name.
// Tracking refs are not evidence; private refs are inventoried but not compared.
type DuplicateRef struct {
	Name       string          `json:"name"`
	Kind       RecoveryRefKind `json:"kind"`
	OID        string          `json:"oid"`
	RemoteOID  string          `json:"remote_oid,omitempty"`
	Comparison string          `json:"comparison"`
}

// DuplicateRefReport is a point-in-time observation, never backup evidence.
type DuplicateRefReport struct {
	State      string         `json:"state"`
	Remote     string         `json:"remote,omitempty"`
	CheckedAt  time.Time      `json:"checked_at,omitzero"`
	Diagnostic string         `json:"diagnostic,omitempty"`
	Refs       []DuplicateRef `json:"refs"`
}

// DuplicateRefs contacts only a selected, configured fetch remote of the clone.
// normalize is catalog.NormalizeRemoteIdentity, injected to avoid a dependency cycle.
func DuplicateRefs(ctx context.Context, dir, expectedKey, remote string, check bool, normalize func(string) string) (DuplicateRefReport, error) {
	return duplicateRefs(ctx, dir, expectedKey, remote, check, normalize, duplicateLSRemote)
}

func duplicateRefs(ctx context.Context, dir, expectedKey, remote string, check bool, normalize func(string) string, probe func(context.Context, string, string) (string, error)) (DuplicateRefReport, error) {
	ctx = WithReadOnlyObservations(ctx)
	report := DuplicateRefReport{State: "unknown", Refs: []DuplicateRef{}}
	if !check && remote != "" {
		return report, errors.New("select a remote only with --check-remote")
	}
	repo, err := Discover(ctx, dir)
	if err != nil || repo.Bare || !sameCanonicalPath(dir, repo.Root) || repo.GitDir != repo.GitCommonDir {
		return report, errors.New("ref inspection requires an exact main checkout")
	}
	before, err := localDuplicateRefs(ctx, dir)
	if err != nil {
		return report, err
	}
	report.Refs = before
	if !check {
		report.State = "not_checked"
		return report, nil
	}
	for i, ref := range report.Refs {
		switch ref.Kind {
		case RecoveryRefHead, RecoveryRefTag, RecoveryRefNote:
			report.Refs[i].Comparison = "unknown"
		}
	}
	name, address, err := duplicateEndpoint(ctx, dir, remote)
	if err != nil {
		return report, err
	}
	if normalize == nil || expectedKey == "" || normalize(address) != expectedKey {
		return report, errors.New("remote identity does not match the catalog child")
	}
	report.Remote = name
	probeCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	out, err := probe(probeCtx, dir, name)
	report.CheckedAt = time.Now().UTC()
	if err != nil || probeCtx.Err() != nil {
		report.Diagnostic = "remote refs unavailable"
		if errors.Is(probeCtx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) {
			report.Diagnostic = "remote check timed out"
		}
		return report, ctx.Err()
	}
	advertised, err := parseDuplicateRefs(out)
	if err != nil {
		report.Diagnostic = "invalid remote ref advertisement"
		return report, nil
	}
	afterName, afterAddress, endpointErr := duplicateEndpoint(ctx, dir, remote)
	after, refErr := localDuplicateRefs(ctx, dir)
	if endpointErr != nil || afterName != name || afterAddress != address || refErr != nil || !slices.EqualFunc(before, after, func(a, b DuplicateRef) bool { return a.Name == b.Name && a.OID == b.OID }) {
		report.Diagnostic = "remote or local refs changed or could not be revalidated"
		return report, ctx.Err()
	}
	byName := make(map[string]string, len(advertised))
	for _, ref := range advertised {
		byName[ref.Name] = ref.OID
	}
	for i, ref := range report.Refs {
		if ref.Comparison == "not_checked" {
			continue
		}
		id := byName[ref.Name]
		report.Refs[i].RemoteOID = id
		switch id {
		case "":
			report.Refs[i].Comparison = "not_advertised"
		case ref.OID:
			report.Refs[i].Comparison = "match"
		default:
			report.Refs[i].Comparison = "different"
		}
	}
	report.State = "checked"
	return report, nil
}

func localDuplicateRefs(ctx context.Context, dir string) ([]DuplicateRef, error) {
	out, err := run(ctx, dir, "for-each-ref", "--sort=refname", "--format=%(objectname)%09%(refname)", "refs")
	if err != nil {
		return nil, errors.New("cannot read local refs")
	}
	return parseDuplicateRefs(out)
}

var duplicateOID = regexp.MustCompile(`^[a-f0-9]{40}([a-f0-9]{24})?$`)
var duplicateRemoteName = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.-]*$`)

func parseDuplicateRefs(out string) ([]DuplicateRef, error) {
	refs := []DuplicateRef{}
	seen := make(map[string]bool)
	for _, line := range lines(out) {
		id, name, ok := strings.Cut(line, "\t")
		if !ok || !duplicateOID.MatchString(id) || !strings.HasPrefix(name, "refs/") || !utf8.ValidString(name) || strings.IndexFunc(name, unicode.IsControl) >= 0 || seen[name] {
			return nil, errors.New("invalid ref inventory")
		}
		seen[name] = true
		kind := recoveryRefKind(name)
		if kind != RecoveryRefRemote {
			refs = append(refs, DuplicateRef{Name: name, OID: id, Kind: kind, Comparison: "not_checked"})
		}
	}
	return refs, nil
}

func duplicateEndpoint(ctx context.Context, dir, remote string) (string, string, error) {
	out, err := run(ctx, dir, "remote")
	names := lines(out)
	if err != nil || len(names) == 0 {
		return "", "", errors.New("no readable configured remote")
	}
	if remote == "" {
		if len(names) != 1 {
			return "", "", errors.New("multiple remotes; specify --remote")
		}
		remote = names[0]
	}
	if !duplicateRemoteName.MatchString(remote) || !slices.Contains(names, remote) {
		return "", "", errors.New("select a configured remote by name")
	}
	address, err := run(ctx, dir, "remote", "get-url", "--all", "--", remote)
	if err != nil || NetworkCloneURL(address) != nil || (strings.Contains(address, "://") && !strings.HasPrefix(address, "https://") && !strings.HasPrefix(address, "ssh://")) {
		return "", "", errors.New("remote must have one unambiguous credential-free HTTPS or SSH fetch URL")
	}
	return remote, address, nil
}

// Keep stderr and transport failures private. A stuck child of Git must not
// hold the output pipe open indefinitely after the context expires.
func duplicateLSRemote(ctx context.Context, dir, remote string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", "-c", "credential.interactive=false", "-c", "core.askPass=", "-c", "http.followRedirects=false", "ls-remote", "--refs", "--", remote)
	cmd.Dir = dir
	cmd.WaitDelay = time.Second
	cmd.Env = append(cmd.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_ASKPASS=", "SSH_ASKPASS=", "GCM_INTERACTIVE=never", "GIT_ALLOW_PROTOCOL=https:ssh", "GIT_OPTIONAL_LOCKS=0", "GIT_SSH_COMMAND=ssh -o BatchMode=yes -o StrictHostKeyChecking=yes -o UpdateHostKeys=no")
	out, err := cmd.Output()
	return string(out), err
}
