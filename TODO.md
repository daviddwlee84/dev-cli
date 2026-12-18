# TODO

Priority `P1` (next) … `P4` (someday), or `P?` (needs evaluation); effort `S` / `M` / `L`.

## Active

### P2 · M — Explicit integration bases for remote refresh
Retirement now supports a reviewed `--base` independent of the task's creation
base. `taskflow.RefreshRemote` still expects branch-shaped bases and must not
silently reinterpret a recorded fork-point OID as an integration branch. Extend
its own explicit target/proof model and tests before reusing retirement's base
resolver; preserve fresh remote evidence and stale-plan rejection.

### P? · M — Remote sudo credentials for fleet and managed setup
dev stores SSH login passwords but not remote sudo passwords, so unattended
chezmoi apply / lazyclash system setup needs a temporary NOPASSWD drop-in or
repeated terminal prompts. Evaluate a `dev ssh sudo` context reusing the
keychain/Bitwarden providers with stdin/askpass delivery only.
See [remote sudo credentials](backlog/remote-sudo-credentials.md).

### P? · M — Herdr navigation scoped to the calling client
Evaluate a public Herdr API that identifies the invoking client and selects an
exact machine/session/workspace without moving other clients. Fleet currently
prepares workspaces without focus and asks the user to select the native sidebar
target. Do not substitute session-wide focus or nested clients.
See [Herdr client navigation research](backlog/herdr-client-navigation.md).

### P? · M — Evaluate unified local and remote repository browsing
Evaluate whether REPOS and FLEET should share a browsing model without losing
the richer local workflow, fast startup, explicit host identity or independent
remote loading. FLEET currently hides local by default and offers a session-only
toggle; this is not a commitment to merge the views.
See [REPOS/FLEET unification research](backlog/repos-fleet-unification.md).

### P3 · L — SSH key provider and password migration helpers
Evaluate explicit SSH private-key import to Bitwarden, separate YubiKey FIDO2
generation from PIV/OpenPGP import, and guide Apple Passwords migration through
native CSV or supported credential exchange. Keep these workflows separate from
ordinary SSH setup, successful-login password storage and passive discovery.
See [SSH key provider research](backlog/ssh-key-provider-helpers.md).

### P3 · L — Dashboard-native task lifecycle forms
Keep complete taskflow preview/input/approval/result forms in the inventory
Dashboard. The current implementation suspends into shared CLI workflows.
See [deferred lifecycle UI alternatives](backlog/dashboard-lifecycle-ui.md).

### P3 · M — Dashboard handoff into focused dev flow
Open independent `dev flow` at an exact selected task/worktree, including task-only
records, and return cleanly to the dashboard. Keep both Bubble Tea models separate.
See [deferred lifecycle UI alternatives](backlog/dashboard-lifecycle-ui.md).

### P3 · L — Native Windows agent-transfer privacy and recovery
The POSIX interoperability implementation is complete. Before enabling Windows
transfer writes, add protected-DACL creation/cloning, persistent handle-based
file identity, and interrupted-publication recovery tests. Do not substitute
Unix permission bits, automatic junctions/copies, or elevation for those proofs.
See [interoperability plan](backlog/agent-config-interop-plan.md).

### P? · M — Multi-remote topology and mirror recovery targets
Evaluate explicit fetch/push roles, mirror synchronization and recovery-target
selection for repositories with multiple remotes. Existing remote inventory is
not a mirror or verified backup policy. Preserve the independent P1 backup and
local-eviction work; no automated deletion or mirror writes are included.
See [multi-remote and mirror research](backlog/multi-remote-mirror-recovery.md).

### P1 · L — Verified backup receipts and safe local eviction
`dev triage` now supplies local recovery inventory and guarded synchronization/linked-checkout batches; whole-clone eviction remains pending.
`dev repo duplicates --catalog FILE` identifies independent copies of catalog
children. Optional `--check-remote PATH` compares advertised refs only; neither
its result nor its usage estimates constitute a backup receipt.

Explicit Try disposal now offers system Trash and separately approved permanent
data loss. Verified backup-based reclamation is still pending. Before adding
`dev reclaim` or calling removal recoverable from a remote, build a fresh preflight that checks
all local heads/tags/notes/stash against actual remote refs, plus dirty,
untracked, ignored, LFS, submodule/nested-repo, live-runtime, task, cwd and
linked-worktree state. `no remote` or any local-only ref must block safe
removal; multiple remotes/upstreams require an explicit recovery target.

Add an explicit `backup --push` receipt, report-only `reclaim`, typed/batch
confirmation, separately named data-loss acknowledgements (never a generic
`--force`), linked-worktree removal that preserves branch/common-dir, and
remote/shared-Git restore. Non-Git experiments need a real archive/export
format before they can be called recoverable. Do not infer safety merely from
"origin exists" or the current branch being synced.

### P2 · L — Versioned orthogonal task integration phases
The backward-compatible retirement MVP derives READY/MERGED/RETIRED while
persisting the existing hot/warm/cold/done state. A future task schema should
separate execution disposition from integration phase, adopt strict versioned
decoding plus cross-process update locks, and explicitly migrate ambiguous
legacy done records. Old binaries currently ignore and later erase unknown TOML
fields, so this requires a deliberate minimum-version/downgrade policy.

### P3 · M — Persist PR/MR identity and squash proof
Read-only forge pull-request inventory now exists: `forge.PRLister`, the gh and
glab adapters, and `dev pr list`, which reports open/draft/merged state, head
branch, review decision and check rollup, and joins a request to its local
worktree.

What remains is the part that would let cleanup act on it: persisting PR/MR
identity on the task, reporting the merge commit and method, and designing the
attestation that would make a forge-reported squash trustworthy. Until then
`done --merged` proves ordinary ancestry, squash completion requires explicit
operator attestation, and `dev sweep` deliberately does not consult `dev pr`;
never infer a squash solely because the source branch disappeared.

### P2 · M — Forge-derived retirement suggestions (`dev sweep --merged-prs`)
Let `dev sweep` propose retiring a worktree whose request the forge reports as
merged. Blocked on the squash attestation above: a squashed merge leaves no
local ancestor, so the forge's answer alone cannot prove the work is
recoverable. Report-before-apply and the existing blocker inspection must still
gate every suggestion.

### P3 · S — Azure DevOps pull-request inventory
The `az` adapter declines `PRLister` by omission, so `dev pr` reports Azure
targets as unsupported rather than failing. Implement it over
`az repos pr list --status active` against the configured organization/project
targets, mapping to the same `forge.PullRequest` shape.

### P3 · S — GitLab pipeline status in `dev pr`
GitLab rows carry no `checks` value: `head_pipeline` is returned only by the
single-MR endpoint, and a per-request fan-out is not worth it for a list view.
Revisit if GitLab exposes pipeline status on the list endpoint, or if a bounded
fan-out proves cheap enough.

### P2 · S — Date-range filtering for `dev pr`
An inbox accumulates aged requests, and the queue is only useful if the old
ones can be separated from the live ones. `forge.PullRequest` already carries
`CreatedAt`/`UpdatedAt`, rows already sort by `UpdatedAt` and the table already
renders an updated column, so the filter itself is client-side work.

Reuse `dev journal`'s `--since` / `--until` vocabulary (`today`, `yesterday`,
`7d`, `4w`, `3mo`, `1y`, `YYYY-MM-DD`) rather than inventing a second date
syntax, decide explicitly whether a bare range means created or last-updated,
and keep the complement (show only what has gone quiet) reachable — that is the
view that finds a year-old request. The generic `dev prompt … pr-triage`
recipe should inherit the same filters, so unattended triage does not silently
receive an unbounded inbox.

Push the range to the provider where each surface supports it, and record the
asymmetry rather than pretending it away: `gh search prs` and `gh pr list
--search` take `created:`/`updated:` qualifiers, while `glab mr list` offers
`--created-after` / `--created-before` only. Client-side filtering stays the
floor for any surface that cannot narrow server-side.

### P3 · M — Optional fresh runtime surface for interactive prompt handoff
`dev prompt open` deliberately runs in the foreground of the current terminal;
it does not create, focus or reuse a Herdr/tmux/Zellij pane. A future explicit
launcher may create a separate fresh surface, but only with a verified target
checkout, clear focus/close ownership, and fail-closed behavior for reused or
ambiguous surfaces. Keep it separate from the exact newly-created Herdr root-pane
contract of `dev start --run`, and do not make it an implicit side effect of
`prompt open`.

### P3 · S — Keep the runtime contract suite off live machine state
`TestBackendContract` iterates `runtime.All()` and probes any backend whose
binary exists, so `make test` reads whatever sessions the developer's machine
happens to hold. A seven-month-old exited Zellij session failed the suite with
no code change involved. That found a real bug, but by accident, and the same
mechanism can fail a clean tree for reasons no reviewer can reproduce.

Split the two jobs the suite currently mixes: keep the contract assertions
hermetic against the scripted `runCommand` fakes each adapter already supports,
and move real-binary probing behind an explicit opt-in (an env guard or
`scripts/e2e.sh`) so CI and `make test` never depend on host state. Zellij,
tmux and Herdr are product backends, not test scaffolding, so the answer is to
fence the live probe, not to drop it.

### P2 · M — Incremental local repo snapshot
The TUI now renders immediately and probes repositories in the background with
bounded concurrency, reducing perceived startup latency. A 56-repo refresh
still takes roughly three seconds because status + latest commit remain live Git
queries. If inventories grow into the hundreds, persist a short-lived snapshot
and stream changed rows into the model; keep `r` as the explicit live refresh.

### P3 · M — Optional repo-local task backend adapters (td / beads)
Keep repo-local task stores optional. Feedback on 2026-10-29: dev tasks are
rarely used and td/Sidecar is rarely opened. First document a lightweight
human/agent workflow for personal work across devboxes, separating suggestions
from accepted work and durable work items from agent sessions. Then try native
UI entry points and explicit recipes; propose the smallest dev capability only
for observed friction:

- td: <https://sidecar.haplab.com/docs/td>
- beads: <https://github.com/gastownhall/beads>

No new backend or task deprecation is selected. If trials justify an adapter,
report the selected backend, delegate through its CLI, and avoid copying its
work-item data into dev's notes/tasks. Evaluate lifecycle, multi-agent locking,
git noise, cross-machine sync, archival and uninstall behavior. Keep the formal
Herdr/Sidecar worktree trial pending; usage feedback does not establish that
either route passed it.
→ [human–agent work-item model](docs/notes/human-agent-work-items.md)
→ [research and trial criteria](backlog/project-navigation-and-task-trial.md)

### P3 · M — Extend picker beyond repository entry points
The first slice covers cached remote selection for `repo clone`, fast local
repository selection for the outside-checkout `start` wizard, and Television/fzf composition for
remote repositories. Adopt the shared selector elsewhere only when it improves
over shell completion:

- add a Television channel over `dev ls --json` for task navigation;
- consider `tries *`, `graduate`, note show/edit/delete, fleet host/open,
  artifact discard, and skill update;
- open a picker for structured repo/experiment/catalog ambiguity errors;
- add branch/base selection only after one canonical `gitx` branch enumerator;
- consider larger enum sets currently served by `prompter.choice`.

Do not automatically add a picker to lifecycle commands such as `dev done`:
they already expose task completion, and their safety wizard should remain
explicit and deliberate.

### P3 · S — `dev stats` per-repo heatmap
`--repo X` currently filters the totals and the combined grid. A dedicated
per-repo grid, several stacked, would answer "which project did I move to in
March" better than the aggregate does.

### P4 · M — Raycast extension
`dev ls` and `dev resume` from the launcher. Wants the JSON contract and a
stable binary path; nothing else new.

## Deliberately not doing

### Installing dependencies
`dev doctor` reports what is missing and what degrades; it will not install
anything. This is the one place where being glue matters most: git, herdr,
tmux, gh, glab, lazygit and yazi are all installed by a package manager the
user already has opinions about (brew, apt, mise, nix, chezmoi), and a tool
that shells out to one of them is guessing. `doctor` naming the missing binary
is enough — the user knows how they install things on that machine.

Reconsider only if `doctor` grows a case where the *right* command is
unambiguous and the user has asked for it.

### A second git database
Anything derivable from git is derived live, every run. Durable stores hold
human intent and identity: task state/owner/next action, asset tags/notes,
experiment lifecycle and per-host location. Recovery receipts may record one
past verification, but apply must verify again. Live branches, remotes,
ahead/behind, dirty state and sizes remain derived/cache-only; a durable tool
that disagrees with git about git is worse than no tool.

### Syncing runtime state between machines
Each host runs its own multiplexer. What crosses machines is branches, through
the remote, plus the task registry if `state_dir` is a git repo. Syncing
sessions would mean reconciling two live terminal states, which is a much
harder problem than the one this tool has.

### Owning the worktree path on machines with herdr
`herdr worktree create` would be less code, but the path policy has to hold
where herdr is not installed. dev creates the checkout with git and asks herdr
only to open it. See `internal/skill/dev-cli/references/worktree-ownership.md`.

## Done

- Layered SSH connection diagnostics (v0.2.26): explicit bounded configuration,
  native macOS/Linux/Windows route, TCP/banner and fresh strict SSH stages,
  optional evidenced QoS comparison and a public evidence projection.
  See [research](backlog/ssh-connection-diagnostics.md).
- User feedback and isolated repair (v0.2.27): durable local drafts, reviewed
  optional GitHub issue/comment publication with unknown-outcome reconciliation,
  guarded repair worktrees/tasks and explicit agent handoff.
  See [research](backlog/user-feedback-and-contribution-workflow.md).

- Agent configuration interoperability: guarded five-format MCP transfers,
  per-stanza ownership/undo, deferred env launchers, explicit initialization
  probes, verified skills preparation and lock-only restore, project/user moves,
  instruction symlink/import sharing, and optional recipes. Native Windows
  mutation and secret-manager/hardware backends remain explicitly separate work.
  See [implementation and validation](backlog/agent-config-interop-plan.md).

- Verified Claude Workflow ephemeral cleanup: bounded private-metadata parsing,
  strict no-result/resume fail-closed liveness, schema-v1 report, complete
  Git/task/artifact/runtime/caller gates, per-item TTY confirmation, locked
  fingerprint revalidation, non-force worktree removal, and explicit-base safe
  branch `-d` with branch retention as the default. Claude 2.1.259 claims remain
  report-only because upstream exposes no non-replayable Git registration
  identity; path/name/GitDir reuse is never accepted as a substitute.
- Repository quick notes: multiple timestamped sidecar Markdown files keyed by
  catalog ID, rebuildable SQLite FTS, complete CLI CRUD/search, `n` quick add and `N` TUI
  overlay with browse/search/expand/editor/confirmed-delete.

- Task lifecycle: `start` / `park` / `resume` / `done` / `sweep`.
- Worktree ownership rule, path templates, provisioning, per-repo `.dev.toml`.
- Runtime adapters: herdr, tmux, zellij, none, behind one contract suite.
- Repo discovery and forge-backed clone, create, sync.
- Durable Try catalog and lifecycle: create/clone/open, tags/notes, explicit
  deprecate/reactivate, reversible archive/restore, and identity-preserving
  graduate; no permanent local eviction in Phase 1.
- Activity stats: sampler, git backfill, WakaTime import, heatmap.
- Development journal generation with author/range/granularity controls,
  AI-friendly Markdown/JSON, optional diff metrics and current WIP context.
- Machine-wide project summaries with adaptive Markdown, complete JSON,
  repository/Try context, attention filtering and recent commit hints.
- Interactive TASKS / REPOS / TRY / REMOTE dashboard with vim navigation,
  full-screen help/forms, lifecycle actions, lazy forge inventory, private XDG
  caches, local-kind matching and confirmed clone.
- Explicit configurable TUI tools, including interactive shell aliases/functions,
  with lazygit / yazi / editor / shell defaults.
- `dev gitignore`, from GitHub's templates plus the sections no template has.
- `dev adopt`, to import existing worktrees, sessions and unmerged branches.
- `dev bootstrap`, recursively classifying existing repos/worktrees/bare hubs,
  building a non-destructive symlink index, or planning guarded atomic moves.
- Symlink catalogs as first-class scan roots, deduplicated with physical paths.
- `dev config init` / `dev edit`, generating and opening config from the
  machine's detected layout; TUI edit + live config/data/tool reload.
- Explicit direct / branch-only / worktree task modes, including direct-main
  lifecycle and ad-hoc repo open with no task.
- Rich starship-like Git status counts plus unique-path/type breakdown.
- Latest repo activity plus configurable REPOS columns and
  activity/latest/name/git/size/tasks sorting; repository-wide remote/upstream
  topology with no-remote/local-only/multi-upstream filters.
- Portable logical disk usage split into checkout/private/shared Git, streamed
  into the TUI behind a versioned 10-minute XDG cache.
- Immediate TUI render with bounded-parallel repo probes (serial path measured
  4.2s); background rows replace the initial loading state.
- Explicit Herdr/tmux LIVE repo status and selected-repo heatmap overlay in TUI,
  including `b` single-repo backfill.
- XDG-configured multi-host fleet snapshots over SSH, stale-cache fallback,
  Herdr/SSH remote navigation and strict clean fast-forward synchronization.
- XDG `stats path/clear` and regenerable `cache list/path/clear` with stats data
  deliberately kept out of cache semantics.
- Bundled agent skill with a generated, drift-checked command reference.
