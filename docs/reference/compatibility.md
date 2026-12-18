---
description: Record dev-cli dependencies, upstream preview status, documentation constraints, and behavior that is intentionally incomplete.
authority: project-and-upstream
status: evolving
verified_on: 2026-11-13
tested_with: Claude Code 2.1.259
---

# Compatibility and known limitations

## Read-only catalog reports

`dev repo tree --catalog FILE --json` and `dev repo duplicates --catalog FILE --json`
each use `schema_version: 1`, independent of the asset catalog, list and triage
schemas. `roots[].nodes[]` uses parent and path within a root. Check diagnostics
for `not_found_locally`, `ambiguous`, `unknown` or `partial` roots. `duplicates[]`
separates `memberships`, `checkouts`, `usage` and `ref_inventory`.

`match` compares same-name ref object IDs only. `different` does not mean
unpublished; `not_advertised` does not prove missing objects. `unknown` and
`not_checked` are not backup evidence.

## Graduate wizard and remembered names (v0.3.1)

TTY graduation now previews and confirms through the shared CLI/TRY wizard.
`--yes` and non-TTY invocations remain direct; `--dry-run` never prompts or
publishes. New `--remote-url`, `--forge`, `--namespace` and `--visibility` flags
extend `[try]`/`--name`; `--remote`, `--private` and `--push` remain supported.
Any existing remote blocks new add/create requests and is preserved by local
moves. Remote-step failures now return nonzero while retaining local success
and completed remote effects, with no automatic retry or rollback.

The optional schema-1 `experiment.graduated_name` records the last successful
local graduation name alongside its time/path. Legacy records remain readable;
valid POSIX/Windows `graduated_path` basenames provide in-memory fallback without
read-time migration. Explicit names win, and categories are not remembered.
See [Try graduation](../guides/try-graduation.md).

## v0.3 command paths and Try demotion

The 17 primary entrypoints reorganize command discovery while keeping all old
root shortcuts, flags, exit behavior and documented JSON compatible. `work`
does not rename persisted task modes/states, and grouped commands retain static
help/completion and existing safety boundaries. `gist` stays GitHub-only;
`try <name>` remains create-or-open even for management-word names. Reload shell
integration after upgrading. See [the migration map](cli-v0.3.md).

`tries demote` only returns previously graduated Tries. It retains current files,
Git/remotes and catalog metadata and never reverses publication or creates a
symlink. Claims, incomplete observations, unsafe destinations and stale plans
block the move; the original path must be safe under the current Try root or an
explicit `--to` is required. There is no general repo-to-Try conversion, automatic
whole-clone eviction, mirror synchronization or remote Tab search in this change.

Demotion observes all available runtime backends; incomplete coverage cannot
prove absence. On Windows, demotion and concurrent dev lifecycle writers must
all use v0.3.0 or later to share the lease across the directory move. Older dev
binaries, raw Git and external tools are outside this move guarantee.

Submodule addition and REPOS/REMOTE clone-URL copy are additive commands/actions.
Addition supports network sources and new destinations only, defaults to pinned,
and preserves unrelated staged work. It does not adopt local clones or change
future initialization policy. Failed additions retain data with explicit phases;
retirement recovery journals cannot recover additions. Existing JSON fields and
copy bindings are unchanged; `y u` is the new URL binding.

Submodule workspace support is additive: legacy tasks and existing JSON fields
remain readable; member intent has its own versioned record. Full initialized
child-clone disposal still requires remote proofs and rejects shared/external
storage, local-only data and unsupported filtered/private metadata.
`objects/info/alternates` remains an intentional blocker.

Recursive initialization now skips children declaring `update = none` unless a
task selects them; such an absent child is not counted for publication, so its
gitlink is not verified against the child's remote. Earlier
releases forced their checkout. `dev git submodule status --json` adds
`convention` and `child_worktrees` for the `superproject-workspace` layout; the
existing graph keys are unchanged.

Linked-worktree removal still needs `--recursive`, including for never-initialized
or fully empty gitlinks. An absent/truly empty child path with no retained Git
store and no ownership/observation blockers can be proved empty locally, without
initialization, download, remote proof or push merely for removal. Deinitialized
data, orphan stores, local/ignored files, unexpected `.git`, symlinks/reparse
points and incomplete observations are not empty proof. Path-based task/artifact
claims protect empty children; non-discarded matching artifact intents block,
even finalized, and discarded records remain in plan authority.

Physical emptiness does not waive parent cleanliness. Manually deleting a tracked
gitlink directory makes the parent dirty and blocks ordinary non-force removal
before admin pruning. Cleanup never silently creates/restores placeholders to
bypass this guard; normal never-initialized, Git-created empty directories can pass.

Only exact reviewed empty modules admin scaffolding may be pruned under existing
locks, with immediate native directory identity/emptiness revalidation. Checkout
directories stay for normal non-force Git removal; no recursive file-deletion
workaround is used. Partial pruning failures are reported, never task-retired success;
real-store journals/rollback and general worktree guards remain. Layout changes,
new child initialization or claims invalidate the plan. Initialization/publication
policy is unchanged. Reload shell integration for recursive post-done handoff.
See [Submodule workspaces](../guides/submodule-workspaces.md).

This page separates graceful degradation from real limitations. Reverify it whenever command/runtime code or version-sensitive Claude Code documentation changes.

## dev-cli capability matrix

| Capability | Dependency | Without it |
|---|---|---|
| core repository/task/worktree operations | Git | unavailable; Git is the only hard runtime dependency |
| rich grouped runtime and agent activity | Herdr server + CLI | `auto` tries tmux, then Zellij, then none |
| Herdr Desktop spaces and hc agent activity | herdr-core (`hc`) server, optional Herdr Desktop window | inside an hc terminal `auto` prefers herdr-core; without a window it opens plain hc terminals; no worktree grouping, exact-pane launch or `--run` |
| named terminal session | tmux or compatible Zellij | `none` preserves core behavior and shell navigation |
| GitHub pull requests/remotes | `gh` authenticated | branch still pushes when Git works; browser/manual flow may be needed |
| GitLab merge requests/remotes | `glab` authenticated | same graceful fallback |
| repository bootstrap publishing | authenticated `gh` or `glab` | local repository/scaffold still works; the wizard explains how to log in |
| remote repository snapshot template | Git plus network/authentication for the source | validation fails before the destination is created and rendered URL userinfo is redacted; local templates still work |
| native skill inventory | local filesystem plus the versioned `skills@1.5.23` path registry | always available; explicit add/update requires a directly installed `skills` executable and may use the network; repository-local npm bins are skipped and cooperating mutations are serialized |
| static MCP inventory | readable supported agent config files | missing sources are empty; malformed/unsupported sources produce fresh partial diagnostics, and runtime health is intentionally unavailable |
| setup-capable project skills | skills provider plus the entrypoint interpreter | unselected skills are skipped; selected required setup fails before scaffold mutation when its interpreter is unavailable; a clone acquired first is retained |
| staged lazygit message prefill | a lazygit version that reads `LAZYGIT_PENDING_COMMIT` | files remain staged and dev prints the suggested message; normal Git commit remains available |
| worktree dependency setup | ecosystem manager (`uv`, npm, Cargo, etc.) | plan reports the missing tool and keeps the checkout |
| remote portable-file plan/apply | Git, SSH target running a compatible `dev`, matching existing clone/branch/commit; apply also needs a verified machine UUID pin | fails before content is sent or leaves the target unchanged; no clone/task fallback is inferred |
| interactive dashboard | terminal input/output | bare `dev` prints the plain task list when piped |
| preview repository flow | terminal input/output | `dev repo flow` refuses non-TTY use and points to `dev repo context` / JSON inventory |
| interactive repository picker | terminal input/output; optional configured `fzf`-compatible selector | a missing selector uses dev's built-in picker; non-TTY input keeps line prompts |
| repository-note search | linked `modernc.org/sqlite` with FTS5 | no external `sqlite3` executable is required |
| static SSH alias discovery/completion | readable user OpenSSH config | unavailable/unsafe files are diagnosed; no `ssh` process or network is needed |
| SSH effective values, fresh probes, bootstrap, and fleet transport | system `ssh` client | static `ssh list`, dry-run, and local config plans remain available; effectful SSH operations fail with capability guidance |
| explicit Tailscale peer discovery | optional local `tailscale` CLI and available daemon | source is unavailable; ordinary SSH, cached inventory and explicit LAN discovery remain available |
| canonical machine registry | linked `modernc.org/sqlite` | no external database executable; missing registry is an empty read-only view until explicit enrollment |
| public companion derivation and Ed25519 generation | system `ssh-keygen` | an existing validated `.pub` can still be used; derivation/generation is unavailable |
| Windows OpenSSH target bootstrap/fleet helper | remote PowerShell + OpenSSH server | POSIX targets remain available; Windows-specific installer/launcher fails without PowerShell rather than using a shell fallback |
| terminal multiplexing on Windows | native Herdr installation and reachable server | Runtime `auto` falls back to `none` when no backend is available; `dev self shell-init powershell` still moves the shell |
| in-place self-update | standalone install (not Homebrew/Scoop/`go install`) | `dev self upgrade` delegates to the package manager's upgrade command instead |
| verified ephemeral worktree apply | Git, compatible bounded Claude Workflow metadata, known task/artifact state, and every available runtime inventory | report remains available, but missing/unknown proof is never apply-eligible |

## Confirmed project limitations

### Agent transfers use explicit capability profiles

[Agent interoperability](../guides/agent-interop.md) adds plan/apply/undo for
skills, five MCP formats, and AGENTS.md/CLAUDE.md. The initial mutation backend
is POSIX; Windows writes fail closed pending protected-DACL/recovery validation.
Unknown policies/authentication extensions, OpenCode v2 and uneditable TOML
layouts remain native-client work. Local env launchers retain their source and
are host-local; HTTP clients need their own environment. Only explicit prepare
may run the pinned skills provider, and only explicit check initializes MCP.
Inventory's additive interop receipts are historical, not live health evidence.

### MCP inventory is static and intentionally incomplete

`dev agent mcp list` reads documented static files for Claude Code, Codex, Cursor, Gemini CLI, and OpenCode. An absolute `CLAUDE_CONFIG_DIR` relocates Claude user sources; local Claude rows retain their project key, and documented user/project/local/managed project approvals annotate declaration state. That narrow approval calculation is not a general runtime merge. The scanner does not start servers, execute helpers, contact endpoints, query health, or resolve credentials. Plugin caches, hosted connectors, remote organization configuration, inline `OPENCODE_CONFIG_CONTENT`, and command-line-only inputs are omitted. Keep the JSON `coverage` object, additive `local_project_path`, and scope-qualified duplicate rows when automating against this inventory.

### Note search and filesystem durability vary by text and platform

Latin note queries use term-wise prefix FTS and SQLite ranking. Non-ASCII queries use literal term-wise substring matching because SQLite's `unicode61` tokenizer does not segment arbitrary CJK substrings; those results do not use the same FTS ranking.

Note writes sync the file and atomically rename it on every supported platform. Unix also syncs the containing directory after rename/delete. The Windows implementation cannot provide that directory-fsync step, so a sudden power loss has a narrower durability guarantee there. Concurrent mutations by cooperating `dev` processes are serialized and each Markdown replacement is atomic; arbitrary external writers do not participate in that lock.

### A merged pull request does not retire its worktree

`dev work done --pr` pushes and opens a pull/merge request, then leaves the task,
runtime, and worktree unchanged because review owns integration. `dev repo flow` can
run an explicit, run-local query for the exact head/base review and report only
portable existence, open/draft/merged/closed state, URL, provider, and observation
time. It does not query review decisions or checks, persist that evidence, or
turn it into DONE. Current `dev work sweep` does not query the forge either. Verify
integration with exact local ancestry and finish deliberately.

`dev pr list --scope local --state merged` now reports which requests the forge considers merged, and which local checkout each belongs to. `dev work sweep` still does not consult it, and that is deliberate: a squashed merge produces a commit that is not an ancestor of the local branch, so a forge saying "merged" cannot prove the work is recoverable from the remote. `dev work sweep --merged-worktrees` proves containment locally with `git merge-base --is-ancestor`, and `dev work done --merged` requires an explicit `--confirm-squash` attestation. Treat the pull-request list as a prompt to look, not as permission to delete. Equal trees after a squash are not ancestry proof and do not waive retirement's containment checks.

### Claude Workflow ephemeral cleanup is strict and version-sensitive

`dev work sweep --ephemeral-worktrees` supports the private layout verified with
Claude Code 2.1.259: validated fixed-depth `wf_*.json`, matching worktree meta and
journal paths, `runId`, `status`, `workflowProgress` agent state/isolation,
`worktreePath`, `spawnedWithWorktree`, journal `started`/`result`, and same-ID
resume existence. Unknown add-only JSON fields are tolerated because upstream has
no metadata schema version. A missing/wrong required type, changed or unsafe
source file, duplicate/path mismatch, exhausted bound, or uncertain timestamp
makes the affected evidence unknown or unavailable; dev does not guess another
layout or decode payload fields.

The 2.1.259 layout does not record provider-observed branch, HEAD, common-dir, or
an opaque non-replayable worktree-registration generation. Those are mandatory
current-ownership facts, so this adapter leaves `provider-git-identity` unknown
and its claims remain report-only. A canonical path, naming convention, or GitDir
pathname can be reused and is deliberately not accepted; stale metadata must not
attach to a replacement checkout.

V1 has no operator attestation. `killed` without a matching child result,
progress, or any same-ID resumed transcript remains `unknown` regardless of age.
Apply is available only when provider inactivity and every Git/task/artifact/
caller/runtime fact are known and safe. `--no-runtime` may produce a report but
cannot apply. Missing, prunable, unregistered, and orphan paths are report-only.
The command never closes runtimes, prunes worktree registrations, deletes Claude
metadata, or force-removes/rescues/stashes/commits dirty or ignored work.

This adapter is provider-specific behind a provider-neutral audit/service; no
other agent harness is inferred from a path or branch name. If Claude changes the
private layout, the safe behavior is an unavailable capability plus unknown
candidates until the adapter, fixtures, tested version, and both documentation
locales are updated.

### Pull-request inventory is limited by the provider surfaces

GitHub's `gh search prs` account surface cannot report a head branch, review decision, or check status, so those rows are `detail: "summary"` and cannot be joined to a worktree. An absent field on a summary row means the surface could not report it, not that the value is empty. GitLab's account list does carry branch/merge detail and therefore returns full rows, but its list surfaces report neither pipeline checks nor a normalized review decision.

Personal per-repository inventory may make one paginated query per requested role for each repository (author and reviewer by default). It covers repositories `dev` has a task for unless `--all-repos` widens the scan. `--repo` filters both account rows and local targets. Account search cannot distinguish merged from closed, so requesting merged/closed/all narrows an account/all request to local collection; JSON reports that effective scope.

The schema-version-1 local join reports expected and live branches, checkout existence, worktree registration, status availability/error, and whether the expected branch is actually checked out. Git details are omitted unless those live checks succeed. Azure DevOps pull requests are not listed at all; a configured target is reported as unsupported rather than failing the command.

### Explicit PR/MR actions

The existing `pr list` account/local/all behavior and schema-v1 fields remain.
Repository pagination adds `--scope repo`, explicit provider selection and an
additive `pagination` object. Selected details can supply checks absent from a
list; absent, failed, stale and unsupported observations remain distinct from
passing checks or ready-to-merge.

GitHub and GitLab support URL-based view/diff/checkout and guarded immediate
squash merge. Queue/auto-merge, GitLab trains, unknown permissions or unsupported
policy fields block dev's merge action; use the provider UI. There is no admin
override, and provider-side bypass privileges are not converted into an atomic
no-bypass guarantee. No Azure PR action is inferred from repository inventory.

Diffnav and native gh-dash are optional. Live provider diffs can omit binary or
oversized contents; partial terminal previews are labelled and incomplete
noninteractive patch output fails. GitHub search has a provider result ceiling;
large or incomplete search results must be narrowed rather than reported as a
complete inbox. Native gh-dash keeps its user configuration and keybindings.

PR checkout retains exact existing local changes, uses task-free worktrees or
independent catalog-backed Try clones, and requires explicit `--provision` for
project setup and submodules. Merge receipts are private durable state, not
cache. Unknown writes never auto-retry. Base sync is separately guarded and may
fail after a successful merge without changing the confirmed remote outcome.
Neither merge nor sync authorizes worktree, Try, task or artifact removal.

### Prompt open uses the current terminal, not runtime placement

`dev agent prompt open <recipe>` runs one configured child in the foreground of the
terminal/TTY that invoked it. It does not create, focus, reuse, or inject into a
Herdr, tmux, or Zellij pane. Inside Herdr it naturally remains in the current
pane. To use another Herdr pane, create or focus it manually, enter the exact
checkout, and run `prompt open` there.

This is intentionally separate from `dev work start --run`, whose dispatch target is
only the exact root pane returned for a newly created first-class Herdr worktree.
`prompt open` neither supplies a fresh runtime surface nor weakens that
exact-pane proof. `run` is the non-interactive alternative; it receives no user
stdin and defaults to a 10-minute timeout, while `open` reserves stdin for the
conversation and has no default timeout.

The configured child retains its own permission policy. Recipe instructions are
read-only guidance, not a sandbox; `dev` does not add permission flags, answer
approval prompts, or parse the response into an action.

### Prompt closeout reports do not authorize cleanup

`session-close` computes runtime-closure evidence only. An `idle` or `done`
covering agent can satisfy that one activity gate, but does not prove that work
is committed, artifacts are finalized, review is complete, or task intent is
done. Caller-contained, mixed-purpose, active, unknown, and unrecognized
sessions remain blocked or unknown as their evidence requires.

`workspace-closeout` performs the broader read-only audit: target kind,
registration/path, status availability, clean Git state, no in-progress Git
operation, known base and containment, task completion, artifact
reachability/finalization, and runtime eligibility. A merged pull request is only
evidence. Even an `eligible` audit is advisory; `dev work retire` recollects and
revalidates fresh state before any mutation. Neither recipe closes a runtime,
changes Git/task state, deletes a branch/worktree, or grants permission to do so.

### Zellij exited sessions are closed but keep their names

Zellij keeps exited sessions available for resurrection. `dev` recognizes only
the exact `(EXITED - attach to resurrect)` marker, omits those sessions from live
coverage, and refuses to create over their names; reclaim one with
`zellij delete-session <name>`. A live session name containing `EXITED` is not an
exit marker. If a session exits between native listing and layout inspection,
open fails closed and asks for a retry rather than resurrecting an old layout at
the requested checkout.

### Forge CLI sign-in is reported, never retried

`gh` and `glab` are optional and independent, and `dev` never authenticates on your behalf. When a provider's stored credential is missing or rejected, `dev` reports which provider and the exact login command — for example ``glab is signed out — run `glab auth login --hostname gitlab.com` `` — and continues with whatever the other provider returned. `dev repo remote` and the TUI REMOTE view render the partial result and warn; The account/local `dev pr list` fails only when no provider is authenticated at all; a URL action needs its selected provider. `dev self doctor` probes sign-in state, so an installed but signed-out CLI is visible before a command needs it.

Only a missing or rejected credential is reported this way. A rate limit, a permissions or scope failure, and a network error keep their full diagnostic text including the command that failed, because signing in again would not fix them. The original command and provider output remain in the wrapped error in every case.

### Agent session capture is reserved, not wired

The task schema has an `AgentSession` field and Herdr inventory can expose live agent session IDs. The production start/park/resume path does not yet capture or attach that ID. Treat the field and live inventory as observability/future integration, not a promise that `dev work resume` restores the coding-agent conversation.

### Built-in forge cache TTL differs from generated config

`dev self config init` writes `forge.cache_ttl = "15m"`. With no config file, the current built-in `Forge.CacheTTL` zero value means an existing valid cache is not rejected by age; explicit `r` refresh still replaces it. Freshness also requires a source fingerprint matching the configured GH/GL hosts and Azure targets, so an endpoint change is never hidden by the zero TTL. Legacy source-less caches remain available only through explicit `--cached` and are reported stale. Run `config init` or set the TTL when freshness matters.

Older generated configs may contain `forge.remote_limit = 100`. The field is
still accepted, but complete forge inventories are now paginated and it no
longer caps synchronization. `dev self config init` no longer writes it. The
`--limit` flag on `dev repo remote` limits rendered matches after the complete
inventory has been searched.

### Lazygit staged-message prefill is best effort

`repo --check-in=stage` writes a pending message in the exact worktree Git
directory. [Lazygit v0.59.0 uses that file for lowercase
`c`](https://github.com/jesseduffield/lazygit/blob/v0.59.0/pkg/gui/controllers/helpers/working_tree_helper.go#L191-L216), but it is a
lazygit implementation detail rather than a Git interface; uppercase `C` and
plain `git commit` do not consume it. Dev never overwrites a different existing
draft. A draft-write failure is warning-only: staging remains successful and
is never rolled back. If the integration changes upstream, the staged index
and printed message remain the recovery path.

### Portable files are not project transfer or backup

`dev fleet files` moves only explicitly selected, bounded files that both hosts
prove are untracked and ignored. It does not acquire a missing clone, transfer
task ownership/catalog/notes, run worktree provisioning, watch for later changes,
propagate deletion, remove source bytes, produce a remote-backup receipt, verify
restore, or authorize eviction. Private transaction staging is not a user-facing
backup/restore promise.

The source and target must already match by fetch identity, attached branch, and
exact commit. Apply additionally needs a verified `machine_id` pin. Native
Windows payloads remain disabled until ACL, reparse-point, held-root, and atomic
replacement guarantees are implemented and tested there; machine identity
diagnostics remain content-free.

### Windows has native SSH support and a smaller runtime surface

`dev` compiles and runs on `windows/amd64` and `windows/arm64`, and every release ships a `.zip` for each. Core repository/task/worktree operations and the SSH host domain are native: static discovery, protected-DACL managed fragments, reparse-point rejection, native `ssh-keygen.exe`, Windows Job Object cancellation, and POSIX/Windows remote bootstrap are covered. Fleet can also target Windows OpenSSH through its encoded PowerShell launcher. What still differs:

- Herdr supports native Windows. Runtime `auto` checks backend availability and falls back to `none` when no server is reachable; the `cd` directive and PowerShell wrapper still work. Fleet host connections and guarded repository workspace preparation have separate support boundaries below.
- Shell integration is `dev self shell-init powershell`. POSIX shells hand the directory back on file descriptor 3; PowerShell cannot inherit it, so the wrapper passes a temp-file path in `DEV_SHELL_CD_FILE` instead.
- `dev fleet open` starts a child shell (`%COMSPEC%`) rather than replacing the process, because Windows has no `exec(2)`.
- `dev fleet machine-id` can perform its content-free `_capability` probe, but native `fleet files` plan/apply payload helpers are denied before content is sent.
- The complete Go suite is required on native `windows-latest`. CI discovers all packages and distributes CLI/taskflow test roots, examples and fuzz seeds across eight runners; a coverage audit rejects missing results, failures and timeouts. Dedicated SSH/fleet, cleanup, handoff and privacy gates remain required. Tests for explicitly unsupported POSIX mutation transports retain narrow platform boundaries and native Windows rejection checks. Affected tests/packages and the CLI are also compiled for `windows/arm64`.
- Git paths use canonical native filesystem paths across linked worktrees and aliases; `~/` config paths round-trip on Windows. Machine identity directories are private from creation, and cache/trust temporary files receive owner/DACL protection before content is written.
- Operation lease locks validate the held file and protect an inherited private DACL before use; foreign, broadly accessible or substituted locks fail closed. Explicit Git template URLs and SCP references bypass local-filename inspection.

### SSH host management is intentionally narrow

Static `dev ssh list` is a provenance/candidate scanner, not a second OpenSSH evaluator. Dynamic `Match`, unsupported Include expansion, cycles, and scan bounds produce `complete: false`; they can block mutation even when plain `ssh` would eventually choose a value. `dev ssh show` and setup route resolution use plain `ssh -G`, so configured resolver and `Match exec` behavior may run. Fresh probes preserve `KnownHostsCommand`, `UpdateHostKeys`, and host-key policy rather than forcing a convenient answer.

Public-key bootstrap requires an explicit key or explicit Ed25519 generation and installs public material only. Config-only and existing-auth setup do not install a key. Bootstrap supports bounded ProxyJump forms plus fixed POSIX and Windows OpenSSH installers; `ProxyCommand`, custom `AuthorizedKeysFile`, forced-shell policy, and ACL-incapable filesystems require manual remediation. Once a remote installer starts, cancellation/failure is `unknown` because the key may have been appended. Dev retains local config/generated keys and never attempts key revocation, private-key deletion/copying, `known_hosts` cleanup, or automatic credential rollback. Password saving is a separate explicitly selected credential flow. Ordinary setup preserves foreign directives; source-aware onboarding and the SSH dashboard use the reviewed workflows described below.

### Direct mode has a smaller lifecycle

A direct task uses the canonical checkout and cannot go COLD, because cold cleanup would remove a directory the repository needs. Use branch-only or worktree mode for cross-machine reconstruction.

### Flow intentionally omits expert overrides

`dev repo flow` offers normal managed lifecycle actions, exact unmanaged metadata-only
Adopt/clean branch-preserving Remove, and explicit remote evidence. It does not
offer dirty commit/discard, WIP, shared-writer, ownership takeover, force, unknown-
runtime, or assume-no-runtime choices. A blocked plan shows remediation and the
compatible CLI fallback; existing command flags and structured contracts remain
available.

Task-backed lifecycle and exact unmanaged linked-checkout actions share
`internal/taskflow`, including contained removal for exact unmanaged path
retirement. `sweep` retains separate record-only reaping, orphan
salvage, and other narrow reconciliation paths. Do not assume every cleanup path
has the same planner. Raw Git and configured external tools also bypass dev's
PlanID, locks, revalidation, and result ledger.

## Current behaviors that are implemented

These were historical gaps and should not be reintroduced as limitations:

- `dev repo new|create`, `repo clone`, and `repo setup` share a preset-driven bootstrap pipeline. A plain explicit `repo new NAME` remains minimal, while a clear Git URL, local Git path, or owner/name routes through clone acquisition and preserves source history/remote. The no-argument new-repository wizard detects the same reference in its first field; for a new repository, a default-no customization gate keeps the normal `agent-ready` flow concise. Bare `repo clone` selects exact URLs from the existing forge cache; outside a checkout, bare `start` selects a fast-discovered local repository, while the in-repository path keeps its immediate current default. Both retain manual entry. A configured line selector is optional, with a built-in fallback. Text fields use a TTY inline editor, so cursor keys edit rather than inserting raw escape bytes; non-TTY readers retain line-oriented behavior.
- `repo clone --fork` and `repo fork [repo-or-path]` require authenticated `gh` and support personal GitHub forks only. They verify fork/source identity, configure `origin` as the fork and `upstream` as the source, preserve branch pull targets, and direct default/source-directed pushes to the fork. Conflicting remotes and unrelated explicit push targets block application. Fork acquisition clones the current source even when the personal fork is old. Dry-run is read-only; non-interactive application requires `--yes`. No implicit setup, push, or PR is performed, and failures retain completed effects. Ordinary clone behavior is unchanged.
- `repo new` can snapshot a local directory/repository or Git source at an optional branch, tag, or commit and confined subdirectory into a fresh history. An unpinned local Git tree includes tracked plus untracked non-ignored files; a non-Git directory includes its full current tree. Source `.git` metadata is excluded, URL userinfo is redacted, unsafe file types/paths fail before destination creation, and held root/file handles confine mutable-path races. Human plans preview paths and warn when the snapshot is live; presets can select catalog-repository subfolders.
- Repository setup supports `--check-in=commit|stage|none` (`auto` for preset compatibility). Staged setup runs before-commit setup and `git add -A` without an `after_commit` phase, cannot publish or hand off to `start`, and may prefill lazygit lowercase `c` as described above.
- `agent-ready` uses one concise deferred `AGENTS.md` starter, maintained only after purpose and implementation are established, across built-in and native setup paths. Its common top-level ignore excludes only `.specstory/statistics.json`; history, project identity, and config remain visible. Selected skills with matching source and agent targets share one installer invocation. The optional `agent-history-hygiene` initializer additionally writes pre-commit/gitleaks policy and merges missing machine-local `.project.json`/`statistics.json` rules into `.specstory/.gitignore`; custom content and transcript history remain trackable.
- Project `.dev-cli/config.toml` and `.dev-cli/scaffolds.toml` are constrained to portable setup policy. Executable project configuration is keyed to the canonical Git common directory and an exact content hash; a changed hash is untrusted until approved again.
- `dev ssh init/list/show/setup/probe/remove` provides explicit OpenSSH host onboarding without a separate host database. Dev owns only its dedicated Include, canonical `dev.d` fragments, and opt-in generated fleet registrations; all public SSH JSON is one versioned object, and TSV listing is a documented six-field selector.
- Fleet merges user-authored primary `remotes.toml` with strict generated `remotes.d` fragments, tracks `remote_os`, and uses a hidden-helper-only encoded PowerShell launcher for Windows targets. Primary duplicate aliases remain compatible; any generated alias collision fails closed.
- `dev repo context --json` exposes additive schema-v1 local/remote evidence with source, age, freshness, completeness, null/error preservation, and scoped readiness; external probes happen only with `--refresh`. `dev status` reuses the cheap local readiness projection without network access.
- `dev fleet machine-id` reports an observed UUID without changing configuration. `dev fleet files` is report-only by default, uses a separate `[local_files]` allowlist, negotiates downward-only limits before content, and requires explicit apply/replacement controls plus a matching target pin.

- `dev git worktree open --no-focus` opens/reuses an existing registered checkout's runtime
  without activation, attachment, or a shell `cd` handoff (including runtime
  `none`). It reports branch/path/backend/handle and the actual runtime surface,
  never creates/adopts/provisions work or launches an agent, and preserves open
  failures. Default `wt open` navigation is unchanged.
- `dev work start --focus` activates the runtime after non-JSON creation.
- `dev work start --run '<shell command>'` dispatches only to an exact root pane from
  a newly created first-class Herdr worktree. It is incompatible with `--json`,
  non-worktree modes, and non-Herdr runtimes, and does not wait for command exit.
- TUI navigation refuses to open a missing COLD checkout and directs the user to `dev work resume`.
- Preview-labelled `dev repo flow [repo]` is an independent full-screen TTY model. It resolves canonical/linked cwd to the exact surface, uses a picker outside Git, shows every registered worktree plus task-only records, and makes every mutation Enter-to-plan then approve. Apply revalidates task revision and exact repository/worktree/ref/runtime/artifact authority and retains partial step results. Local `r` is network-free; `R` explicitly selects fetch/query/both and keeps minimal review evidence run-local.
- `DEV_TUI_TRACE` starts at `cli.Execute`; it cannot include OS process loading. `tui.initial_view_returned` measures model construction, not renderer flush or physical terminal paint. Use it for same-profile comparisons rather than universal hardware/network guarantees.
- Runtime handles now record backend provenance and are revalidated before cleanup.
- `auto` runtime selection includes Zellij between tmux and none.

- `dev work done` opens an interactive finish wizard on a TTY when `--ff`/`--pr` are both omitted, analyzing a dirty checkout against the base (commit, discard, or cancel) instead of rejecting any uncommitted change outright; a non-interactive caller still passes an explicit `--dirty` policy and `--yes` for a destructive discard.
- Human-readable output now carries semantic color (`--color auto|always|never`), automatically disabled when `NO_COLOR` is set, `TERM=dumb`, or stdout/stderr is not a terminal.
- Explicit `dev work done` records MERGED and keeps worktree/branch; any selected task-pane closures are separately reported. Non-interactive invocation never grants implicit program or pane-closure consent. Bare interactive completion may continue into a separate cleanup wizard: it previews runtime agents and can hand caller-owned Herdr cleanup to a newly created external coordinator, which still uses ordinary `dev work retire` guards. Active agents and mixed-purpose workspaces remain blockers. `dev work done --delete-branch` remains an error pointing at `dev work retire --delete-branch`, and `--keep-worktree` warns as a no-op.
- Interactive FF preserves parent/canonical agents and other task workspaces; parent occupancy offers recheck/PR/cancel. Only exact idle/done task-worktree panes can close under final Apply. General foreground programs require separate FF file-change consent, and interactive done/retire requires `CLOSE <workspace-id>` for known program termination. Background jobs are unobserved; failed supported probes block. Programs/topology changing during confirmation require a refreshed preview. Old coordinator handoffs must be recreated. Existing unknown-runtime flags do not authorize known programs.
- `dev work retire --base <ref>` overrides task/path containment, resolving local branch, then remote-tracking branch, then commit. Apply re-resolves the same input; changed kind/ref/OID invalidates the plan. A recorded fork-point commit is never replaced by the default branch: unproved integration stays blocked with `--base <branch>` guidance. `done --merged --base-ref X` carries X through cleanup hints, wizard and external coordinator. Branch deletion still uses Git's own upstream/HEAD `branch -d` check; a non-HEAD base can leave partial completion with the branch and DONE task retained.
- `dev work sweep --base` forwards to DONE retirement; `--merged-worktrees` passes its verified base to managed tasks too. Retire/remove worktree-list authority includes only same-branch or equal/nested/containing paths, so an unrelated sibling removal no longer stales later plans in an approved `--apply --yes` batch. Target lock/HEAD or same-branch checkout changes still invalidate them.
- `dev work sweep --merged-worktrees` enumerates linked worktrees from Git rather than from the task registry, so unmanaged worktrees whose branches are contained in the base become retirable. Containment alone is never permission; dirty state, unfinalized artifacts, in-progress Git operations, and runtime refusals all still block it, and branches survive unless `--delete-branches` is passed.
- `dev work sweep --ephemeral-worktrees` adds a separate schema-v1 Claude Workflow report. The path/branch convention is only discovery; exact bounded provider linkage plus fresh Git/task/artifact/caller/runtime evidence authorizes TTY/per-item apply. Apply locks and re-fingerprints, removes without force, retains branches by default, and allows only explicit-base unchanged/contained/zero-unique `branch -d`.
- `dev work sweep` reports a branch-backed task whose branch Git no longer has as dead and offers to reap the record. Such a task cannot be finished, resumed, or retired, because every one of those paths resolves the branch first; the suggestion stays report-only until `--apply`.
- An unknown command is reported instead of discarded. `dev` silences cobra's own error printing and previously also skipped printing anything whose message began with `unknown command`, so a mistyped command produced no output at all on either stream. The message, cobra's "Did you mean this?" suggestions, and a pointer to `--help` are now printed to stderr with exit status 1.
- A stray argument to a command family is an error rather than a silent help render. `dev git worktree bogus` used to print `dev git worktree` help and exit 0 because a family has no `Run` of its own; every family node now reports the unknown subcommand and exits 1, while a bare family still prints its help and exits 0.
- Argument-count and flag errors print the failing command's usage block. `--color` still governs whether that block is colorized.
- Each command family's help carries an ASCII orientation diagram and a `See also: dev help <topic>` pointer, and `dev help <command>` resolves a command name or alias to its topic, so `dev help wt` reaches the worktrees page.
- Semantic color covers every human-readable surface, including the interactive dashboard: `dev --color never`, `NO_COLOR` and `TERM=dumb` now disable dashboard color too, which they previously did not.
- `dev work sweep` reaps a task whose repository directory no longer exists. Such a record was unreachable by every command in the binary: `done`, `resume`, `park` and `retire` all resolve the repository first, the dead-branch rule excludes direct mode, and the stale-worktree rule requires a recorded worktree path. A live runtime session rules the suggestion out, and reaping removes only dev's record of intent.
- `dev work sweep` reports a task-recorded checkout that exists but Git does not register and that holds nothing but agent artifact directories. Removal is offered only when every file inside is byte-identical to one already in the repository; anything else is reported as salvage work and is never removed, including under `--apply`.
- `dev work sweep` acts on a cold task whose worktree is still on disk. Inventory has always computed that drift for `dev work list` and the dashboard, but sweep never consulted it, so it was displayed and not actionable.
- `dev work retire <path>` reaps the matching task record. Only the by-task form set the task identity, so retiring the same checkout by path left the record behind; the DONE-state and identity checks are unchanged.
- `dev self version` reports whether the running build is a published release, and `dev self doctor` carries the same line plus the install owner, invoked/resolved executable path, and warnings for distinct `dev` copies on `PATH`. Nothing in the tool answered "am I current?" before, and `go install ...@latest` resolves to the newest tag, so an untagged feature was invisible to anyone installing it.
- A release publishes platform archives and `SHA256SUMS` and takes its notes from `CHANGELOG.md`. Earlier releases published a GitHub release object and nothing else, so their assets are absent by construction.
- A release publishes Windows `.zip` archives alongside the Unix `.tar.gz` set and refreshes the in-repo Scoop manifest (also pushed to its bucket when configured). The `daviddwlee84/homebrew-tap` repository independently synchronizes stable binary formulas hourly or by manual dispatch, using its own token. It validates checksums and formula installation before committing; a failed tool keeps its previous formula. Retry with `gh workflow run sync.yml --repo daviddwlee84/homebrew-tap -f tool=dev-cli`. Stable Homebrew installs use prebuilt binaries; `--HEAD` still builds from source. Application releases no longer write the tap or need a tap-writing token.
- `dev self upgrade` checks the exact release's asset inventory. A standalone install downloads its platform archive and verifies `SHA256SUMS`; if no asset exists for that platform, it offers a native source build of the exact tag. New releases include a compact `dev-cli_<tag>_source.tar.gz` verified against `SHA256SUMS`, excluding conversation history; older releases use Go's configured module verification and can require a much larger download. This source fallback and compact archive are available starting with v0.2.35. Network errors, missing checksum entries, and checksum mismatches stop the upgrade. Source builds use the installed Go toolchain, two workers and a 20-minute build limit; a successful candidate must report the expected version before replacement. `--check` never compiles and missing tools are reported before confirmation. Homebrew, Scoop and `go install` ownership still delegates to that manager. Replacement uses atomic rename (Windows moves the live `.exe` aside and sweeps it on the next run); a changed target aborts replacement.
- Android/Termux currently has no published binary. Use `pkg install golang clang git` for native build dependencies. Source upgrades set `GOOS=android`, enable CGO with Termux Clang and disable automatic Go toolchain downloads. Linux archives can fail on Android syscalls and are never substituted. Go must meet the selected release's `go.mod` requirement. An older binary without source fallback needs a one-time native build of a pinned, checksummed source archive into a staging directory, version verification and replacement of the standalone executable; see the repository README's Termux recovery example.
- Native Termux SSH setup and discovery use the verified private home under `/data/data/com.termux/files/home` or `/data/user/<Android-user>/com.termux/files/home`. Exact system/app ownership and directory identity are revalidated; descendant symlinks and unsafe user paths remain blocked. Android SELinux app-data labels are compared without relabeling, encrypted files retain their inherited metadata, and new files use `RENAME_NOREPLACE` because app hard links are denied. Shared storage and other app-data layouts remain outside this support. Native tests cover first configuration, updates, key generation, cache persistence and metadata mismatch rejection; desktop tests retain hard-link attack coverage. See [Android's app sandbox](https://source.android.com/docs/security/app-sandbox).
- On macOS, guarded configedit/SSH staged replacements recognize only the kernel-managed `com.apple.provenance` tag (11 bytes, first byte `0x01`). The kernel assigns each new file the writer's provenance; dev never copies or requires the source value on a replacement, but still observes it on the same file for stale detection. Other attributes and unrecognized provenance values retain strict checks. This covers hygiene redact/repair-encoding/restore and SSH init/format; apply/recovery errors retain the underlying cause. This macOS exception does not weaken Android's inherited-label equality checks.
- Since v0.2.23, `dev self upgrade` refreshes an existing default bundled skill through the updated executable. `dev self doctor` and `skill install --check` expose drift; `skill uninstall` removes only unchanged manifest-owned files and matching agent links. Legacy and direct package-manager upgrades need an explicit `skill install` once; custom directories remain explicit. See [skills management](../guides/skills-management.md#bundled-dev-cli-skill-lifecycle).
- An interactive `dev` command prints one dim "newer release available" line at most once a day, read from the day-old release cache; it never blocks on the network. For the TUI, a stale-cache background refresh starts only after the initial view returns. `[update] check = false` or `DEV_NO_UPDATE_CHECK` disables it.

## Claude Code status matrix

| Surface | Status on 2026-08-28 | Compatibility note |
|---|---|---|
| core agentic loop/tools | official | exact tools depend on surface/model/policy |
| worktree isolation | official, rapidly evolving | cleanup, baseRef, resume, and safety details are version-sensitive |
| subagents | official | fork/background defaults and naming changed across 2.1.x |
| Agent view | research preview | retain manual sessions/worktrees fallback |
| agent teams | experimental, disabled by default | no automatic worktree isolation; resumption/task/shutdown limitations |
| Dynamic Workflows | versioned feature | requires v2.1.154+; availability/config and limits vary by release |
| Agent SDK | official SDK | language SDK parity and event availability can differ |

`TeamCreate` and `TeamDelete` are historical tools removed in v2.1.178. The old `Task` worker tool name was replaced by `Agent`; do not confuse either with Task-list metadata tools.

## Documentation-stack limitations

- `mkdocs-static-i18n` reports that `zh-TW` is not a Lunr language, so Chinese search does not receive a dedicated Lunr stemmer/segmenter. Navigation and pages still build.
- `mkdocs-llmstxt` skips pages after static-i18n remaps them. This project replaces that empty output with a deterministic local generator and runs strict builds again.
- The copy-to-LLM plugin's button labels remain English on zh-TW pages; this is cosmetic.
- MkDocs and Material are pinned below their next major versions because the selected plugin stack targets MkDocs 1.x/Material 9.x.

## Reporting a compatibility change

Update the owning guide, both languages, this matrix, and [Sources and freshness](sources-freshness.md). Include the tested binary/version and a code/test or official-source link. Never preserve a known false statement for backward documentation compatibility.

## Sources

- [`internal/runtime/runtime.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/runtime/runtime.go)
- [`internal/cli/flow.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/cli/flow.go)
- [`internal/taskflow`](https://github.com/daviddwlee84/dev-cli/tree/main/internal/taskflow)
- [`internal/flowtui`](https://github.com/daviddwlee84/dev-cli/tree/main/internal/flowtui)
- [`internal/cli/done.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/cli/done.go)
- [`internal/cli/sweep.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/cli/sweep.go)
- [`internal/ephemeral`](https://github.com/daviddwlee84/dev-cli/tree/main/internal/ephemeral)
- [`internal/task/task.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/task/task.go)
- [`internal/forge/cache.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/forge/cache.go)
- [`internal/note/index.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/note/index.go)
- [`internal/note/store.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/note/store.go)
- [`internal/note/sync_windows.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/note/sync_windows.go)
- [`internal/cli/upgrade.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/cli/upgrade.go)
- [`internal/cli/version.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/cli/version.go)
- [`internal/cli/prompt_command.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/cli/prompt_command.go)
- [`internal/handoff`](https://github.com/daviddwlee84/dev-cli/tree/main/internal/handoff)
- [`internal/closeout`](https://github.com/daviddwlee84/dev-cli/tree/main/internal/closeout)
- [`internal/retire/audit.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/retire/audit.go)
- [Central Homebrew formula synchronization](https://github.com/daviddwlee84/homebrew-tap#one-writer-for-formulas)
- [`internal/scaffold`](https://github.com/daviddwlee84/dev-cli/tree/main/internal/scaffold)
- [`internal/projectconfig`](https://github.com/daviddwlee84/dev-cli/tree/main/internal/projectconfig)
- [`internal/cli/fleet_exec_windows.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/cli/fleet_exec_windows.go)
- [`internal/cli/ssh.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/cli/ssh.go)
- [`internal/sshhost`](https://github.com/daviddwlee84/dev-cli/tree/main/internal/sshhost)
- [`internal/fleet/managed.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/fleet/managed.go)
- [`internal/fleet/transport.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/fleet/transport.go)
- [`internal/cli/fleet_files.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/cli/fleet_files.go)
- [`internal/localfiles`](https://github.com/daviddwlee84/dev-cli/tree/main/internal/localfiles)
- [`internal/repocontext`](https://github.com/daviddwlee84/dev-cli/tree/main/internal/repocontext)
- [`.github/workflows/ci.yml`](https://github.com/daviddwlee84/dev-cli/blob/main/.github/workflows/ci.yml)
- [`.github/workflows/release.yml`](https://github.com/daviddwlee84/dev-cli/blob/main/.github/workflows/release.yml)
- [Tap synchronization workflow](https://github.com/daviddwlee84/homebrew-tap/blob/main/.github/workflows/sync.yml)
- [Claude Code parallel agents](https://code.claude.com/docs/en/agents)

## Dashboard lifecycle additions

Dashboard workflows reuse CLI/taskflow policy and defer terminal handoffs until exit. Try removal is explicit disposal, not verified backup-based eviction. Trash uses native macOS/Windows facilities or Linux GIO, fails without supported recycling, and never authorizes permanent fallback. Local Try JSON adds removal identity/method without removing existing fields. See [dashboard actions](../guides/dashboard-actions.md).

## Explicit SSH machine management

`dev ssh manage` compares SSH aliases, fleet profiles and optional Herdr 0.9.0 saved
machines. Existing names stay independent; registration, rename/remove and Herdr
enable/disable are selected actions with a preview. `dev ssh format`, `organize`
and `restore` provide optional guarded local edits and private recovery. Existing
`ssh list` JSON/TSV and fleet snapshot contracts remain compatible. See
[SSH host management](../guides/ssh-hosts.md#machine-management-and-configuration-organization).

## Local triage compatibility

`dev triage` is an additive interface with its own schema-v1 JSON report. Its guarded synchronization actions preserve task states, and its cleanup uses a stricter clone-bound ignored-directory guard. Existing sweep, flow, expert CLI flags, and `dev work list --json` retain their contracts. See [local triage](../guides/local-triage.md).

## Dashboard navigation and organizer entry

Enter opens a repository/task row or starts FLEET host navigation. Space expands or collapses REPOS/FLEET trees; flat lists leave Space unused. REPOS/TRY `Ctrl+O` offers organization of the
current item, filtered results, or all local work; multi-selection belongs to the
independent triage screen. `1–7` selects TASKS, REPOS, FLEET, TRY, REMOTE, SKILLS,
and MCP respectively. TASKS state filters live in its action menu (`a` still
shows done tasks). Click a data column for ascending → descending → default
ordering; FLEET HOST groups machines. Sorting is local to each view/session and
uses the current snapshot, with unknown values last. The footer keeps two lines
of primary actions and navigation plus a version/update row; tools, state filters and sorting are in
`Ctrl+O`, and `?` opens contextual Keys/Guide/Manual help. Existing custom tool bindings for `4–7`
need reassignment; `x`/Ctrl+A are no longer reserved dashboard selection keys.

Triage uses grouped repo/Try checkboxes, mouse selection, and Ctrl+A all/none
within the filtered scope. Results preserve failures when returning to the
dashboard. Git synchronization diagnostics retain a category, exit code, bounded
redacted output and a next step; old receipts cannot recover discarded reasons.
Retries require a new preview. Authentication, fetch and rebase are never
silently performed as error recovery. See [local triage](../guides/local-triage.md).


The skills management wizard uses the directly installed `skills` dependency
(compatible 1.x from 1.5.23) and never falls back to npx. Native inventory and Go
update checks do not need that provider. Experimental install re-resolves native
sources/ref and may change the lock; it does not promise the old hash.
Experimental sync reads existing node_modules for selected project agents.
This is separate from transfer preparation's pinned-provider/verified-payload
contract. REPOS caches supply presentation only; Git/runtime/task authority still
requires fresh observations and operation-time validation.

## Dashboard discovery registration (v0.2.24)

The first REPOS visit selects the startup repository without reordering; clicking
the selected row opens its actions. An outside startup Git repo offers clickable
previews to append its main root to `paths.repo_paths` or its parent to
`paths.scan_roots`. The active file, including `--config`, remains the only config
source. Comments, existing order and inherited defaults are preserved. Prefer exact
entries for isolated repos; parent scans also cover sibling projects and require
explicit confirmation. Guarded writes support macOS/Linux with private recovery
under `$XDG_DATA_HOME/dev/config-recovery`; symlink configs, unsupported TOML layouts
and other platforms offer manual edits and the config editor. Failed scans remain
unknown. Successful saves refresh local inventory; reload failures are reported
separately. CLI flags and existing JSON contracts are unchanged.

## Contextual Help and compact skill entry (v0.2.24)

Dashboard Help starts with Keys for the current view, followed by Guide and
Manual. View scope applies to TUI search; Manual searches all embedded CLI
topics. Selected-row explanations are frozen at Help opening and cannot refresh
or authorize an action. Help starts no external loads or probes. The dashboard,
flow and triage remain independent interfaces.

Help and Ctrl+O use the same floating popup, at most 104 columns × 32 rows;
terminals below 80 columns or 22 rows use the full screen. Clickable controls,
scrollbar dragging, Help expansion and article panning support touch use.
Closing or scrolling a popup never activates the dashboard beneath it. Existing
actions, approval requirements, color meanings, CLI flags and JSON stay intact.
See [contextual Help](../guides/tui-repos-bootstrap.md#contextual-help-v0224).

The installed `dev-cli` entry is intentionally compact; detailed references
remain in the bundle and are read only for matching advanced operations.
`dev --skill` and `dev agent skill print` still output the exact installed `SKILL.md`,
preserving dotfiles-installer compatibility. Use leaf `--help` for syntax,
`dev help <topic>` for workflows and conditional references for coordination
details. Existing installation, ownership checks and refresh rules are unchanged.

Printing `--skill=true`, `skill print` or `help` skips application config loading,
release nudges/checks and stale Windows upgrade-binary cleanup. Cobra `--help`
and `--version` also remain static. Ordinary commands, including `--skill=false`,
retain startup maintenance; invalid arguments, flags and color values retain
their errors on the document commands.

## Dotfiles and fleet host observations

Chezmoi is optional. Passive dotfile status works without executing it; native
operations require it. Missing, ambiguous or unsupported configuration stays
unknown. Source revisions are not deployment receipts. The author preset is
optional; experimental platform recommendations do not imply packaged dev support.
Remote status needs a compatible remote dev and uses a fixed content-free helper
on POSIX or native Windows; older versions remain explicitly incompatible.
Existing fleet list/snapshot fields are retained. Repository snapshots add
optional `git_known`; older snapshots without it remain unknown in the TUI. TUI background
reads do not attempt password fallback, and cached repo matches are historical
evidence until refreshed. Herdr host registration requires a compatible machine
CLI; attachment does not require a running local Herdr server.
See [Dotfiles](../guides/dotfiles.md) and [host actions](../guides/remote-fleet.md#dashboard-host-tree).

## FLEET Herdr catalog state

FLEET hides local by default; a or the menu reveals it collapsed at the end
for this session. Hidden local data is excluded from search and coverage. HERDR
reports a shared local catalog observation (not added/enabled/disabled/mixed or
unknown), separately from repository STATE and runtime LIVE. Per-profile
enable/disable/remove work inside or outside Herdr, retain remote sessions and
refresh only catalog metadata. Connection eligibility and catalog cleanup are
separate. --no-runtime skips Herdr; background_refresh controls only automatic
repository SSH reads. Existing fleet snapshot JSON is unchanged by this UI
metadata. See [host controls](../guides/remote-fleet.md#dashboard-host-tree).

Fleet Enter and `dev fleet open` detect `HERDR_ENV=1` and use an explicit remote
session. Repository preparation requires the new compatible remote helper and
verifies path/Git identity before Add/Enable. Inside Herdr, dev returns a native
sidebar target; outside, it attaches to the selected session. Herdr 0.9.0 has no
public caller-client activation API, so neither route uses session-wide focus.
Old helpers fail before workspace effects. Cancellation and partial failure do
not open SSH automatically; `--no-runtime` selects SSH directly. Host Enter works
without remote dev and may bootstrap through native attachment. Outside Herdr,
repository preparation needs a ready remote server; use host navigation first
if it is missing, then retry the repository.

Windows x86_64 host Add/Enable/Connect and host navigation are supported through
Herdr 0.9.1 or a compatible newer installation. Native Herdr checks platform and
server compatibility and retains installation/replacement approvals. Use the
complete Windows package, including ConPTY. Dev's `_herdr-repo` workspace
preparation remains Linux/macOS-only; open Windows repositories through native
Herdr or explicit SSH. Connection settings must live in the exact SSH alias;
fleet-only overrides and password sources are not forwarded.

## SSH diagnostic contract

`ssh_diagnosis` is a new schema-v1 local report; existing probe/show/list JSON is
unchanged. Native route collectors ship for macOS, Linux and Windows. Unsupported
QoS marking or opaque proxy/bind paths remain explicit unknown/unsupported states.

## Feedback and repair contracts

Feedback adds schema-v1 draft, issue-preview/result and repair-plan/result JSON.
Reports and issue receipts are durable private state, with a separate public
projection for SSH evidence. Issue target/content revisions and repair plans
are checked before mutation; unknown publication outcomes require reconciliation.
The `feedback-fix` recipe requires a verified HOT task/checkout and an explicit
agent profile for launch. Existing start defaults and JSON are unchanged.

## Machine registry and optional discovery

The SSH dashboard and explicitly expanded `ssh list` join local connection
profiles with canonical machine bindings and dated source observations. Tailscale
is an optional executable; `doctor` checks presence only. Missing CLI/daemon data
never disables ordinary SSH or LAN discovery. `ssh list` without discovery flags
and alias completion retain their static contract; `--tailscale` explicitly reads
local daemon status, and `--lan` reads cache rather than scanning.

LAN discovery is native, needs no scanner dependency, and requires bounded
on-link IPv4 ranges/ports. mDNS, IPv6 range scanning, automatic scans and automatic
host-name-based identity merges are not implemented. Open port, SSH banner,
Tailscale online state and reverse-DNS name do not prove authentication. A `ready`
LAN report means every probe finished; additive `probes` counts and the
`no_reachable_endpoints` warning distinguish an unreachable scan (for example,
macOS Local Network privacy) from an empty network. Status values are unchanged.

`paths.state_dir/machines/registry.db` is a private durable SQLite store. The
already-linked Go driver needs no external sqlite executable. Registry UUIDs are
controller-local grouping IDs and cannot substitute for remote `machine_id` pins.
Explicit unlink/merge affects only registry associations; source changes remain
stale/unresolved. Discovery caches are safe to clear; the registry is not cache.
Source-aware setup retains native host-key policy, uses `--auth existing` for
Tailscale policy authentication, and does not enable Tailscale SSH or manage its
ACLs. See [SSH onboarding](../guides/ssh-hosts.md#discovery-and-canonical-machines).

## SSH key inventory and permission preflight

`ssh key list` needs no alias/OpenSSH evaluation by default; agent enumeration is
optional (`--no-agent`). Explicit `--alias` can execute configured Match exec or
resolver behavior through `ssh -G`. Public-only candidates, unavailable agents,
unsafe paths and incomplete scans remain visible as limitations. No private key
contents are listed and neither catalog mode repairs or installs anything.

The setup wizard offers only exact, reviewed tightening for canonical SSH setup
paths and a selected key/companions. Unrelated files, ownership changes and unsafe
links/metadata remain manual. Automatic mode tightening is macOS/Linux only;
Windows validates its existing ACLs and leaves repairs manual. Completed repairs are retained after later cancel;
this permission stage is separately confirmed before the main onboarding plan.
Optional registration accepts zero checkboxes without treating it as cancellation;
required host/source multi-selection keeps its existing cancellation behavior.

## SSH key providers and hardware/vault boundaries

Named Bitwarden/1Password/Secretive or custom agents use validated Unix sockets,
public-only selectors and canonical v2 managed fragments. V1 output remains
unchanged when no new directives are needed; dev v0.2.37 and older refuse v2
management. Native Windows explicit agent selection remains unavailable pending
pipe identity attestation; its existing native OpenSSH agent flow is unchanged.
Provider-location discovery is stat-only; explicit key inventory queries the agent.
Only the native no-identities response is a complete empty inventory, not a generic
agent error. Desktop handoff binds a complete baseline and the same socket instance.

Ordinary Ed25519 generation is separate from interactive FIDO generation. FIDO
capability observations do not enumerate devices or run resident-key download.
Unknown custom toolchains may be explicitly attempted, not labeled hardware-ready;
known incompatible or unsafe tools block. Native Windows-controller generation
and automatic Secure Enclave provisioning remain unavailable. Remote fleet-source
imports also exclude named-agent selection and new hardware generation. Interactive setup does not prove
unattended fleet readiness for keys requiring PIN/touch or passphrase interaction.

Vault creation has a separate approval and retained public receipt. Bitwarden's
experimental memory/native-context mode requires both approvals, safely bound
native profile/tool context, frozen child environment/cwd and no-interaction.
Session/base URL is not endpoint identity: native context consistency never becomes
endpoint-verified success. Unsupported ACL/path/wrapper/platform conditions fail
closed without permission repair or native configuration changes. Created items
survive missing agent visibility and later SSH cancellation; no implicit retry,
private-key import/source deletion or hardware/vault revocation is introduced.
Cross-builds and fake runners do not validate real hardware or unlocked vaults.
See [key backends](../guides/ssh-hosts.md#choosing-where-a-signing-key-lives).

## Standalone SSH key doctor

`ssh key doctor` needs only bounded local metadata reads: it does not depend on
ssh, ssh-keygen, an agent or an alias. Its default report is non-mutating even
when repair is possible. `--key` explicitly restricts scope; `--fix` is a separate
confirmed action using the same narrow permission core as setup. Incomplete or
blocked scans prevent the whole fix, and post-repair verification preserves
partial/unknown outcomes. This adds no ownership repair, ACL rewriting, key-file
content repair, recursive chmod or remote credential management.


## Remote SSH profiles and credential providers

The SSH remote v1 helpers are separate from the local-files protocol. Capability
may initialize the remote user's dev UUID; it never updates a configured trust
pin or the controller's canonical machine registry. Static export needs no agent
or SSH evaluation; selected resolve/key operations are explicit. Old or absent
remote dev affects only that source, and passive listings can retain stale cache.

Local imported aliases use controller keys and host-key policy. Remote-native
connect uses source-local keys and revalidates the selected fingerprint there.
Neither path transfers private keys, forwards agents, or retries an executed
session. Native Windows helper arguments remain allowlisted and encoded as data.
Derived public companions are local, no-replace writes under the existing SSH
operation lock; native ssh-keygen retains passphrase interaction.

Password saving is optional and requires matching controller-side authentication
evidence. macOS Security framework, Windows Credential Manager and an available
Linux Secret Service provide the default system backend; optional Bitwarden uses
its installed unlocked CLI. Missing/locked providers do not disable key-based SSH
or permit plaintext fallback. Credential TOML stores only scoped policy/references;
unknown writes do not authorize blind retries. Explicit fleet password sources
keep priority. Credential/SSH-key vault migration, YubiKey provisioning and Apple
Passwords export are not included in this feature.

Ordinary native sessions retain remaining user SSH behavior. Private temporary
password/exact-key configurations preserve supported settings and reject
LocalCommand, port forwarding, SetEnv and `%`-expanded RemoteCommand.

An unselected native-only ProxyCommand session may connect after fresh static and
effective-source checks. It does not expose reconstructed route/proof authority;
opaque route import, cycles and unsupported selected-key flows stay rejected.

## Repository hygiene

`dev git hygiene` provides staged/worktree/history scopes, per-repo block/warn/off
policies, private local identity imports and reviewed text replacement/recovery on
macOS, Linux and Windows. CI uses public rules only. See the
[hygiene workflow](../guides/hygiene.md) for schema-v1 coverage and hook contracts.

`hygiene repair-encoding --file PATH [--invalid replace|remove]` previews
working-file UTF-8 repair; `--apply --plan ID --yes` applies the reviewed plan,
with `--writer-stopped` required for artifacts. Index bytes stay unchanged.
Schema 1 retains `unsupported_text_encoding` and adds optional `encoding`
diagnostics and historical `commit` to coverage gaps; repair plan files also
carry encoding diagnostics. Repair does not claim a successful secret scan.

### Hygiene summary JSON contract

`dev git hygiene report --json` emits `kind: "hygiene_summary"` with
`schema_version: 1`. Prefer it to parsing scan output or human tables. Existing
scan finding fields stay unchanged; the additive optional `value_id` is keyed by
private repo state and category/rule/value, allowing same-value aggregation
across files without exposing the value. Finding `file_id` and file-summary
`file_id` privately key the exact path, avoiding collisions between masked
display paths. Older reports may lack these IDs.

| Fields | Contract |
|---|---|
| `report_id`, `report_kind`, `scope`, `status`, `created` | Identity and historical scan result/time; summaries retain the underlying status |
| `policy_current`, `checkout_current` | Current effective policy digest matches; checkout root matches. Neither verifies current source bytes |
| `audit`, `public_only`, `rescanned`, `sections`, `top` | Scan mode, whether this invocation rescanned, selected group names and row limit |
| `filters` | Optional `dispositions`, `rules`, `categories`, `paths` lists, applied before aggregation |
| `totals` | `findings`, `occurrences`, `blocked`, `warnings`, `accepted`, `gaps`, `files`, `rules`, `scanned_files`, `skipped`; findings/counts reflect filters, coverage retains the whole scan |
| `severities[]` | `disposition`, `findings`, `occurrences` |
| `rules[]` | `rule`, `category`, `disposition`, `findings`, `occurrences`, `files`, optional `distinct_values`, `values[]`, `omitted_values` |
| `rules[].values[]` | `value_id`, `rule`, `category`, `masked`, `length`, `occurrences`, `files`, `findings`; never raw values |
| `files[]` | `file`, optional `file_id`, `disposition`, `findings`, `occurrences`, `rules[]` |
| `categories[]` | `category`, `disposition`, `findings`, `occurrences`, `rules` (count) |
| `findings[]`, `gaps[]`, `skipped[]` | Finding drill-down only with `--findings`; coverage gaps and text exclusions remain visible |
| `omitted` | Optional `rules`, `files`, `categories`, `findings` omission counts |
| `file_counts_complete` | False for legacy findings without file IDs; their file counts are lower-bound masked-path groups |
| `values_shown`, optional `values_truncated` | Masked-value selection and whether capture reached its limit |
| `values_status` | `complete`, `truncated` or `failed`; empty/absent for uncaptured values or legacy records |

Unselected/empty optional arrays may be omitted. Group rows rank block, warn,
accepted, then occurrences descending, findings descending and name ascending.
`--top` defaults to 10 (`0` means all), limiting ranked lists and masked values
per rule; totals are not truncated. `distinct_values` is absent when any selected
finding in that rule lacks a value ID. Capture limits are not proof of complete
value coverage. Reported filter values are policy-masked; invalid path globs
are rejected.

Default latest lookup is per checkout and excludes snapshots; an explicit
`--report ID` can name another checkout's stored report. These are historical
observations, not current clean authority. A stored summary exits 0 even with
blocking findings or gaps. An incomplete `--rescan` emits its summary and exits
non-zero; this summarizer is not a replacement for the blocking scan hook.

Default Go credential verification and generic privacy noise filtering change
new scan findings, not schema 1 or previously stored reports. They apply equally
to normal and audit scans. Explicit private rules and customized secret detectors
retain their semantics; see [detector boundaries](../guides/hygiene.md#local-identity-rules-and-exceptions).

`--values` implies a rescan unless `--report` names a scan captured with values.
Only masks are public: secrets retain first/last two characters plus length
(length only below 12), known private rules `[private:N]`, email
`a•••@d•••.tld`, IPv4 `a.b.•.•`, IPv6 `first:•••`, home path `Users/x•••`.
Raw values/context stay in a private 0600 `<report-id>.values.review.txt` outside
Git, never stdout/JSON/scan records. `dev git hygiene review-path <plan-or-report-id>`
prints the private location only; never paste its contents into chat, Git or CI.
Count and byte bounds limit capture; oversized values are omitted and set
`values_truncated`. A sidecar failure saves a partial report with a
`values_capture_failed` gap and `values_status: "failed"`, without a review-path
hint.

Hygiene redact/repair-encoding/restore/manage and artifact finalize/archive/
migrate share the artifact writer guard. Other covering live agents always
block. Automatic caller exemption needs a valid, different UUID in every
target artifact's actual SpecStory-generated anchored preamble. Otherwise,
including unknown caller identity, global `--allow-shared-checkout` must explicitly
attest disjoint ownership. An identified caller-owned live transcript is refused
even with the override.
`restore --apply` checks the receipt's exact paths. See the
[writer rules](../guides/hygiene.md#artifact-writer-guard).

## Hygiene rollout and selected skill removal

Repository hygiene is a developer commit procedure and needs no installed agent
skill. Batch migration retains specialized legacy finalizers and custom settings;
it does not yet replace the full agent-history-hygiene lifecycle. Gitleaks 8.30+
compatible 8.x is required by setup/scan. Cached machine imports never query
remote hosts or credential providers.

Skill removal requires verified native ownership or a bundled install manifest,
explicit agent scopes and dependency checks. Windows npm-shim removal uses system
PowerShell and bounded process-tree cancellation; unsupported shell syntax or
other shim mutation actions fail closed. The dedicated native removal tests are
required alongside the complete native Windows suite; a passing test run does
not expand the documented unsupported mutation surfaces.

## Native artifact closeout (v0.2.40)

Product-first remains the default: commit products and leave an empty index.
Optional `prepare --specstory-path` pins the exact provider/UUID/capture-path
selection, including archive handoffs, without weakening ambiguity, traversal or
symlink refusal. Finalizers recheck live writer/source guards and locked native
intent revisions; `--writer-stopped` never overrides a recognized live writer.

Explicit co-commit currently requires `claude:UUID`, in-checkout SpecStory capture,
a feature-only index and a separately installed canonical v2 helper. The authentic
wrapper must start without `--allow-commit`; dev never launches/closes an agent.
Canonical v2 source is maintained separately in `agent-skills`; the helper is not
bundled or automatically installed/upgraded with dev. An installed helper with
compatible v2 capabilities is required. Missing capabilities, changed helper/tool
identities and v1 journals fail closed; native Windows co-commit is unsupported
pending a verified native backend. The external-archive lane is not a co-commit
destination.

The native adapter observes executable identity without changing the installation.
Python and Bash must resolve to regular executables owned by root or the current
user, with no group/other write permission. A writable toolcache or framework
installation is rejected even when it is on `PATH`; dev does not chmod it or
weaken the guard. Select an already trusted interpreter/tool installation instead.

Queue success—including `queued_but_not_bound`—requires the agent to report
finalization queued and exit, preserving the real recorder's `queue_ack` evidence.
`--run-id` only repairs an exact existing binding, not queue or lifecycle proof.
External finalization delegates prepare-only, rechecks native Guard/CAS and helper
journal revision, then permits one commit-capable call. Uncertain outcomes are
reconcile-only. Commit proof includes exact parent/tree/full normalized message
and unique request identity. Status/readiness never reconcile native records;
schema-1 `artifact_handoffs` keeps persisted Intent fields separate from
`co_commit_observation`/`observation_error`.

V2 uses no-cloud through run/sync/export and requires exact export digest plus
request/session linkage, not idle or mtime alone. Durable private beforeimages
and receipts bind all finding occurrences and source/index/tool/policy identities.
Eligible staged products are scanned read-only; only selected artifacts are
sanitized. Read-only review cannot authorize apply. `reviewed_noncredential`
releases only that already-sanitized run's rotation gate, never restores secrets,
creates blanket exceptions or bypasses hooks. Actual credentials still require
rotation; unknown findings stay blocked. See [AI artifacts](../guides/ai-artifacts.md).

## Agent history archives

History policy is opt-in through `artifact setup` or `repo setup --artifacts`.
Only SpecStory Markdown and explicitly selected files are capture sources.
Archive copies require post-writer proof; off stores unscanned input, while
check/redact use enabled source hygiene rules. Native session databases, cloud
resume, automatic knowledge mining, encrypted/LFS archive filters and original
remote history replacement are outside this integration.

Current file snapshots cap at 128 MiB, inventories at 10,000 files and plans at
256 selected files. Split migration requires git-filter-repo (native CI pins
2.47.0) and complete locally recoverable refs. Backup coverage and partial results
remain explicit. Existing commit finalizers and intent fields retain their lane;
older binaries cannot consume new external-archive intent fields.

Readiness checks canonical Git common-directory identity for intents not matched
to the checkout path before requiring branch identity for a moved intent.
Unrelated pending/finalized records proven to belong to another repository no
longer block detached checkouts, including normal pinned submodules. Relevant
pending intents, ambiguous repository/moved-intent identity and unreadable stores
still block; exact finalized-receipt checks are unchanged. Child artifact
observation failures report the underlying cause. Empty children use the stricter
path-based claim checks described above, not parent-inherited Git discovery.

## SSH dashboard observations (v0.2.34)

The SSH dashboard has a native discovery/setup UI and profile tree. Missing registry state is empty; unsafe registry state is a recoverable issue and never proof of missing bindings. In-memory discovery survives cache failure. Background Tailscale status is enabled by `[tui.ssh].background_refresh`; neither this nor plain refresh scans LAN or authenticates SSH. Private activity records are durable and separate from discovery cache. Ping is optional and never gates SSH; proxy network stages remain unobserved. New diagnostic flags/fields are additive, and existing alias/list JSON contracts remain unchanged.

## Snippet sharing and composed scaffolds

Language/tool components add gitignore templates and opt-in skill suggestions to
existing presets. `--component` overrides the preset component list; `none` clears
it. Explicit `--gitignore` keeps its override semantics. Existing v1 settings and
legacy skill/placeholder IDs remain valid. The normal wizard hides untouched
legacy skill suggestions and no longer creates empty Claude plans directories
or placeholder files. Existing files and settings are retained.

[Snippets](../guides/snippets.md) use independent GitHub/GitLab identities and
metadata snapshots. REMOTE defaults to repositories and switches to snippets
explicitly. Own-account listing does not crawl projects; --project selects one
GitLab project. Content-search budgets limit inspected text, not HTTP transport
bytes. Incomplete coverage is surfaced in human and JSON output. GitHub secret
is link-readable; GitLab private uses account/project permissions. Unknown
creation results are never retried automatically.

## Optional dashboard observations

The dashboard version hint uses the existing update configuration and release
cache; it does not perform upgrades. REMOTE statistics are optional dated
observations. Existing remote JSON/cache v2 and snippet JSON schema 1 gain an
optional `metrics` object (and Gist `node_id` identity); existing fields retain
their meaning. Each count carries `state`, optional `value`, `observed_at`, and
an optional bounded error. A failed refresh may retain the previous value/time
with `state: error`; `attempted_at` then records the later attempt. Missing/null
counts never mean zero. Inventory `complete` remains independent of statistics.
Old caches remain readable. Missing GraphQL permissions or older GitLab schemas
leave counts unavailable while repositories remain usable. See the
[dashboard guide](../guides/dashboard-actions.md#remote-statistics-and-sorting).
