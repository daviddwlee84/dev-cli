# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

`AGENTS.md` is the canonical repository guidance file. `CLAUDE.md` is a symlink to it; edit this file rather than replacing the symlink.

## Toolchain and commands

- Go 1.26.4 (from `go.mod`) builds the CLI. Python 3.11+ and `uv` are used only for the documentation site.
- `make` / `make all` runs `fmt -> vet -> test -> build`. `make fmt` runs `gofmt -w .` and therefore modifies files.
- There is no working `make lint` recipe even though `lint` appears in `.PHONY`. The repository's static gates are formatting and `go vet`.

```bash
make build                         # build ./dev with git-derived version metadata
make test                          # go test ./...
go test -race -timeout 20m ./...   # CI test command
go test ./internal/gitx -run '^TestAddWorktreeUsesExplicitBase$'  # one test
go test ./internal/cli -run '^TestName/Subtest$'                  # one subtest
make vet                           # go vet ./...
files="$(gofmt -l .)" && test -z "$files"  # format check that preserves gofmt failures
make e2e                           # real CLI lifecycle in an isolated temporary HOME
make skill-sync                    # regenerate command docs, then rebuild embedded skill
make skill-check                   # fail when command tree and generated skill reference drift
make install                       # binary under PREFIX; skill in user agent directories
```

Documentation uses the same sequence as CI:

```bash
uv sync --frozen --extra docs
uv run python scripts/check-docs.py --source
uv run mkdocs build --strict
uv run python scripts/check-docs.py --site site
```

If generated `docs/llms*.txt` files drift, regenerate them with `uv run python scripts/check-docs.py --source --generate-llms` and then rerun the documentation checks.

## Architecture

The executable path is deliberately shallow:

```text
cmd/dev/main.go
  -> cli.Execute()
  -> cli.NewRootCommandWithIO()
  -> App.Load()
  -> Cobra command handler
  -> domain package(s)
```

`internal/cli` assembles commands, parses flags, invokes services, and renders output. Keep policy out of command handlers; it belongs in independently testable domain packages:

- `config` owns defaults, TOML overlays, validation, and XDG paths.
- `gitx` is the Git porcelain boundary and canonicalizes repository identity through the shared Git common directory.
- `submodule` owns versioned workspace-member intent and reversible child-clone disposal mechanisms. `gitx` supplies the local gitlink graph; `taskflow` owns recursive lifecycle policy and fresh remote-proof ordering. Gitlink checkouts are legitimate submodules, not nested managed linked worktrees.
- `task` persists only human intent Git cannot derive: task mode/state, owner, next action, and runtime hints. Lifecycle callers use exact-record revisions and locked compare-and-update/delete transactions rather than treating a previously read task as current.
- `wt` owns managed linked-worktree creation, placement, provisioning plans, and safe removal. Runtimes never create or manage Git worktrees; they surface checkout or experiment paths selected and validated by the calling `dev` flow, including managed, external, or adopted worktrees and non-Git Try directories.
- `runtime` abstracts Herdr, tmux, Zellij, and the no-multiplexer backend. Handles are backend-qualified hints and must be checked against live checkout coverage before reuse.
- `taskflow` is the UI-agnostic lifecycle authority: it separates recorded intent, typed live observations, immutable guarded plans, approvals, and partial result ledgers. Apply locks and reloads task/Git/worktree/runtime/artifact/remote identity, then rejects stale authority before mutation.
- `repo` discovers and deduplicates repositories; `inventory` joins repositories, Git state, tasks, all registered worktrees, and live runtime data. CLI listings and UI projections consume this joined view.
- `agentinterop` owns explicit MCP/skill/instruction transfer plans, guarded apply, stanza/link ownership, private recovery, and optional recipes. Native agent files and skills locks remain authoritative; only explicit preparation/check/launch paths may execute a provider or MCP server. Recovery belongs outside Git, credentials remain runtime references, and native Windows writes fail closed pending verified ACL/identity support.
- `triage` owns read-only cross-repository findings, clone-bound local intent, ignored-directory policy and reviewed batch ledgers; `triagetui` is its independent UI. Synchronization uses taskflow plans, and protected cleanup adds guards inside the existing repository lock and immediately before removal. Local scans never reconcile Try catalog entries.
- `flowtui` is an independent Bubble Tea model for the preview `dev flow` repository state-machine UI. It receives repository reads and taskflow Plan/Apply callbacks; do not embed it in or add a mode to the dashboard's `tui` model.
- `catalog` stores stable repository/Try identity and personal metadata. `experiment` owns Try creation, archive/restore, and graduation, including intent records and rollback/reconciliation around moves.
- `note` stores multiple repository thoughts as durable Markdown keyed by catalog ID and maintains a rebuildable SQLite FTS index. It is distinct from task context and the catalog's single metadata summary.
- `tui` owns Bubble Tea state/rendering only. `internal/cli/tui.go` injects callbacks to the same services used by non-interactive commands.
- `stats` is durable SQLite data; `diskusage`, note FTS, and forge/gitignore data are regenerable caches. Do not treat stats as cache.
- `agenthistory` owns explicit transcript/file retention policy, immutable source-bound archive copies, Git lookup/sync and isolated history migration. Archive bindings/recovery stay in private state, ordinary status never contacts remotes, and source writers/index bytes remain untouched by archiving. `artifact` keeps old commit handoffs and adds externally verified archive receipts; taskflow includes ignored capture readiness in its guarded authority.
- `hygiene` owns configurable secret/privacy policy, index/worktree/frozen-history scans, private identity rules and signed replacement plans. Raw findings/recovery stay outside Git; hook setup preserves foreign hooks. Large text transactions explicitly opt into configedit’s Windows backend; existing configuration flows retain their platform contracts.
- `feedback` owns durable private reports, sanitized public drafts, revision-bound issue/comment publication receipts and exact repair plans. CLI adapts its repair backend to the shared start flow; agent launch is explicit and prompt context never becomes a public issue body.
- `snippet` owns small-file share identity, account/project scope, bounded metadata/content search and frozen publication inputs. `forge` supplies GitHub/GitLab transports; CLI and REMOTE snippets share the service. Publication preserves confirmed/unknown outcomes, never retries unknown writes, and never gives snippets repository/task ownership.
- `forge` wraps optional `gh`, `glab`, and Azure CLI integrations and must degrade to local Git behavior when they are unavailable.
- `prflow` owns explicit PR/MR navigation and action authority: exact provider/head plans, task-free checkout or independent Try acquisition, private single-attempt merge receipts, and staged base synchronization through taskflow. REMOTE request pages/details are user-triggered; cached checks never authorize merge or cleanup. Unknown writes are not retried, queue/auto-merge stays native, provisioning is explicit and guarded, and gh-dash is a separate native terminal handoff.
- `sshhost` owns bounded static discovery of the active user OpenSSH Include closure, canonical files under `~/.ssh/dev.d`, public-key selection/generation/bootstrap, fresh authentication proofs, and the explicit handoff into dev fleet. OpenSSH and plain `ssh -G` remain semantic authority; ordinary setup/remove never rewrite foreign connection definitions, copy private keys, weaken host-key policy, or treat every alias as a fleet member. Explicit format/organize may transform selected user-owned configuration with private guarded recovery; Include restores its caller scope after each file. Named agent providers (Bitwarden, 1Password, Secretive, custom sockets) are located by stat only and never executed; selecting a named-agent key publishes only its public line and writes a v2 fragment (`IdentityAgent`, `SecurityKeyProvider`), which older binaries treat as not dev-owned, while v1 files stay byte-identical. Explicit FIDO generation binds the reviewed native tools/provider, keeps capability observations stat-only, and reports hardware created/unknown effects independently of local publication; only verified SK recovery pairs may be retained. Never use resident-key download or provider loading as a passive probe, and keep automatic Secure Enclave creation blocked until exact native identity mapping is verified.
- `sshflow` owns the explicit SSH/fleet/Herdr machine inventory and Plan/Apply orchestration; `herdrremote` calls the native machine CLI without writing its catalog. `configedit` owns source-bound local file transactions and private recovery outside Git, with owner leases and macOS/Linux metadata checks.
- `machineregistry` owns controller-local canonical machine UUIDs, scoped provider bindings, explicit unlink suppression and merge redirects in durable private SQLite. These UUIDs never replace the remote `fleet.machine_id` trust pin. `sshdiscovery` owns optional explicit Tailscale status and bounded on-link LAN observations; discovery caches are disposable and never create machine identities or prove authentication. `sshflow` joins these sources while retaining every distinct SSH connection profile; the dashboard SSH view is an adapter to the same services.
- `sshactivity` owns private durable per-profile usage and test observations. Usage records actual local dev-mediated SSH process starts; network/full tests never update usage. Observations retain source fingerprints and cannot authorize mutations or imply present connectivity.
- `tuiissue` owns typed problem guidance and reviewed native dependency installation recipes. UI actions use finite IDs and exact guarded service callbacks, never executable error text.
- `selfupdate` selects exact release platform assets and stages native Go source builds when an asset is absent, preferring the checksummed compact source archive over legacy Go module source. CLI owns confirmation and executable replacement; download/checksum failures never authorize a source fallback, and failed builds retain the installed binary.
- `platformfs` owns the native Android Termux home anchor, inherited app-data SELinux/encryption metadata recognition and no-replace publication. It also recognizes macOS kernel-managed provenance: observe it for same-file stale detection, but never restore or require it on a replacement. Verify the exact system/app prefix and all user-controlled descendants; never trust arbitrary UID-1000 directories, relabel files, chmod Android system paths or substitute an overwriting rename.
- `sshremote` owns strict bounded v1 SSH capability/inventory/resolve/key/connect protocols and private disposable source/route caches. Only explicit capability may initialize remote dev identity. Static inventory never evaluates SSH or agents; source profiles are scoped by observed UUID, user, root and alias. Local imports preserve native controller trust/authentication context, while remote connect reselects remote-local keys and never retries a started session.
- `sshcredential` owns per-context operation secrets, guarded ask/never metadata and exact provider references. System stores and explicitly selected Bitwarden contain saved passwords; the TOML ledger never does. Source-bound authentication evidence authorizes an optional save prompt, not arbitrary askpass, MFA or host-key text. Unknown provider writes stay unknown and are not retried automatically.
- `sshvault` owns explicit new vault-key creation, service-bound single-attempt plans, exact public receipts, and native account/profile execution context. It never imports existing private keys or writes new private material to files. Experimental Bitwarden memory creation and delegation to a native profile need separate approvals; freeze the actual environment/cwd and revalidate session/profile/tool identity without exposing session values or hashes. A session or base URL is not endpoint identity: native-context consistency and endpoint-unverified status remain separate from creation and agent visibility. Native no-interaction must prevent private JSON stdin from becoming a credential response; ambiguous writes retain receipts and never auto-retry/delete. Live vault/hardware checks remain separately consented.

- `fleetnav` owns contextual host/repository navigation ordering, explicit Herdr profile/session selection and partial results. Repository checks precede profile changes; preparation uses a distinct versioned helper and session-scoped runtime with no focus or attach. Inside Herdr, navigation reports a native sidebar target; outside it attaches to the explicit session. Failures never implicitly switch to SSH.
- `fleet` merges the user-authored primary `remotes.toml` with strict dev-owned `remotes.d/ssh-<alias>.toml` registrations. Remote `dev` state remains host-local. `remote_os` selects target semantics: POSIX uses the shell launcher, while Windows uses an encoded PowerShell launcher that accepts only hidden fleet helpers, preserves sync stdin, and never applies controller path rules to remote paths.

The principal task start flow spans `internal/cli/start.go`, `start_flow.go`, `gitx`/`wt`, `runtime`, and `task`: resolve the canonical repository and explicit base, create or select the checkout, provision/open it, then persist and annotate the task. Task-backed park/resume/completion/retirement and exact unmanaged Adopt/Remove policy belong in `taskflow`; CLI commands, the dashboard, `sweep`, and `flowtui` are adapters. Preserve report-before-apply and no-data-loss ordering, including the isolated compatibility paths that have not migrated to taskflow.

State is split intentionally:

- Git remotes/branches are durable code truth.
- Worktrees are disposable local checkouts.
- Runtime sessions are per-host and re-derivable.
- Task TOML and catalog assets hold only intent/identity that Git cannot answer.
- Repository quick-note Markdown is durable sidecar data; `notes.db` is only its disposable search index.
- `stats.db` is durable observation data; `$XDG_CACHE_HOME/dev/*` is disposable.
- SSH source/route caches are disposable; remote dev UUIDs, local canonical machine UUIDs and fleet trust pins are separate identities. Credential policy/reference TOML is durable intent; its provider-owned secret is not a cache. Removing a reference does not erase a vault item or revoke a remote password.
- The user's OpenSSH configuration is durable connection truth. Ordinary setup/remove own only the exact top-level `Include ~/.ssh/dev.d/*.conf` and structurally valid fragments in `~/.ssh/dev.d`; key bootstrap sends public material only and has no private-key transfer or remote-key revocation lifecycle.
- Fleet intent is the merged primary `remotes.toml` plus generated sibling `remotes.d` fragments. A generated fragment exists only after explicit `dev ssh setup --fleet` / `--to fleet|both` or `dev ssh manage --action register --to fleet|both`, and a fresh ordinary alias login; controller caches and each remote machine's paths/tasks/runtime remain re-derivable or host-local.
- `paths.state_dir/machines/registry.db` is durable controller-local identity and binding intent; `$XDG_CACHE_HOME/dev/ssh-discovery/` contains disposable dated Tailscale/LAN observations. Plain `dev ssh list` stays static; `--tailscale` explicitly queries the optional local CLI and `--lan` reads cached observations. Neither list nor dashboard refresh scans the LAN. The active SSH dashboard may refresh local Tailscale status when `[tui.ssh].background_refresh` is enabled; native discovery returns typed observations independently of cache writes. Candidate setup preserves source/scope provenance and per-stage retained effects.

## Behavioral contracts

- Task modes are `worktree`, `branch`, and `direct`; lifecycle states are `hot`, `warm`, `cold`, and `done`. READY/REVIEW/MERGED/RETIRED are action readiness or result milestones, never extra persisted states.
- Persisted intent, observed facts, and guarded action plans are separate layers. Unknown, failed, skipped, loading, or stale observations never become a false clean/closed fact.
- Use an explicit base for branch/worktree creation. Do not infer a safe base from whichever branch happens to be checked out.
- Never nest a managed worktree inside a repository. Removing a worktree does not remove its branch, and dirty removal stays opt-in.
- Cold parking requires committed, pushed, reconstructible work before runtime/worktree cleanup.
- Submodule initialization uses committed gitlinks, never implicitly advances to `main`. Whole child-clone disposal requires explicit recursive approval and fresh recovery proof for its private refs/objects; outer and shared canonical repositories are retained. Local graph refresh never performs remote proof. Child task/runtime/artifact claims block parent disposal.
- A taskflow Plan is bound to the exact task revision and repository/worktree/ref/runtime/artifact identities shown at Plan time. Apply must lock, reload, and revalidate those identities; a changed revision or authority produces a stale-plan result with no new effect.
- Managed rows receive only legal mode/state lifecycle actions. An unmanaged linked checkout may be adopted by metadata-only task creation or removed only when exact, clean, unclaimed, non-harness, and branch-preserving; canonical, harness-owned, ambiguous/conflicting, locked, prunable, or incompletely observed rows fail closed for destructive actions.
- Local repository refresh must not contact remotes. Fetching refs and querying a forge are explicit network actions, and review evidence is run-local manual evidence limited to portable existence/state/draft/URL/provider/time fields; never infer review decisions or checks.
- Reconciliation flows such as `sweep`, command-level `adopt`, and bootstrap organization plans report before applying changes. Direct actions such as `wt rm`, `tries archive`, and `cache clear` mutate immediately after their own safety checks; do not treat them as previews. `dev flow` is plan-first regardless of the adapted command's normal CLI interaction.
- Raw Git and configured external tools remain outside dev-mediated locks, revalidation, and safety guarantees. Existing expert CLI flags remain compatibility surface even when the preview flow deliberately omits them.
- A recognized agent in a canonical checkout occupies it regardless of whether its status is working, idle, done, or unknown. Shared-writer overrides require coordinated disjoint ownership.
- A parallel launch target is only the exact root pane returned for a newly created first-class Herdr worktree; reused/fallback/unverified surfaces fail closed.
- `dev ls --json` is an external automation contract. Add fields rather than renaming/removing existing fields; apply the same compatibility care to other documented structured output, including `dev hygiene report --json` (`hygiene_summary` schema 1). Stored summaries are historical observations, not proof of current source bytes.
- Quick notes attach to the canonical repository through catalog identity. Markdown is durable, note deletion requires confirmation, and clearing/rebuilding note FTS must never delete source files.
- Explicit SSH format/organize and fleet profile rename/remove are plan-first exceptions for user-selected files; retain comments, Include order, original metadata and private recovery. Never activate dormant files with a new broad Include. Herdr machine add may prepare/start a remote server; leave native approvals native, and remove/disable never stops remote sessions.
- SSH initialization is report-before-apply; managed host changes are confined to canonical dev-owned fragments. Full bootstrap requires an explicit existing key or explicit generation, registers fleet only when explicitly selected, and reports interrupted remote installation as unknown rather than pretending to roll it back.
- SSH wizard permission preflight may separately review and apply metadata-only tightening on exact current-user-owned canonical/selected paths. It never recursively chmods, changes ownership, guesses ACLs, or widens permissions; completed repairs survive later cancellation. Listing and dry-run never repair permissions. Local key listing evaluates OpenSSH only behind explicit `--alias`; selected key material remains service-bound and is revalidated before configuration changes and bootstrap.
- `dev ssh key doctor` exposes the same permission Plan/Apply with bounded metadata-only key discovery; `--key` restricts the reviewed scope, and `--fix` requires a complete safe plan plus confirmation. Default doctor never mutates, reads private contents, or queries agents/remotes. Batch repairs revalidate the whole reviewed union and retain successful tightening on partial failure.
- Source-aware SSH setup can use `--auth existing` without installing a key, and registers only explicitly selected `--to fleet|herdr|both` destinations. Tailscale SSH advertisement is advisory; its port-22 endpoint is not an authorized_keys bootstrap target. Preserve the key-authentication guard and never treat Tailscale policy login as proof that a selected public key worked. Names, ports and cached observations never authorize machine merges; binding/source changes invalidate reviewed plans.
- Fleet-source SSH discovery selects explicit hosts without recursive fleet traversal. Local ProxyJump imports never copy remote identity/agent/trust paths; cached route data cannot authorize apply. `connect --on` is one interactive fixed-helper session with no agent forwarding or arbitrary command payload. Normal SSH errors retain child exit status.
- Controller password brokerage uses a private per-operation Unix socket or protected Windows pipe, never password argv/environment/files. Exact host/user/port/route contexts gate replies and save evidence. Remote source-to-target credentials remain outside this feature; native key/passphrase interaction is separate.
- Filesystem transitions must retain path traversal/symlink, same-filesystem, source revalidation, and rollback/reconciliation checks.

## Versioning and changelog

The current published baseline is `v0.3.10` (2026-12-04). The CLI version authority is an immutable `vMAJOR.MINOR.PATCH` Git tag:

- `Makefile` derives development builds with `git describe --tags --match 'v[0-9]*' --always --dirty` and injects `internal/cli.Version` through `-ldflags`. The `--match` filter is load-bearing: any other tag in the repository (a `backup/` or `rescue/` marker, say) must never become `--version`.
- `go install ...@version` recovers the module version from Go build information.
- `pyproject.toml` version `0.0.0` belongs only to the MkDocs environment and is not the CLI version.

Every user-visible feature must be added to `[Unreleased]` in `CHANGELOG.md` as part of the feature change. Do not publish or describe a feature build under an older release's version; a release containing new compatible behavior must receive a newer version. Decide from public compatibility impact rather than blindly from the commit type.

**When to release.** A tag is not an occasional ceremony; it is how a downstream binary learns it is stale. `go install ...@latest` resolves to the newest tag, so anything merged but untagged is invisible outside this repository.

- A landed branch that stands alone is released immediately: bump the patch during `0.x` (`v0.1.x`) and tag it as the last step of landing.
- A landed branch belonging to an announced milestone accumulates in `[Unreleased]`; the milestone closes with a minor bump (`v0.2.0`).
- Never let `[Unreleased]` grow past one milestone's worth of work. `v0.1.0` to `v0.1.11` were tagged retroactively on 2026-08-29 precisely because 38 commits accumulated with no release.

**What downstream gets.** Every release from `v0.2.0` forward publishes platform binaries and `SHA256SUMS` alongside the GitHub release, and `dev doctor` reports the running version so a user can compare without leaving the terminal. A release that ships neither leaves `dev --version` as the only signal, which is what the freshness work exists to fix.

For a release:

1. Move the relevant `[Unreleased]` entries into `## [x.y.z] - YYYY-MM-DD` and update comparison links.
2. Update version-pinned install examples when the documented recommended release changes.
3. Push `main` first. `release.yml` asserts the tagged commit is an ancestor of `origin/main`, so a tag pushed ahead of its branch fails validation.
4. Tag the exact commit on `main` as `vMAJOR.MINOR.PATCH`; never move or reuse a published tag. Never push `backup/*` or `rescue/*` tags — a tag reachable from a commit that predates the `--match` filter breaks the workflow's `./dev --version` assertion.
5. Let `.github/workflows/release.yml` run CI, verify `./dev --version`, build the platform matrix, create the GitHub release, and update Scoop. The `daviddwlee84/homebrew-tap` repository is the single Homebrew formula writer: its hourly/manual sync validates the published assets and installs/tests the formula before committing. This repository does not need a Homebrew tap-writing token.

To retry Homebrew synchronization, run `gh workflow run sync.yml --repo daviddwlee84/homebrew-tap -f tool=dev-cli`. This uses the tap repository’s own token and does not create or move an application tag. Stable formulas install release binaries; `brew install --HEAD daviddwlee84/tap/dev-cli` retains the source-build path.

Stable release tags only are accepted by the current workflow; prerelease tags are not supported.

## Keep implementation, skill, and docs aligned

`internal/skill/dev-cli/` is shipped product surface, not incidental prose: `internal/skill/skill.go` embeds the entire tree in the binary. A code change is incomplete when the bundled skill or public documentation still describes old behavior.

| Change | Required synchronization |
|---|---|
| Cobra command name, `Use`, `Short`, flag, or global option | Run `make skill-sync`, inspect `internal/skill/dev-cli/references/commands.md`, then run `make skill-check`. Never edit the generated block by hand. |
| Task modes/states/defaults or lifecycle preconditions | Update `SKILL.md`, `references/task-lifecycle.md`, README, embedded help, relevant English and zh-TW workflow/mental-model/compatibility pages, and transition tests. |
| Worktree placement, provisioning, include rules, strategies, or safety checks | Update `references/worktree-ownership.md`, README/public worktree docs, config examples, and focused `wt` tests. |
| Runtime protocol, fallback order, activation, agent collision, exact-pane launch, or cleanup behavior | Update `references/runtime-herdr.md`, `references/parallel-agents.md`, compatibility docs, and runtime/lifecycle tests. Keep the boundary clear: `dev start` prepares a checkout/runtime surface; it does not launch an agent. |
| Bootstrap scan/layout/index/move behavior | Update `references/bootstrap.md`, public bootstrap docs, and bootstrap tests. |
| Config fields/defaults or structured output | Update generated command help where applicable, authored reference pages and both locales, examples, and compatibility tests. |
| Quick-note storage, identity, search, structured output, or TUI behavior | Update README, embedded help, `SKILL.md`, `references/notes.md`, and paired English/zh-TW mental-model, workflow, TUI, commands/config, compatibility, and freshness pages. |
| Any user-visible feature or fix | Update `CHANGELOG.md`; update README/help/MkDocs/skill wherever they make the affected claim. |

`make skill-check` proves only that generated command syntax matches the Cobra tree. It cannot detect drift in lifecycle semantics, JSON schemas, safety claims, examples, README, embedded help, or authored skill references; review those manually. Because the skill is compiled with `go:embed`, rebuild after any skill edit before testing the bundled output.

English and zh-TW MkDocs pages are maintained as a pair. Run the strict documentation checks above after changing either locale, navigation, snippets, or freshness metadata.

## Hygiene and skill batch operations

`internal/hygiene` owns per-repository setup plans and batch ledgers. REPOS and
`hygiene manage` are adapters; JSON batch management previews only. Keep legacy
artifact finalizers until their independent lifecycle is replaced. Cached machine
privacy imports use only bounded local cache readers and revalidate their source.
`internal/agentskill` owns selected-removal policy: exact native names/agent scopes
or bundled manifests, source/ownership/dependency proof and postconditions under
the provider lease. The complete native Windows suite and dedicated native gates
are required. Keep unsupported mutation boundaries explicit and test their native
rejections; do not restore continue-on-error or skip supported behavior to hide
portability failures. Historical advisory step conclusions were not proof of a
passing suite.

Windows CI discovers every Go package and shards the large CLI/taskflow root
tests, examples and fuzz seeds across eight native runners. The required audit
rejects incomplete coverage and failed or timed-out invocations. Keep discovery,
execution and audit tied to the same commit and toolchain; preserve logs for
each invocation. Linux/macOS retain the monolithic race suite. After changing
the runner, run `python3 -m unittest discover -s scripts -p test_windows_shards.py`.

## Agent history policy

`dev help ai-artifacts` separates source retention, archive location, protection
and distribution. New configuration is opt-in. Sources are SpecStory Markdown or
explicit files; provider IDs name the originating agent. Do not infer writer exit
from byte stability or close agents to finalize evidence. Archive mode verifies
ignored bytes before cleanup; existing tracked intents retain their original lane.
`git-filter-repo` only operates on new verified copies. Ordinary migration never
rewrites source refs or published tags, and raw backups are not secret audits.

`artifact` owns native intent revisions, exact transcript selection and writer
Guard/CAS checks. Product-first remains the default (committed products, empty
index). Explicit co-commit binds a feature-only index to a separately installed
canonical v2 helper and authentic wrapper launched without `--allow-commit`.
Native code never launches/closes the agent or invents queue acknowledgement,
SessionEnd or export evidence. Queue success, including queued-but-not-bound,
requires reporting finalization queued and exiting without more repository work.
External finalization uses canonical prepare-only, fresh native guards and exact
helper revision before one commit-capable call; uncertain outcomes reconcile
only. Commit proof includes parent, tree, full normalized message and unique
request identity, not trailers alone. Status/readiness keep native intent and
helper observations separate and never mutate or reconcile. Helper/tool identity
drift, unsupported versions and native Windows fail closed; no automatic install
or v1-journal upgrade. Per-finding noncredential review releases only the exact
sanitized run's rotation gate, never restores secrets or bypasses hooks; actual
credentials still require rotation and unknown findings remain blocked.

## Distribution verification

Run `python3 -m unittest discover -s scripts -p test_distribution.py` and, after
committing packaging edits, `python3 scripts/check-distribution.py --version v0.3.10`.
The latter validates independent source and Go module payloads, including their
embedded resources. Evidence-only nested `go.mod` files intentionally remove
those directories from the parent module ZIP; do not run module tidy in them.
