# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and releases use [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- `dev disk` reports development storage, rebuild costs and volume placement
  options. `dev self cache clear <name> --dry-run` previews the existing action.

## [0.3.11] - 2026-12-18

### Added

- `dev repo tree --catalog FILE` reads a portable YAML entry list and local
  indexed gitlinks. `dev repo duplicates --catalog FILE` reports independent
  clones of those children, ignored files and disk usage. Only an explicit
  `--check-remote PATH` queries advertised refs. Neither command removes data.

### Fixed

- Large submodule lists no longer push REPOS navigation off screen. Use
  Ctrl+O → Submodules for scrollable details on the selected checkout.

## [0.3.10] - 2026-12-04

### Added

- `dev repo list --submodules` also lists the initialized submodule checkouts of
  every discovered repository, recursing into nested superprojects. Discovery
  still never descends into a repository, so without the flag a superproject's
  children (and their dirty work or local-only branches) stay hidden. Child rows
  show `<superproject>/<parent dirs>` as their category, combine with `--dirty`,
  `--local-only` and the other filters, and add `superproject` and
  `submodule_path` to `--json` rows. The listing reads the index and `.git`
  markers only; it never fetches or initializes a child.

## [0.3.9] - 2026-12-01

### Fixed

- The dashboard REMOTE clone destination rejects rooted references such as
  `/x` or `\x` on every platform. On Windows these were previously treated as
  relative to `project_root`; the path stayed confined, but platforms disagreed.
  The `v0.3.8` tag failed native Windows validation for this reason and has no
  release assets; use `v0.3.9`.

## [0.3.8] - 2026-12-01

### Added

- Dashboard REMOTE clone (`c`) can edit the destination before cloning: `e`
  edits a `project_root`-relative `Category/name` (rename or add a category such
  as `Personal/`), and `tab`/`shift+tab` cycles the categories already used by
  local repositories. The last chosen category is remembered for the session.
  The CLI still validates and confines the final path under `project_root`.
- `dev repo open` and `dev repo cd` without an argument, or with a reference
  matching several repositories, open the configured fuzzy picker on an
  interactive terminal. Non-interactive callers keep the previous error.

### Changed

- Repository argument completion also matches the bare repository name and the
  `Category/Name` display case-insensitively, so `dev repo open 3d-<TAB>`
  completes `3d-printing` for `Personal/3d-printing`. A shortened reference is
  offered only when it resolves to exactly that repository.

## [0.3.7] - 2026-11-27

### Added

- `herdr-core` runtime backend for herdr-core (`hc`) and the official Herdr
  Desktop window (`herdr-app`): sessions are desktop spaces (or bare hc
  terminals without a window), agent occupancy comes from each local terminal's
  foreground cwd, opening reuses a covering space or creates an unfocused one,
  and close only ends surfaces dev labelled `dev.owned=1`. Inside an hc terminal
  `runtime.backend = "auto"` now prefers it instead of attaching a nested Herdr
  client. It offers no worktree grouping, exact-pane launch or `--run`.
- `dev doctor` reports the caller's host (`runtime/host`), e.g.
  `herdr-core (Herdr Desktop, t2)`, distinguishing classic Herdr, herdr-core
  with Herdr Desktop, and an unconfirmed GUI such as Sheprd.
- Dashboard Enter asks where to open a local checkout when two or more targets
  are installed: configured runtime, Herdr Desktop space, Herdr workspace,
  Sheprd (`sheprd open`), tmux/zellij from inside them, or `cd here`.
  `[tui.open]` sets `mode = "ask" | "default"` and the preselected `default`.
- Dashboard `C` goes to the selected task, repository, worktree, Try or cloned
  REMOTE folder in the calling shell, like `dev repo cd`.

### Changed

- `C` is now a reserved dashboard key; move any `[[tui.tools]]` entry bound to
  it.

## [0.3.6] - 2026-11-13

### Added

- `dev git submodule status` detects the `superproject-workspace` convention
  (`x-policy` keys in `.gitmodules` or a `.superproject` file), shows its child
  worktree root with a hint when it lies inside the repository, and lists every
  additional child worktree. Worktrees in the skill's single-child and
  `_tasks/<task>/` layouts are labelled with the skill command that closes them.
  `--json` adds `convention` and `child_worktrees` to the existing object.
- Recursive cleanup blockers for a child that still owns other worktrees now
  name each worktree, label convention-managed ones, warn when they live in the
  outer worktree's store, and point to `task close` / `worktree remove`.

### Fixed

- Recursive submodule initialization no longer initializes children declaring
  `update = none` in `.gitmodules`; it previously forced a checkout. Selecting
  such a child with `--submodule` or `dev git submodule develop` initializes it,
  and an absent on-demand child no longer blocks parking or completion. Its
  recorded gitlink is then not verified against the child's remote.

### Changed

- The submodule workspace guide and bundled skill explain using one model per
  task (dev's outer worktree or the skill's child/task worktrees) and document
  `git config --local superproject.worktreeRoot` for keeping skill worktrees
  outside the repository.

## [0.3.5] - 2026-11-13

### Changed

- REPOS keeps a stable order while a progressive load streams: the cache or
  favorites frame fixes the order, later-discovered rows take their sorted slot
  and stay there, and the complete
  snapshot re-sorts once while the selection follows its repository. Changing
  sort (`O`, `R`, column sort or a config reload) still re-sorts immediately.
  Per-repository progress and size results are applied in batches, so one burst
  of observations re-renders once instead of once per row.
- The REPOS presentation cache now records each repository's linked-worktree
  count and a live-runtime ordering hint, and cached rows join recorded tasks on
  the first frame. Hints only order the list: they are never shown as a live
  status and never authorize actions; pending/cached rows keep their guards.
- SIZE shows the last disk-usage measurement as soon as a row has a target,
  marking an expired value with `~` until the normal post-load measurement
  replaces it. Scanning volume, concurrency and timing are unchanged.

## [0.3.4] - 2026-10-31

### Added

- REPOS repository favorites: `f` or the action menu toggles a durable catalog
  favorite, shown with `★` and grouped first without overriding filters or the
  ordering within each group. Current-host favorites within discovery scope
  appear provisionally even without a cache and receive priority enrichment;
  ordinary discovery continues and unavailable targets retain their favorite.
- Bilingual research on human/agent work items, proposal triage and cross-devbox
  handoffs compares Markdown, hosted trackers, td/Sidecar, Beads/Dolt and Herdr.
  Task guidance distinguishes durable outcomes from change streams and agent
  sessions, with staged trial criteria before adding dev integrations.

### Changed

- Dashboard list filtering accepts `Ctrl+O` directly: it keeps the current query
  and selection, leaves input, and opens the normal action menu without an
  intermediate Enter. Closing the menu returns to the filtered list; existing
  action readiness and active-clone guards still apply.
- Lowercase `f` is now reserved for REPOS favorites. Custom tools previously
  bound to it must move to another available key, such as uppercase `F`.
- REPOS Enter/`o` validates the exact selected directory, Git common-directory
  identity and linked-worktree registration at action time, allowing navigation
  from cached/loading/refreshing/runtime-pending rows without waiting for global
  inventory or runtime listing. Runtime resolution and native handoff latency
  remain; dirty-state, lifecycle, cleanup and batch observation guards are unchanged.

## [0.3.3] - 2026-09-25

### Added

- `dev repo cd <repo>` provides shell-only repository navigation, equivalent
  to `dev repo open <repo> --runtime none`, including argument completion and
  the shell wrapper's directory handoff. It never opens a multiplexer.
- REMOTE can expand a repository into on-demand GitHub PR/GitLab MR pages,
  inspect checks and diffnav previews, and open an exact task-free worktree or
  independent Try clone. Large repositories default to authored/requested-review
  requests; navigation never preloads PR lists or details.
- `dev pr view`, `diff`, `checkout`, `merge --squash`, and `sync-base` share the
  dashboard services. Squash merge binds the reviewed head and retains unknown
  outcomes without retries; optional base sync uses guarded fast-forward or
  explicitly chosen rebase, with separate partial results and no local cleanup.
- REPOS/REMOTE offer **Open in gh-dash** for verified GitHub repository targets,
  including uncloned REMOTE rows, while retaining native gh-dash configuration.

- A reproducible, isolated worktree workflow trial compares Herdr with no dev
  task record against Sidecar workspaces. The guide documents task-free cleanup
  and sharing `dev repo list --json` with optional project navigation adapters;
  existing task commands and JSON contracts remain unchanged.

## [0.3.2] - 2026-09-25

### Added

- `dev repo clone OWNER/REPO --fork` creates or reuses a verified personal
  GitHub fork while cloning the current source; `dev repo fork [repo-or-path]`
  connects an existing checkout. Both configure `origin` as the fork and
  `upstream` as the source, preserve branch pull targets, and direct default
  pushes to the fork. Preview with `--dry-run`; neither command pushes or opens
  a PR, and failures retain completed work.

## [0.3.1] - 2026-09-24

### Added

- Try graduation opens a shared terminal/dashboard wizard for the project name,
  category and local/add-URL/create-remote choice, then previews and confirms the
  move. `--remote-url`, `--forge`, `--namespace`, `--visibility` and `--yes` also
  support direct scripts; dry-run stays promptless and never publishes.
- Successful local graduation remembers an optional project name for later
  demote/regraduate cycles. Existing records derive a valid legacy destination
  basename without read-time migration; an explicit name always wins.

### Changed

- Existing remotes are preserved during graduation, including local renames.
  New remote creation defaults to private with push, while adding an existing
  URL defaults to no push; explicit push flags remain authoritative.
- Remote add/create/push failures return nonzero and retain the completed local
  graduation and any remote effects, without automatic retries or rollback.
  Publication revalidates the checkout and reviewed branch/commit before each
  stage; changed authority after remote creation retains the remote and skips push.

### Fixed

- Detect actual terminals instead of treating every character device as a TTY,
  so redirected commands, including graduation with `/dev/null` input, remain
  noninteractive instead of entering a wizard and canceling at EOF.
- Decode quoted and escaped Git configuration values so local remote URLs,
  including Windows paths, are preserved correctly in catalog metadata.

## [0.3.0] - 2026-09-24

### Added

- `dev help --tree` exposes canonical command families, with a two-level default,
  `--depth 0` for the full tree, optional command-path focus and `--aliases`.
- `dev tries demote` returns a previously graduated Try to its original or an
  explicitly selected safe Try path, preserving current files, Git history,
  remotes and catalog metadata. Dry-run and the reviewed REPOS action share
  guarded move planning and recovery.

### Changed

- Root help and completion focus on 17 primary entrypoints. Work lifecycle,
  repository helpers, Git support, agent integration, activity and installation
  commands have canonical grouped paths; all prior top-level shortcuts retain
  their semantics, flags, output and exit behavior without deprecation warnings.
  `try` remains create-or-open and `gist` remains GitHub-only.
- Authored help, bundled skill and paired English/Traditional Chinese guides use
  the canonical paths, with a v0.3 migration map and unchanged structured-output
  contracts. Shell integration supports both grouped paths and shortcuts.

### Fixed

- Dashboard skill installation and updates acquire their provider lease only
  when execution begins, so discarded or canceled handoffs do not retain a lock.

## [0.2.44] - 2026-09-23

### Added

- The dashboard footer shows the running version and a `dev upgrade` hint for
  newer releases, using the existing nonblocking release cache and update toggle.
- REMOTE adds dated GitHub/GitLab stars, forks, open issue and PR/MR counts, and
  Gist stars/forks/comments. Statistics load after inventory in bounded batches;
  numeric sorting includes hidden columns, and snippets can sort by exact file
  count. Unknown, unavailable and stale observations remain distinct.

### Fixed

- Keep the bundled skill entrypoint within its context budget by deferring
  dashboard and wizard details to existing help and references.
- FLEET and SSH registration no longer reject Windows Herdr hosts by OS. Herdr
  0.9.1+ handles native Windows connection compatibility and setup approvals;
  exact SSH alias/authentication guards remain. Dev-managed remote repository
  workspace preparation remains Linux/macOS-only.
- Repository new/setup wizards preserve real preflight errors instead of
  reporting cancellation. Missing trusted skill installers are reported at
  selection time with explicit skip/cancel choices that retain other settings.

## [0.2.43] - 2026-09-22

### Added

- Repository setup can compose language/tool components from `scaffolds.toml`.
  The wizard combines gitignore templates and offers explicit skill selection,
  including Python project guidance through the native skills/lock provider.
- `dev snippet` and GitHub-only `dev gist` list, search, open and create small
  text shares through GitHub and GitLab, including explicit GitLab projects.
  Optional bounded content search reports incomplete coverage. File/stdin and
  editor workflows retain drafts and unknown publication outcomes honestly.
  REMOTE can switch between repositories and the independent snippets inventory.

### Changed

- Agent-ready repositories start with concise deferred `AGENTS.md` guidance.
  Claude plans settings no longer create empty plans directories or `.gitkeep`
  by default, and legacy hygiene/knowledge suggestions no longer crowd the
  ordinary wizard. Existing explicit recipes, IDs and authored files are retained.

## [0.2.42] - 2026-09-22

### Fixed

- Native Windows repository, linked-worktree and submodule paths now agree with
  filesystem identity, including aliases and moved child checkout placeholders.
  Worktree moves run outside the directory being renamed, and nesting guards
  compare canonical paths.
- Windows config paths round-trip through `~/`, and Claude project keys encode
  drive letters and native separators consistently. Git hook detection follows
  Windows executable semantics.
- Machine identity directories are created with their private policy atomically;
  disk-size cache and project trust temporary files receive owner/DACL protection
  before content is written, bound to the retained creation handle.
- Operation lease locks verify the held file's identity and private policy;
  Windows seals safe inherited private DACLs without repairing foreign or
  broadly accessible files. Explicit template Git URLs and SCP references no
  longer fail Windows local-file inspection before cloning.
- The full Windows suite is now a required CI gate. Native provider fixtures,
  isolated HOME/USERPROFILE and explicit Git line-ending defaults keep tests
  from accidentally using installed tools or runner settings. Unsupported POSIX
  mutation transports retain explicit rejection tests, and lease tests report
  early operation failure instead of waiting indefinitely.
  Large CLI/taskflow suites run in eight native shards with complete package,
  test, example and fuzz-seed discovery; an audit fails on missing results,
  failures and timeouts, with per-invocation logs retained.

## [0.2.41] - 2026-09-22

### Added

- Dashboard REPOS → Ctrl+O → hygiene now inspects status, reads the selected
  checkout's latest report, scans worktree/staged/local-history scopes, and opens
  reviewed single or filtered-repository setup through shared CLI workflows.
- All eight dashboard views share explicit action registrations for menus,
  action keys and contextual Help. Applicable but unavailable actions remain
  visible with a reason; selecting them never executes an operation.

### Fixed

- Go module ZIPs now exclude the existing SpecStory and agent-plan evidence
  directories using narrow nested-module boundaries. Release CI independently
  extracts, compiles and smoke-tests both compact source and Go module packages
  while retaining embedded help, skills and hygiene rules.

- Hygiene's default generic credential detectors now verify Go source spans
  against the scanned Git object, excluding syntax-only matches while retaining
  literals, comments, custom rules and uncertain source. Generic privacy checks
  omit loopback/unspecified IPs and reserved example email domains; explicit
  private rules remain authoritative in normal and audit scans.
- Hygiene setup on an expanded worktree now uses that exact checkout instead of
  silently returning. Menu execution rechecks availability and pinned task or
  SSH-profile revisions after observation changes.

## [0.2.40] - 2026-09-19

### Added

- `dev wt open --no-focus` opens or reuses an existing checkout's runtime surface
  without switching focus or issuing a shell directory handoff. It reports the
  actual branch, path and runtime handle; it does not create a worktree, provision
  files, adopt a task or launch an agent. Bundled guidance now calls for making
  durable agent worktrees visible and reporting their locations immediately.
- `dev prepare --specstory-path` selects and persists one exact SpecStory
  transcript by provider, UUID and capture scope, including archive handoffs.
  Ambiguous discovery still refuses to guess. Native finalization now rechecks
  writer/source guards and exact intent revisions with locked compare-and-update
  transactions; `--revision` can bind an external finalizer to a reviewed record.
- Explicit `dev prepare --closeout co-commit` delegates a feature-only staged
  snapshot and selected transcript/plan to a compatible canonical v2 helper.
  It requires a real wrapper launched without automatic commit approval, retains
  the canonical queue acknowledgement, and never launches or closes an agent.
  External `artifact finalize --allow-commit` prepares without committing,
  revalidates native guards and both revisions, then permits one commit-capable
  call. Uncertain outcomes reconcile only; partial bindings never blindly requeue.
  Read-only review previews and schema-1 `co_commit_handoff` / `artifact_handoffs`
  JSON keep persisted intent separate from helper observations. The separately
  maintained helper is not bundled or installed automatically; native Windows
  co-commit remains unsupported.

### Fixed

- Compact release source archives also exclude Claude, Codex, Cursor and OpenCode
  plan directories, not just SpecStory history. Git retains the selected evidence;
  the source-archive gate verifies these exclusions and the real native build.
- REPOS `n` and the new-repository action now open the clone-aware wizard while
  selected-row observations are pending or the filtered list is empty. Active
  clones still block; wizard confirmation and fresh destination checks remain.
- Dashboard local filters and help index/result searches accept Up/Down while
  typing without moving the text cursor or leaving the input. Enter still keeps
  the query/selection and exits filtering without opening; ordinary list Enter,
  article search/scroll and Notes search retain their existing behavior.

## [0.2.39] - 2026-09-17

### Added

- `dev hygiene report` summarizes the newest stored scan for the current
  checkout without scanning again (so the pre-commit hook's staged scan is
  readable right after a blocked commit), or `--report ID` / `--rescan`.
  Findings are grouped by severity, rule, file and category, ordered by
  disposition then occurrences, with `--top`, `--disposition`, `--rule`,
  `--category`, `--path` filters and a `--findings` drill-down. `--json` emits
  the new `hygiene_summary` schema-v1 document. `--values` shows masked
  distinct values per rule; raw values and their context go only to a private
  review file whose location `dev hygiene review-path <report-id>` prints.
  Scan findings gain additive keyed `value_id` and `file_id` fields, keeping
  private filenames distinct even when their displayed labels match. Stored
  summaries show the scan date without claiming current source freshness;
  legacy file counts are explicitly marked as lower bounds. Value capture is
  byte-bounded and skipped samples are visible; a failed values sidecar retains
  a partial scan receipt. Invalid path globs fail before scanning, and filter
  metadata is policy-masked.
- `dev retire --base <ref>` overrides the containment target used to prove a
  DONE task or linked worktree is integrated: a local branch, a remote-tracking
  branch such as `origin/main`, or a commit. `dev sweep --base` forwards the
  same override to DONE tasks, and `--merged-worktrees` proves managed tasks
  against the base it already verified. After `dev done --merged --base-ref`,
  cleanup hints and the cleanup wizard carry that ref forward.

### Fixed

- Artifact readiness no longer lets unrelated repositories' intent records
  block a detached checkout. Repository identity is filtered before branch
  identity is required for moved intents; relevant pending, ambiguous or
  unreadable records still block cleanup. Windows non-directory store errors
  are no longer mistaken for an absent store. Submodule artifact observation
  errors retain their specific cause instead of only reporting unfinished artifacts.
- Recursive worktree cleanup can locally prove never-initialized submodules
  empty without downloading or publishing children. Exact empty module
  administration is revalidated and pruned with directory-only operations before
  ordinary no-force Git removal. Retained child stores, orphan data, ignored
  files, links and ownership claims remain blockers. Mixed initialized/empty
  graphs retain recovery proofs and rollback for real child repositories, and
  interrupted empty-directory pruning reports partial effects. Native path
  spellings share bookkeeping keys on Windows without relaxing physical identity
  checks. `--recursive` remains required; alternates and squash-ancestry
  protections are unchanged.
- Guarded file replacements on macOS no longer fail with a metadata round-trip
  error when the source file was written by another application. The kernel
  assigns `com.apple.provenance` to each new file and ignores attempts to copy
  it, so hygiene redaction, encoding repair and recovery, and `dev ssh init`
  now leave that one tag to the kernel while still requiring every other
  extended attribute to survive and still detecting a changed source. Apply and
  recovery errors now keep their underlying cause instead of only pointing at
  the private receipt.
- `dev sweep --apply --yes` (including `--merged-worktrees`) now completes a
  batch in one pass. A reviewed retirement or removal plan is bound only to the
  worktrees that share its branch or path, so removing an unrelated sibling
  earlier in the batch no longer turns every remaining plan stale. A new
  checkout of the same branch, or a lock or HEAD change on the target, still
  invalidates the plan.
- Retirement and contained worktree removal no longer refuse a base recorded as
  a commit or remote-tracking ref (for example `base = "b509448"` from
  `dev start --base <commit>`) with "local base ref refs/heads/… does not
  exist". Bases resolve as a local branch, then a remote-tracking branch, then a
  commit, and apply re-resolves the same input. A recorded fork-point commit is
  never replaced by the default branch: when it cannot prove integration, the
  plan stays blocked and names `--base <branch>`.
- An agent can now repair or redact another session's stopped SpecStory
  transcript from its own pane. The artifact writer guard previously blocked
  the calling agent itself, leaving `--no-runtime` as the only way through.
  Other live agents still always block. The caller is exempt only when Herdr's
  exact session id differs from a valid UUID in every target's actual
  SpecStory-generated preamble, or when `--allow-shared-checkout` explicitly
  asserts disjoint ownership (for example plans or unknown session identities).
  An identified caller-owned live transcript is refused even with the override;
  malformed headers or body mentions never prove another session.
  `dev hygiene restore --apply` now guards the receipt's exact paths.

## [0.2.38] - 2026-09-15

### Added

- Generated SSH keys can use a custom name and folder under `~/.ssh`: one missing
  folder directly under `~/.ssh` is created with mode `0700` and shown in the plan,
  and blocked paths name their reason. The terminal key picker and the dashboard's
  **+ Generate a new key** now ask for the key path and an optional comment.
- SSH keys held by Bitwarden, 1Password or Secretive agents (or a validated custom socket) can be
  listed with `dev ssh key list --agent` and selected in the setup key pickers or
  with `dev ssh setup --identity-agent`, so no private key file is needed. Dev
  publishes only the public key and writes a v2 managed alias with `IdentityAgent`;
  `dev doctor` warns when a provider is installed but no usable socket is found.
  dev v0.2.37 and older refuse setup/remove on v2 aliases. Explicit named/custom
  agent selection currently fails closed on native Windows and during remote
  fleet-source imports; normal registration to fleet/Herdr remains supported.
- Explicit interactive FIDO SSH key generation adds `ed25519-sk` / `ecdsa-sk`,
  provider, resident, verify-required and application options to CLI/dashboard
  setup. Native touch/PIN interaction retains selected-key and host-key guards;
  preview names the toolchain and uncertainty, and failures report retained or
  unknown hardware effects separately from local files. Known incompatible tools
  block without probing hardware. Automatic Secure Enclave creation, native
  Windows-controller hardware generation and new hardware generation during
  remote fleet-source imports remain unavailable.
- Explicit vault-key creation adds a standalone `dev ssh key create` workflow and
  setup-picker handoffs for 1Password, Bitwarden desktop and experimental
  Bitwarden in-memory/native-context creation. Bitwarden requires separate memory
  and native-profile approvals, freezes its actual execution context, and never
  claims endpoint attestation. Exact public receipts survive missing agent
  visibility or later SSH cancellation; creation and SSH authentication stay
  separate, with no automatic retry, key import or vault-item deletion.

### Fixed

- Bitwarden native-context permission capture no longer rejects an unchanged
  profile solely because unrelated directory entries change a shared directory's
  ctime. Inode, owner, mode and stable ACL observations remain required; regular
  file and symlink change-time checks are unchanged.
- The dashboard FLEET view reloads its host list after SSH setup registers a
  fleet or Herdr host, instead of showing it only after restarting the CLI. A
  partial SSH setup now names the unfinished steps, such as `lab herdr: unknown`.
- SSH key-setup previews label inherited endpoint values as native configuration
  instead of displaying port `0`, and omit empty managed-directory headings.
- SSH agent inventory distinguishes a genuine empty response from an agent query
  failure. Provider command capture also bounds inherited-pipe cleanup after exit
  or cancellation instead of waiting indefinitely for descendants to close output.

## [0.2.37] - 2026-09-14

### Added

- `dev ssh setup <alias>` on a terminal without `--key` or `--generate-key` opens
  one key picker listing local keys, `+ Generate a new key` and a manual path; the
  setup wizard, fleet imports and per-hop keys use the same picker. The `dev ssh`
  menu adds "Set up or install an SSH key for a host". Scripts still pass a flag.
- The dashboard SSH view's Ctrl+O offers "set up this discovered target…" with a
  form prefilled from the selected LAN/Tailscale observation, and "set up / install
  an SSH key…" for configured profiles without editing their connection settings.
  The setup form's Key field opens a key picker, and choice fields show every option.

### Fixed

- Interactive prompts with fixed answers list their choices, such as
  `Remote OS for lab (posix/windows) [posix]`, instead of revealing them only after
  an invalid answer. The discovery wizard's Target OS answer is now validated.
- LAN discovery no longer hides blocked connections behind `ready` with zero
  candidates. Reports add `probes` outcome counts and a `no_reachable_endpoints`
  warning, and `dev ssh discover`, the `dev ssh` wizard and the dashboard explain
  that macOS may be denying Local Network access to the terminal app. The wizard
  rescans instead of reusing an empty cached LAN scan. Status values and existing
  JSON fields are unchanged.

## [0.2.36] - 2026-09-13

### Fixed

- Native Termux SSH setup, registry and discovery caches now use a verified
  private app-home anchor, preserve inherited SELinux labels and encryption
  metadata, and publish new files with Android's atomic no-replace rename.
  System directory permissions and Android security policy remain unchanged.
- Dashboard tool availability errors name the configured tool, such as lazygit,
  instead of incorrectly reporting its shell launcher as missing. Failed lookup
  is reported as unavailable, including when an interactive probe fails.

## [0.2.35] - 2026-09-13

### Fixed

- Registry permission repair no longer becomes stale when unrelated directories
  are created under shared ancestors. File identity, ownership, mode and file
  hardlink checks remain required.
- Standalone `dev upgrade` checks actual release platform coverage before
  downloading. Platforms without an asset, including Android/Termux, can build
  the exact release tag with native Go (and Clang on Termux) after confirmation.
  Releases include a checksummed source archive without conversation history;
  older releases can still use Go module source. Builds use two workers,
  validate the candidate version and retain the installed
  binary on failure; download/checksum errors never trigger a source fallback.

## [0.2.34] - 2026-09-13

### Added

- Native SSH dashboard discovery, progress/cancellation and candidate-to-setup
  review, including fresh-machine initialization, session-only results when
  cache writes fail, and per-stage onboarding outcomes.
- Machine/profile trees, configured-first recent-use ordering, durable private
  usage/test observations and explicit single/batch network or SSH tests.
- Optional background Tailscale status in the active SSH view and diagnostic
  `--ping` / `--network-only` flags; LAN scans and authentication remain explicit.
- Dashboard-wide problem details and suggested actions, exact permission repair
  previews, and reviewed native dependency installation with post-install checks.
- `dev hygiene repair-encoding` previews and applies selected UTF-8 repairs,
  with replacement/removal choices, private raw-byte recovery, writer checks
  and unchanged partial staging.

### Fixed

- SSH table columns now use display-width padding. Discovery results return
  directly to the UI instead of depending on stdout or a successful cache reload.
- Registry permission errors identify the exact path and owner; independent
  discovery observations remain visible when a registry cannot be read.
- Concurrent SSH usage and test updates respect native Windows file locks.
- Encoding coverage gaps report safe byte/line diagnostics and historical
  commit identity; hook output distinguishes incomplete scans from warnings.
- Interrupted hygiene applies retain an explicit partial result ledger when
  a late writer or source check stops a multi-file operation.
- Artifact writer checks cover case and Windows path aliases; encoding repair
  rejects short-name aliases and ambiguous trailing-dot or trailing-space paths.

## [0.2.33] - 2026-09-12

### Added

- Per-repository agent history policy with explicit SpecStory/file sources,
  project/external capture, private archive bindings and independent off/check/
  redact protection through `artifact setup` and `repo setup --artifacts`.
- Reviewed immutable archive snapshots, source-commit/session lookup, bounded
  literal search and post-writer finalization backed by verified Git receipts.
- Guarded untrack and isolated history split migrations, original bundle restore
  verification, commit maps, exact tree projections and optional backup publication.
- Explicit archive Git synchronization with pinned destinations/ref leases and
  fast-forward checks. Status and ordinary cleanup do not contact remotes.

### Fixed

- Redaction for external history works on copies; source transcripts and source
  index bytes stay unchanged. Signed snapshot scan caches bind policy, paths and
  scanner identities, while disabled/partial scans keep explicit status.
- Archive-mode cleanup also verifies ignored capture files. Git archive filters
  and encoding conversions cannot silently alter or expose a reviewed snapshot.

## [0.2.32] - 2026-09-12

### Added

- Offline `dev help ai-artifacts` (also `artifact` and `specstory`) explains
  reviewed project knowledge, raw history, privacy choices and source packaging.

### Fixed

- Source archives exclude `.specstory` conversation data while retaining it in
  Git; release validation builds the exported sources used by Homebrew.

## [0.2.31] - 2026-09-12

### Added

- Reviewed multi-repository hygiene deployment through `dev hygiene manage` and
  REPOS, with narrow legacy scanner migration, shared-hook checks and private
  per-repository result ledgers.
- Private rule candidates from existing Tailscale/LAN/Fleet caches, with source
  revalidation and no discovery, connection or credential-store access.
- Selected skill removal through SKILLS and the shared management wizard, with
  explicit agent scopes, ownership/shared-consumer checks and private receipts.

### Fixed

- Password detection distinguishes quoted literals and unquoted configuration
  values from program identifiers; scoped fixture exceptions remain explicit.
- Scanner temporary Git repositories use shorter private paths and fixed safe
  failure classifications for native Windows compatibility.
- Scanner version checks reject configurations that older engines can silently
  ignore. Existing artifact finalizers stay separate during migration.

## [0.2.30] - 2026-09-12

### Added

- Optional Tailscale peer discovery and explicit bounded LAN SSH discovery, with
  dated caches, joined connection listings and interactive multi-host setup.
- Source-aware SSH setup with existing authentication or explicit public-key
  bootstrap, optional fleet/Herdr registration and canonical machine bindings.
- Durable controller-local machine UUIDs with reviewed adopt/link/unlink/merge
  transactions, source fingerprints, unlink suppression and merge redirects.
- Dashboard SSH view for machine connections, distinct aliases and provider
  membership; local refresh keeps discovery and remote actions explicit.
- `dev ssh key list` for fingerprint-deduplicated local/agent key metadata, with
  optional alias evaluation and a setup key picker with manual-path fallback.
- Early, separately reviewed macOS/Linux SSH permission tightening for canonical setup paths
  and the selected key; completed repairs survive later wizard cancellation.
- `dev ssh key doctor` provides a bounded, metadata-only permission report and
  explicit verified `--fix`, with repeatable `--key` for a restricted repair scope.

- Explicit fleet SSH profile discovery, cached listings and source-aware local
  ProxyJump import with scoped profile identities and reviewed route changes.
- `dev ssh connect` and remote `ssh key list --on` use the selected executing host's
  native SSH/key context; selected fingerprints never transfer private keys.
- `dev ssh key derive` previews and explicitly creates missing public companions
  without replacing existing files.
- Optional Yes/No/Never password saving after matching controller-side login
  evidence, backed by system credential stores or Bitwarden and scoped references.

### Changed

- SSH setup, machine management and dashboard registration use independent Fleet
  and Herdr checkboxes. Accepting an empty selection skips registration.
- Key inventory diagnostics explain public-file and private-identity failures with
  specific causes and next steps, including `dev ssh key doctor` for permission issues.

### Fixed

- SSH permission scans preserve Linux directory-index layout flags, allowing
  bounded key discovery in large ext4 directories.
- Private SSH cache, machine registry and credential-policy creation pin the
  current Windows user as owner, including elevated-token environments.

## [0.2.29] - 2026-09-12

### Added

- Repository hygiene status/setup, staged/worktree/frozen-history secret and
  privacy scans, reviewed local SSH identity rules, precise exceptions and
  signed text-redaction plans with private recovery on macOS/Linux/Windows.
- A blocking pre-commit integration shared by repository bootstrap, public-rule
  CI checks and a manual post-writer dogfood/history-impact workflow.

### Fixed

- Secret scan wrappers mask output and fail closed on scanner/report errors;
  placeholders no longer allow an unrelated credential on the same line.

## [0.2.28] - 2026-09-11

### Added

- `dev dotfile` provides passive chezmoi discovery, platform-aware setup guidance
  with an optional author-maintained preset, and native diff/apply/update entry
  points. `dev fleet dotfile status` observes explicitly selected hosts without
  rendering templates, running hooks, or transferring configuration.
- FLEET shows local Herdr registration/enabled state independently of repository
  loading. Host menus offer SSH, exact-profile Herdr add/enable/disable/remove
  and remote attachment, plus dotfile status. Catalog management retains remote
  sessions and refreshes local metadata without querying remote repositories.

### Changed

- Dashboard Space expands/collapses REPOS and FLEET trees, including returning
  from a child to its parent; flat lists leave Space unused. Ctrl+O opens actions,
  and Enter navigates to a FLEET host or repository with explicit Herdr profile
  and session selection. Inside Herdr, Enter offers Add/Enable when needed.
- FLEET displays a host tree immediately, reuses local REPOS data, retains
  searchable cached repositories, and refreshes hosts independently. Optional
  delayed background refresh is bounded and never prompts for authentication;
  filtering shows coverage without initiating extra connections.
- FLEET hides this machine by default; `a` or the host action menu reveals it
  collapsed at the end of the list. Search and coverage follow that session's
  visible host scope, while REPOS remains the primary local inventory.

### Fixed

- Fleet navigation detects the Herdr environment, never starts a nested client,
  and prepares remote workspaces without session-wide focus. Repository/helper
  checks precede profile changes; partial results are retained, and Herdr errors
  never silently fall back to SSH. Terminal return cannot activate another row
  through a child acknowledgement.
- Fleet snapshots carry optional Git observation presence; failed reads and
  older snapshots without this evidence display unknown instead of clean.

## [0.2.27] - 2026-09-11

### Added

- Durable local feedback drafts, reviewed optional GitHub issue/comment publication
  with unknown-outcome reconciliation, and guarded isolated repair workspaces.
- Agent-first feedback guidance and a verified `feedback-fix` prompt recipe;
  additional agents require explicit profiles and consent, while report preparation
  remains useful without GitHub access or a working dev configuration.

## [0.2.26] - 2026-09-11

### Added

- Explicit `dev ssh diagnose` with bounded configuration, DNS, native macOS/Linux/Windows
  route, TCP/banner and fresh strict SSH stages; optional evidenced QoS comparison,
  partial JSON results and a separate allowlisted public evidence projection.

## [0.2.25] - 2026-09-11

### Fixed

- Interactive `dev ssh` dispatch preserves the command context when opening
  machine management or organization, preventing the nil-parent context panic
  and retaining cancellation and deadlines through the selected workflow.

## [0.2.24] - 2026-09-11

### Added

- Contextual dashboard Help with Keys, Guide and Manual tabs, view-scoped search,
  frozen selected-row explanations, color/Git legends and all 23 embedded
  `dev help` topics. Help and Ctrl+O share a floating, expandable popup with
  clickable controls and draggable scrollbars.
- Dashboard touch navigation: tapping the selected row opens its existing action
  menu; the first REPOS visit selects the startup repository without reordering
  rows, including launches from subdirectories and linked worktrees.
- REPOS offers clickable, reviewed additions of an outside startup repository to
  `paths.repo_paths` or its parent to `paths.scan_roots`. Source-bound edits retain
  comments, existing entries and metadata, with private recovery and a manual-edit
  fallback. Successful additions reload local inventory and select the repository.

### Changed

- Shorten the bundled `dev-cli` skill entry to a small purpose, discovery and
  safety guide. Detailed references load only when relevant; `dev --skill`,
  `dev skill print` and installed `SKILL.md` retain identical content.

### Fixed

- Printing the bundled skill or `dev help` no longer loads unrelated application
  configuration, checks releases or cleans up stale Windows upgrade binaries.
  Argument and color validation remain in place.

## [0.2.23] - 2026-09-11

### Added

- Bundled skill content checks through `dev doctor`, `dev upgrade --check` and
  `dev skill install --check`; successful upgrades refresh an existing default
  installation using the new executable, including package-manager installs.
- `dev skill uninstall` previews and confirms removal of recorded bundle files
  and matching agent links, preserving unrelated files and rejecting local edits.
  Installs record content ownership; automatic refresh restores missing files,
  removes unchanged obsolete files and never installs an absent skill.

- Calendar-year repository heatmaps with automatic full local Git backfill,
  ref-bound checkpoints, scrolling and narrow-terminal week wrapping.
- Searchable, scrollable Ctrl+O action menus and select-all/clear in wizard pickers.
- Cached REPOS presentation followed by incremental local discovery/enrichment,
  bounded parallel identity probes and shared per-cycle Git observations.
- `dev skill manage` wizard for project/global and multi-repository checks and
  reviewed updates, plus single-project native lock restore and dependency sync.
  Dated skill checks are cached and management runs retain private result receipts.

- Independent triage organizer with grouped repo/Try selection, mouse checkboxes,
  visible-scope select-all/clear, explicit action previews and concise results.
- Dashboard column-header sorting and numeric tab navigation, with compact footer
  hints and task filters/tools in action menus.

- REPOS/TRY scoped triage handoff with reuse of dashboard
  metadata, and affected-only row/SIZE refresh after actions.
- Reviewed Try Trash batches, selected-only enrollment for uncataloged Tries,
  and `dev tries forget` for confirmed missing entries without durable references.

- `dev triage` finds forgotten work across ordinary repos, Tries, every local
  branch and registered checkout, with separate forgotten-work and quick-batch
  views, read-only text/JSON reports, local-only intent and expiring snoozes.
- Reviewed fetch, exact-branch push, fast-forward and task/worktree cleanup
  batches, with fresh authority checks, per-clone ignored-directory policy,
  branch-preserving removal and durable partial-result receipts.

### Fixed

- Dashboard Enter always opens its row; REPOS/TRY offer explicit triage scopes
  without retained organizer selections.
- Git synchronization failures retain redacted diagnostics and next steps;
  returning to the dashboard preserves failed/partial batch summaries.

- TRY dashboard reads no longer enroll directories or reconcile moves; missing
  locations remain actionable, while unavailable observations fail closed.

## [0.2.22] - 2026-09-10

### Added

- `dev submodule add [source] [path]` (also `dev repo add-as-submodule`)
  selects known local remotes/cached forge repositories or network URLs, with
  pinned or remote-default-branch checkouts. Local previews, explicit approval,
  private child Git stores and partial-result reporting preserve unrelated
  staged work and other checkouts; only `.gitmodules` and the new gitlink are staged.
- REPOS and REMOTE `y u` and row actions copy clone URLs without fetching.
  Local rows prefer origin and ask when multiple fetch URLs remain; missing,
  unsafe and stale selections never silently copy an empty or browser URL.
- Submodule-aware workspaces: clone and linked-worktree creation initialize
  submodules recursively at their gitlinks by default, with global/project
  `[submodules]` settings and `--submodules=none` for an explicit opt-out.
  Initialization failure retains the checkout without opening a runtime.
- Select task members with repeatable `start --submodule PATH` and optional
  `--submodule-base PATH=REF`; `dev submodule develop` adds members later.
  Versioned workspace intent survives cold parking separately from task TOML.
- Local submodule graphs in status/context/JSON and repository UI evidence,
  plus `dev submodule status`, repeat-safe `init`, and journal-based `recover`.
- Explicit `--recursive` cold parking, retirement, checkout removal and sweep
  verify child repository recovery against fresh remote refs before inside-out
  cleanup. Dirty/ignored content, stashes, local-only refs, unknown private Git
  data, external/shared storage and other child worktrees block disposal.
  Interrupted removal retains a synced recovery journal and quarantined data.

### Fixed

- Resolve absorbed submodule main checkouts and their linked worktrees using
  the physical checkout, rather than displaying `.git/modules` as a worktree.
- Recursive retirement preserves version-2 caller and foreground-program
  consent, and binds child graph, workspace intent and artifact ownership to
  the approved preview before any runtime closure or checkout removal.
- Configuration recovery treats absent extended attributes consistently before
  and after receipt serialization, fixing false stale-file errors in SSH and
  fleet restores that blocked the previous release workflow.

## [0.2.21] - 2026-09-09

### Added

- Explicit SSH/fleet/Herdr machine management with a multi-select wizard, native
  Herdr 0.9.0 profile actions, fresh-login fleet registration without key
  reinstallation, and comment-preserving fleet profile rename/removal.
- Four-space SSH formatting, optional Host-block/comment organization into group
  directories with preserved Include order, and guarded private recovery receipts
  through `dev ssh restore` on macOS/Linux.

### Fixed

- SSH discovery restores the parent Host/Match context after each included file,
  matching OpenSSH instead of leaking child conditions into sibling Includes.

## [0.2.20] - 2026-09-09

### Added

- Dashboard task action menus with shared finish/resume/retire/recovery workflows,
  `Ctrl+O` row actions, and full start wizards with an explicit attach/stay choice.
  `dev sweep --task <id>` limits recovery to the selected task.
- `dev tries delete` / `rm`, preferring system Trash with separately confirmed
  permanent disposal, exact source revalidation, retained catalog history and
  durable operation records. `tries restore --from` reassociates the original
  folder after system Trash restoration; automatic backup/reclaim is not implied.
- `dev repo browse` / `dev browse`, with local remote selection, `--remote` and
  `--print`, plus repository homepage actions in the dashboard.

### Fixed

- TASKS help now labels `a` as showing done tasks instead of implying completion.

## [0.2.19] - 2026-09-08

### Added

- Agent artifact transfer plans with private recovery records, stale-plan
  revalidation, explicit apply/undo, and local skill copy/move/per-skill mirrors.
- Explicit skill transfer preparation with a pinned provider compatibility
  profile, private staging, source/content verification, and native lock updates.
- Five-agent MCP copy/move/reviewed mirrors, per-stanza ownership and undo,
  deferred environment bindings, an optional exact-checkout stdio launcher,
  and separately requested MCP initialization checks.
- Cross-project/project-user skill moves and lock-only restoration, guarded
  AGENTS.md/CLAUDE.md symlink/import sharing, optional portable recipes, and
  additive inventory ownership receipts. Native Windows transfer writes remain
  unavailable until private ACL/recovery support is verified.

## [0.2.18] - 2026-09-08

### Fixed

- `dev done` preserves parent/canonical agent sessions and other task workspaces.
  Parent occupancy offers recheck, PR, or cancel. Exact idle/done task-worktree
  pane closures now run only inside the final guarded taskflow Apply and appear
  in its result ledger; final cancellation no longer closes a pane first.
- Herdr cleanup validates first-class workspace identity and foreground program
  snapshots, preserving parent, mixed and other-checkout workspaces even when
  their panes use the task directory. Changed programs or tabs require a fresh
  preview; version-2 coordinator handoffs verify the exact dev caller returns
  to its shell and reject old handoffs.

### Added

- Interactive `dev done` and `dev retire` show workspace/tab/pane identities,
  agent states and foreground program names, PIDs and directories. FF requires
  independent consent to changing files while general programs keep running;
  retirement requires `CLOSE <workspace-id>` to terminate known programs.
  Background jobs are explicitly unobserved. `--yes` and `--close-unknown` do
  not implicitly authorize known program termination or FF program consent.

## [0.2.17] - 2026-09-05

### Added

- Interactive `dev done` can now preserve a dirty canonical integration
  checkout while fast-forwarding: `stash+restore` captures staged, unstaged,
  and non-ignored untracked work under an exact stash OID, restores the index
  and worktree after integration, and drops only that exact stash entry. Dirty
  submodules and nested repositories remain blockers; restore conflicts retain
  the stash and keep the task active with an exact recovery command.

## [0.2.16] - 2026-09-04

### Added

- Interactive `dev done` can now recover from two common fast-forward blockers
  without dropping back to a raw error: it may close freshly revalidated
  non-caller Herdr panes whose agents are still exactly `idle`/`done`, and it
  can show canonical-checkout dirty paths before offering PR handoff, typed
  `DROP` discard, or cancel. Working/blocked/waiting/unknown agents remain
  non-closeable, and canonical discard is a guarded taskflow effect that
  revalidates exact status, HEAD, and occupancy before integration continues.

## [0.2.15] - 2026-09-04

### Added

- Bare interactive `dev done` now follows a successful managed-worktree merge
  with a cleanup wizard that previews covering runtime panes and agent states,
  then offers keep, retire while retaining the branch, or retire and delete the
  freshly contained branch. Caller-owned Herdr workspaces are handed to a new
  exact-pane external coordinator; active agents, mixed workspaces, stale
  authority, and unapproved unknown status still fail closed.
- Source checkouts include `mise.toml` pinning Go 1.26.4, matching the module
  toolchain used by development and CI.

### Changed

- The trusted shell wrapper now carries a narrow post-exit retirement action
  on a private side channel, allowing it to leave the target checkout before a
  fresh `dev retire` without evaluating ordinary command output as shell code.

## [0.2.14] - 2026-09-04

### Added

- REPOS now mirrors TRY's creation workflow: `n` suspends the dashboard into
  the existing clone-aware `dev repo new --handoff stay` wizard, then refreshes
  local TASKS/REPOS/TRY state without contacting remotes. It works even when
  REPOS is empty and is also available from the row action menu. REPOS quick
  note creation moves to `a`; `N` continues to open the notes browser.

## [0.2.13] - 2026-09-04

### Added

- The dashboard now supports cell-motion mouse input: left-click selects rows or
  switches visible tabs, the wheel moves three rows, and right-click opens the
  selected row's existing actions without making a click implicitly open it.
- SKILLS and MCP share a session-only `A` context/all scope toggle and can open
  the selected local configuration in `$VISUAL`/`$EDITOR` or copy its path,
  sanitized summary, and explicitly requested raw file. Raw file copy is bounded
  to 1 MiB but may put credentials and other declarations into the system
  clipboard. A configured `A` tool remains available on other views; capability
  views give the scope toggle precedence.

### Changed

- MCP caps its content-responsive `SERVER` column at 32 cells, keeping transport,
  state, and source columns together instead of pushing them to the far edge of a
  wide terminal.

## [0.2.12] - 2026-09-04

### Changed

- The TUI SKILLS and MCP views are now startup-context-first. From a Git
  checkout they scan only the exact current worktree plus global/user sources,
  matching what an agent launched there can read instead of listing unrelated
  projects. Outside Git they retain the cross-repository inventory and include
  every accepted REPOS target.

## [0.2.11] - 2026-09-04

### Added

- `dev pr list` shows the pull and merge requests you opened and the ones
  awaiting your review, and joins reported head branches to local task and
  checkout health. Account and per-repository surfaces remain explicit;
  personal per-repository queries may call once per requested role, engaged
  repositories bound the default local scope, and `--all-repos` widens it.
  `--actions` and schema-versioned `--json` emit reviewable `gh`/`glab` command
  strings; `dev` prints them and never runs them.
- `dev prompt list|render|run|open` provides a provider-neutral prompt handoff.
  Built-in `pr-triage`, `session-close`, and `workspace-closeout` recipes collect
  deterministic read-only context. `render` prints it, `run` launches a bounded
  batch command with no user stdin (10-minute default), and `open` launches a
  foreground conversation in the current terminal with no default timeout.
  There is no built-in vendor, agent, or launcher, and `dev` never parses the
  reply, loops, mutates lifecycle state, or changes permissions.
- Agent launchers use host-only nested configuration: `[[agent]]` selects a
  unique name/default, while `[agent.run]` and `[agent.open]` independently set
  direct `command` argv or static `shell`, `stdin|file|argv` input, plus optional
  batch timeout/shell-RC policy. `open` rejects stdin and timeout, prompts are never interpolated
  into shell text, and repository `.dev-cli/config.toml` cannot define agents.
- Agent profiles may include an optional description, and `dev prompt agents
  [--json]` exposes a sorted discovery inventory. The stable JSON objects contain
  name/description/default and redacted run/open capability metadata; neither
  output form reveals argv, shell source, executable directories, environment,
  prompt text, or config path.
- `dev sweep --ephemeral-worktrees` adds a schema-version-1, report-before-apply
  cleanup path for Claude Workflow worktrees. A bounded private-metadata adapter
  verifies exact workflow/agent/path/journal linkage without decoding prompts,
  scripts, logs, result bodies, or transcripts; strict V1 liveness, Git/task/
  artifact/runtime/caller checks, ignored-file and recursive-submodule checks,
  and locked fingerprint revalidation all fail closed. Apply is TTY-only with
  per-item confirmation and plain non-force removal. Branches survive by default;
  separately requested deletion needs an explicit unchanged base and safe `-d`.
  Claude Code 2.1.259 does not expose branch/HEAD plus a non-replayable
  registration generation, so its current claims report `provider-git-identity`
  as unknown and remain report-only rather than authorizing path-reuse deletion.

### Changed

- `dev doctor` now reports whether `gh` and `glab` are signed in, not only
  whether they are installed, with the exact login command for each.

### Fixed

- Pull-request `--repo` selectors now constrain both account rows and local
  query targets, and JSON reports the effective scope after non-open account
  requests narrow to local collection. Schema version 1 local joins distinguish
  `expected_branch` from `live_branch`, report checkout existence, worktree
  registration and status availability/errors independently, and include Git
  status only when the expected branch is actually checked out. Fork pull
  requests join against their source repository (resolving GitLab source project
  IDs when needed), canonical/unmanaged/external worktrees join without a task,
  duplicate local clones no longer suppress the remote query, and ambiguous
  same-branch local evidence fails closed instead of choosing a clone. Provider
  host identity is preserved so an enterprise remote is never queried against
  the public forge, partial failures appear in JSON `warnings`, and stale GitHub
  checks are not reported as passing.

## [0.2.10] - 2026-09-04

### Fixed

- REMOTE cloning now stays visibly pending with an animated status, lets `enter`
  clone and stay or `o` clone and open, and waits for a local-only repository
  refresh before marking the checkout as `repo` and making it searchable in
  REPOS. Clone, discovery, and runtime-open failures retain the last known true
  local state instead of reverting to a misleading `not cloned` row.
- The built-in `agent-ready` preset now generates one canonical, explicitly
  incomplete `AGENTS.md` starter with safe working rules, non-fabrication
  guidance, project TODOs, and concrete handoff requirements instead of pointing
  at undocumented checks. Its common ignore block now excludes only SpecStory's
  derived root `statistics.json` while leaving session histories and project
  config trackable; orphan salvage uses the same exact-path rule instead of
  discarding similarly named nested files.

## [0.2.9] - 2026-09-03

### Added

- Bare `dev repo clone` and the interactive `dev start` repository step now
  offer a configurable line picker. Clone candidates come from the existing
  private forge cache without an implicit network refresh; outside a checkout,
  start candidates use fast live discovery and are fully resolved after selection,
  while the in-repository current default remains immediate. `fzf` is the
  default when installed, a built-in Bubble Tea selector is the automatic
  fallback, manual entry and non-TTY behavior remain available, and optional
  Television/fzf compositions over `dev repo remote --cached --json` ship under
  `contrib/`.

## [0.2.8] - 2026-09-03

### Added

- Added the `dev ssh` command family for bounded static OpenSSH alias discovery,
  source-aware `list`/`show`, report-before-apply Include initialization,
  idempotent managed-host setup, fresh login probes, narrow removal, versioned
  JSON, and a six-column TSV selector contract. Setup supports explicit existing
  keys or Ed25519 generation, ProxyJump routes, POSIX and Windows OpenSSH targets,
  config-only/dry-run operation, and opt-in fleet registration after a fresh
  ordinary alias login succeeds.
- Added strict dev-owned fleet fragments beside the primary remote config
  (`remotes.d/ssh-<alias>.toml`, or the directory derived from `--remotes`) and
  `remote_os = "posix"|"windows"`. Windows fleet targets now run allowlisted
  hidden helpers through an encoded PowerShell launcher, with native Windows SSH,
  ACL, reparse-point, key-generation, cancellation, and fleet behavior enforced
  by a required CI gate plus Windows ARM64 compile coverage.

### Changed

- Fleet loading now merges the byte-for-byte user-authored primary
  `remotes.toml` with generated fragments in lexical order, applies defaults
  after the merge, includes `remote_os` in endpoint cache identity, and shows
  generated ownership in `dev fleet config show`. `config edit` continues to
  open only the primary file; `dev ssh setup --fleet` and
  `dev ssh remove --fleet` own generated registrations.

### Security

- OpenSSH remains connection authority and foreign `Host` blocks stay read-only.
  Dev writes only its dedicated `~/.ssh/dev.d/*.conf` namespace, validates
  path/file ownership before replacement, preserves the user's host-key policy,
  disables connection sharing for authentication proofs, and sends only one
  bounded public-key record to fixed remote installers. It never copies private
  keys, supplies passwords or host-key acceptance through `--yes`, removes
  `known_hosts` entries, or revokes/deletes remote authorized keys; interrupted
  installers and later failures are reported as resumable partial or unknown
  outcomes without unsafe rollback claims.

### Fixed

- Windows fleet config and generated-fragment publication now use exact held
  handles for guarded backup and no-replace publication, so validation handles
  do not block replacement and a concurrently created target wins safely.
- Windows SSH staging files now explicitly receive current-user ownership as
  well as a protected DACL, including when an elevated token would otherwise
  default new files to the Administrators group.
- A successful fleet SSH password retry is no longer changed into exit 255
  merely because the process completed without reading the optional askpass
  secret pipe.
- The Zellij runtime no longer fails every session listing when an exited
  session is left in Zellij's namespace. Zellij keeps exited sessions
  resurrectable, and `dump-layout` against one errors with `There is no active
  session!`, which previously turned `dev ls`, `dev doctor` and the TUI runtime
  join into an error. Exited sessions are now excluded from the live view, and
  `dev start` refuses to create over a name an exited session still owns
  instead of silently resurrecting its old layout at the old directory. If a
  live session exits between listing and layout inspection, creation now also
  fails closed rather than falling through to resurrection. Only Zellij's exact
  exited marker is recognized; a live session name containing `EXITED` remains live.
- An unauthenticated `gh` or `glab` no longer surfaces its full command line
  in the TUI REMOTE footer, in `dev repo remote` warnings, or in the cached
  provider status. A rejected credential now reads as, for example,
  ``glab is signed out — run `glab auth login --hostname gitlab.com` ``, with
  the original command and provider output preserved in the wrapped error.
  Rate limits, permission and network failures keep their full diagnostic text,
  because signing in again would not fix them. Classification inspects provider
  stderr rather than argv, so a title or description containing `auth login`
  cannot turn an unrelated failure into a sign-in warning. GitLab probing now honors
  `GLAB_HOST` as well as `GITLAB_HOST`, and reviewer inventory explicitly uses
  account scope instead of GitLab's authored-by-me default.
- Prompt `run`/`open` now resolve the global explicit/default/sole profile and
  requested launcher before recipe collection, never fall back to a different
  profile for a missing mode, and check a non-dry `open` TTY before querying
  forge/runtime evidence. Mode-aware `--agent` completion now honors parsed
  `--config`, sanitized descriptions, prefixes, and invalid-config degradation.
- Prompt handoffs now treat the invoking agent as an existing writer rather
  than excluding its pane, so one agent cannot launch another in the same
  checkout without the shared-checkout override. Batch timeout cancellation
  terminates the launcher process tree rather than leaving a descendant agent
  running after `dev` removes its prompt file.
- Session and workspace prompts now reuse retirement's pane/mixed-workspace and
  agent-status policy, Git branch relation logic, and read-only artifact
  reachability inspection. Missing or failed evidence remains unknown instead
  of being converted into a known blocker or safe zero value.

## [0.2.7] - 2026-09-03

### Added

- Agent skill inventory is now provider-independent and repository-aware. A
  versioned snapshot of the `skills@1.5.23` 77-agent path registry scans the
  current checkout, a selected repository, or every canonical repository plus
  global scope without executing Node; explicit source checks group shared
  Git/ref inputs once and keep local presence/integrity separate from upstream
  freshness.
- `dev mcp list` and a lazy MCP TUI view inventory static declarations for
  Claude Code, Codex, Cursor, Gemini CLI, and OpenCode. Output is scope-qualified,
  never claims runtime health/effective precedence, and strips command arguments,
  environment/header/OAuth values, URL credentials, and indirect file contents.
- Wide TASKS tables now show the repository for each row; compact terminals keep
  the previous layout and the detail pane continues to show the full repo/path.

### Fixed

- Read-only skill listing no longer treats the presence of `npx` as proof that
  the `skills` package is cached. It never runs `npx --no-install skills`, so npm
  cannot resolve a missing package from the registry and cancel the inventory.
- Repository-scoped skill mutations now require a directly installed `skills`
  executable, skip npm-local PATH shims in favor of a later trusted provider,
  validate against the effective canonical repository root, use the canonical
  lock key, reject option-like or source-less lock entries, and serialize provider
  processes across cooperating `dev` invocations. TUI post-update verification
  remains pinned to the confirmed checkout.
- Explicit skill source checks terminate Git option parsing, reject unsafe refs,
  and hash Git tree/blob objects without checking out remote content, so
  `.gitattributes` filters and `core.autocrlf` cannot execute or invent updates.
  Locale-dependent folder hashes with non-ASCII paths remain explicitly
  unverifiable instead of reporting false freshness.
- Native skill/MCP readers now open regular files non-blockingly before bounded
  reads, closing stat/open FIFO races. Target identity preserves explicit linked
  worktree aliases, canonicalizes missing suffixes below symlinks, attributes
  nested Claude projects to the most specific checkout, and no longer attributes
  project-only agents to global skill paths.
- MCP normalization now honors `CLAUDE_CONFIG_DIR`, Claude user/project/local/
  managed approval settings, exact local project paths, documented Gemini and
  Claude transports, provider-specific environment references, and Codex OAuth
  scope/resource facts. Null server members are diagnosed without producing
  phantom rows, and values remain redacted.
- Warning-only SKILLS/MCP diagnostics now keep fresh TUI snapshots instead of
  causing reload loops; visible dependent views resume after REPOS recovers,
  startup checkout identity is cached once, post-update skill reloads are traced,
  and long credential summaries stay within the terminal viewport.

## [0.2.6] - 2026-09-03

### Added

- `dev flow [repo]` adds a preview-labelled, full-screen repository lifecycle
  interface independent of the dashboard. It projects every registered worktree
  plus task-only records, separates persisted HOT/WARM/COLD/DONE intent from
  live local/manual remote evidence, and requires an exact revision-bound plan
  plus action-specific approval before managed lifecycle, unmanaged Adopt/Remove,
  or remote refresh effects. Apply revalidates authority, reports partial steps,
  preserves branches for unmanaged removal, and keeps DONE resources until
  explicit retirement.

### Fixed

- Existing park, resume, completion, retirement, unmanaged worktree removal, and
  sweep paths now share revision-bound taskflow plans instead of independently
  mutating lifecycle state. Git ref probe failures, unobserved runtime or writer
  occupancy, pending artifacts across checkout moves, changed remote/merge
  authority, and fork review results fail closed; successful DONE/MERGED
  completion retains runtime, worktree, and branch resources for explicit
  retirement.
## [0.2.5] - 2026-09-01

### Added

- `dev repo context [repo]` now has an additive schema-v1 `--json` report and an
  explicit `--refresh` path. Local checkout, Git, task, worktree, and runtime facts
  stay live and network-free; optional forge and configured-fleet observations carry
  source, age, freshness, completeness, and collection errors. Remote endpoints are
  structurally sanitized before public output, and readiness remains split by scope
  instead of collapsing unknown evidence into a global safe value. `dev status`
  reuses the same cheap local readiness projection without network probes.
- `dev fleet machine-id <host>` exposes the remote host's non-secret durable machine
  UUID and compares it with the optional `machine_id` pin in `remotes.toml`.
  `dev fleet files [repo-or-path] --to <host>` plans a one-way transfer of explicitly
  allowlisted ignored files and mutates only with `--apply`; both hosts must prove
  every exact path is untracked, ignored, regular, portable, bounded, and bound to the
  same fetch identity, attached branch, and commit; apply additionally requires the
  pinned target machine. Differing target bytes require a separate `--replace`;
  `--yes` never implies replacement.

### Fixed

- Task writes now carry an in-memory revision from read to write, so existing
  lifecycle callers cannot silently overwrite a concurrent process's newer task
  record. Park holds the task transaction through runtime/worktree cleanup, and a
  DONE direct-task ID starts a new compare-and-swap generation. Catalog create,
  update, import, and experiment reconciliation share one
  cross-process transaction lock, while corrupt task records make repository-context
  inventory explicitly incomplete instead of disappearing behind a warning.
- Portable-file retries now recover an interrupted store both before and after the
  first journal write. Source branch/HEAD/fetch identity is revalidated around payload
  reads; target sync/apply and remote aliases share the canonical clone lease. Durable
  publication provenance plus exact digest/mode prevents rollback from deleting a
  foreign identical file or retaining changed permissions. Target discovery errors fail
  closed, nested bare repositories are excluded, post-publication filesystem errors
  remove their own destination, and credential-bearing SCP-like tokens cannot enter
  catalog keys, protocol journals, or repository-context output.
## [0.2.4] - 2026-09-01

### Added

- Stable releases now render and publish `Formula/dev-cli.rb` to
  `daviddwlee84/homebrew-tap`. The release job requires a fine-grained
  `HOMEBREW_TAP_TOKEN`, fails visibly when the distribution update cannot be
  published, and has a manual workflow for retrying or backfilling an existing
  stable release without creating another tag. Homebrew installs remain
  package-manager-owned rather than letting `dev upgrade` overwrite a Cellar
  binary.

### Changed

- `dev upgrade` now delegates directly to the detected Homebrew, Scoop, or
  `go install` owner after confirmation, while standalone binaries retain the
  verified in-place replacement path.
- `dev doctor` now reports the running executable's install owner and resolved
  path, and warns when another `dev` binary on `PATH` could shadow it.

### Fixed

- Rendered-site documentation checks now reuse parsed HTML instead of eagerly
  reparsing the same target for every link.

## [0.2.3] - 2026-09-01

### Added

- The TUI can write an opt-in, versioned performance trace when
  `DEV_TUI_TRACE` names an absolute new file. Relative timings distinguish CLI
  load, initial view construction, requested-tab cache/live snapshots, aggregate
  row counts, producer completion, discarded stale generations, and key-update
  work without recording repository/task/host/tool names, paths, commands, key
  values, URLs, handles, or raw errors. Traces are bounded, private, local-only,
  and written after the alternate screen is restored; activity `stats.db`
  remains unchanged.
- TASKS, REPOS, and TRY now publish independently from one shared local load
  cycle. Each cycle reads task intent, runtime sessions, and repository discovery
  once, shares an eight-slot TASKS/REPOS enrichment limit, and lets FLEET and
  REMOTE reuse the accepted REPOS snapshot instead of rescanning local projects.

### Fixed

- TUI construction and rendering no longer wait for runtime auto-detection,
  project-root discovery, cache decoding, interactive shell tool probes, or the
  passive release refresh. Per-view generations reject late results, cancel
  superseded reads, retain usable rows on refresh failure, and distinguish a
  successful empty result from no result.
- Successful empty forge refreshes now replace obsolete cached repositories;
  fleet cache identity includes the SSH port; forge cache identity includes
  configured GH/GL hosts and Azure targets; GitLab inventory no longer infers its
  host from cwd; canceled refreshes cannot commit cache state; oversized or
  malformed forge/fleet caches are ignored; and cached repository names cannot
  escape `project_root` when cloning.

## [0.2.2] - 2026-08-31

### Added

- `dev start --run '<shell command>'` can dispatch an explicit command to the
  exact root pane returned for a newly created first-class Herdr worktree.
  `--focus` remains an independent opt-in for switching to that workspace;
  reuse, fallback, non-Herdr runtimes, non-worktree modes, and `--json` fail
  closed without guessing another pane.

### Changed

- The dashboard's FLEET view now hides this machine by default because REPOS
  already provides its richer local inventory. Press `a` to include local rows;
  the non-interactive `dev fleet list` contract still includes this machine.

### Fixed

- REMOTE keeps the top navigation bar visible while cached repositories refresh;
  its extra refresh banner is now included in the terminal-height budget.
- TASKS no longer opens a stale artifact directory or the canonical checkout for
  an unavailable worktree task. Missing/unregistered worktrees point to
  `dev sweep`, while a normal COLD worktree task points to explicit `dev resume`.

## [0.2.1] - 2026-08-30

### Added

- `dev repo new` now has a confirmed interactive repository-bootstrap wizard, with
  `dev repo create` as an alias; `dev repo clone` can optionally apply the same setup,
  and `dev repo setup` safely merges preset files into an existing clean checkout.
  A clear Git URL, local Git path, or owner/repository argument to `new`/`create` is
  acquired as a clone, preserving its history and remote. The no-argument wizard
  detects the same references. Its default-no “Customize preset and template options?”
  gate keeps the normal `agent-ready` path short while still exposing every detailed
  question on request.
  Presets live in versioned `scaffolds.toml`, support typed inputs, safe templates,
  phased hooks, project skills with setup entrypoints, optional GitHub/GitLab
  publication, and explicit stay/cd/runtime/start handoffs. The two recommended
  agent skills use reviewed built-in project initializers instead of executing
  newly downloaded setup code. Skills with the same source and agent targets are
  installed in one provider invocation; the history initializer also adds
  `.specstory/.gitignore` rules for machine-local identity/statistics while keeping
  session history trackable; existing custom content is preserved and missing managed
  rules are appended.
- `dev repo new` can seed a new Git history from a safe snapshot of a local directory,
  local repository, Git URL, or owner/repository reference. `--template-ref` selects a
  branch, tag, or commit and `--template-subdir` selects one confined folder; preset
  `template`, `template_ref`, and `template_subdir` fields support catalog repositories
  containing several starters. Source `.git` metadata is excluded, and symlinks,
  special files, and path traversal are rejected. Plans redact URL userinfo, preview
  selected paths, and warn when a local live snapshot is not pinned to a commit.
- Repository bootstrap now has `--check-in <auto|commit|stage|none>`. `stage` leaves
  generated changes staged for review and seeds lazygit's worktree-local pending
  message as a best-effort convenience for lowercase `c`; staged setup cannot be
  published, and the `start` handoff still requires committed setup. Presets can set
  `initial_check_in`, and project setup defaults can set `repo.setup.check_in`. A draft
  write failure is a warning after staging succeeds; it never rolls the index back.
- TTY text prompts in the repository, task-start, and finish wizards now use an inline
  editor with cursor movement, Home/End, Delete/Backspace, and Esc/Ctrl-C cancellation
  instead of inserting raw arrow-key escape sequences. Buffered non-TTY input retains
  its script/test behavior.
- Repositories may commit allowlisted `.dev-cli/config.toml` and
  `.dev-cli/scaffolds.toml` overrides. Host paths/runtime/state remain global, while
  executable project configuration is content-hash trusted locally before it can run;
  legacy `.dev.toml` worktree settings remain compatible.

- Releases now publish `windows/amd64` and `windows/arm64` `.zip` archives alongside the
  Unix `.tar.gz` set, all covered by `SHA256SUMS`. `dev` builds and runs on Windows; core
  repository, task and worktree commands work. There is no tmux, Zellij or Herdr there, so
  the runtime backend is always `none`, and `dev fleet open` starts a child shell rather than
  replacing the process. Shell integration is `dev shell-init powershell`, which passes the
  directory back through a `DEV_SHELL_CD_FILE` temp file since Windows cannot inherit
  file descriptor 3. CI now includes `windows-latest` (build, `go vet` and `skill sync --check`
  are enforced; the domain test suites run advisory-only until each POSIX assumption is guarded).
- `dev upgrade` downloads the newest release for this platform, verifies it against the
  release `SHA256SUMS`, and replaces the running binary with an atomic rename (Windows moves
  the live `.exe` aside and sweeps it on the next run). It defers to Homebrew, Scoop or
  `go install` when one of them owns the file. `dev upgrade --check` reports without changing
  anything.
- An interactive `dev` command prints one dim "newer release available" line at most once a
  day, read only from the day-old release cache — it never blocks on the network, and a
  best-effort background refresh keeps that cache warm. `[update] check = false` in
  `config.toml` (or `DEV_NO_UPDATE_CHECK`) disables it. `dev version --check` gained a
  `dev upgrade` hint and a `scoop update` hint on Windows.
- A Scoop manifest (`packaging/scoop/dev-cli.json`) with `checkver`/`autoupdate`. The release
  workflow refreshes its version and hashes, attaches it to the GitHub release, and pushes it
  to the bucket repo when `SCOOP_BUCKET_TOKEN` is configured.

## [0.2.0] - 2026-08-29

### Added

- Each command family's help carries an ASCII orientation diagram, and every command whose
  workflow has a quick-reference page ends its help with `See also: dev help <topic>`.
  `dev help <command>` now resolves a command name or alias to its topic, so `dev help wt`
  reaches the worktrees page instead of failing.
- `dev help tries` and `dev help skills` quick-reference pages.
- `dev version`, reporting whether this build is a published release or some number of commits
  past one, with an opt-in `--check` that asks GitHub for the newest release and caches the answer
  for a day. `dev doctor` reports the running version too; neither `dev --version` nor `dev doctor`
  touches the network.
- Releases publish `darwin/arm64`, `darwin/amd64`, `linux/amd64` and `linux/arm64` archives with a
  `SHA256SUMS` file, and take their notes from the matching `CHANGELOG.md` section. Previously a
  release published nothing but a GitHub release object with generated notes, so the only way to
  install `dev` was to build it.
- `e` in the dashboard's FLEET view edits `remotes.toml` — the file that view is about — instead of
  dev's own `config.toml`, reparsing it on return and refreshing the fleet only when it is valid.
- Semantic color now covers every human-readable surface. `dev fleet`, `dev skill`, `dev note`,
  `dev artifact`, `dev retire`, `dev park`, `dev resume`, `dev wt` and the `dev sweep` report were
  rendered entirely without it; fleet host state, skill update state and artifact intent state each
  gained a colorizer alongside the existing Git-status and task-state ones.
- `dev journal` and `dev summary` style their Markdown the way `dev help <topic>` does, and command
  help colors command names and flag specs rather than only its section headings.
- `--color` reaches the interactive dashboard, so `dev --color never` (and `NO_COLOR`, and
  `TERM=dumb`) render it without color.
- `dev sweep` reaps a task whose repository directory is gone. Such a record was unreachable by
  every command in the binary, because `done`, `resume`, `park` and `retire` all resolve the
  repository first, and neither existing reap rule covered it. A live runtime session rules the
  suggestion out, and reaping drops only dev's record of intent.
- `dev sweep` reports a task-recorded checkout that Git does not register and that holds nothing but
  agent artifact directories — the residue of a worktree removed while its transcript writer was
  still running. It offers removal only once every file inside is byte-identical to one the
  repository already has; anything else is reported as salvage work and never removed.
- `dev sweep` acts on a cold task whose worktree is still on disk, drift inventory has always
  computed for `dev ls` and the dashboard but sweep never consulted.

### Fixed

- An unknown command is reported instead of discarded. `dev` sets cobra's `SilenceErrors` and
  then also skipped printing any error beginning with `unknown command`, so `dev bogus` wrote
  nothing to either stream and exited 1. The message, cobra's suggestions, and a pointer to
  `--help` are now printed.
- A stray argument to a command family is an error. `dev wt bogus` printed `dev wt` help and
  exited 0, silently dropping the argument, because a family node has no `Run` of its own.
- Argument-count and flag errors print the failing command's usage block instead of one bare line.
- Removed the unparsed YAML frontmatter from the `retirement` help topic; `dev help` has no
  frontmatter handling, so those keys never affected anything.
- `dev retire <path>` reaps the matching task record. Only the by-task form set the task identity,
  so retiring the same checkout by path left the record behind.

## [0.1.11] - 2026-08-29

### Added

- `dev sweep` detects a branch-backed task whose branch Git no longer has — unfinishable by `done`,
  `resume`, or `retire` — and offers to reap the record.
- `dev artifact discard <intent> --yes` records that an armed handoff can never be finalized, so an
  intent whose transcript was never written, or whose HEAD is gone after a rebase, stops blocking
  integration and retirement. It refuses an intent that is still armed.

### Fixed

- Retirement no longer treats the `REBASE_HEAD` file Git leaves behind after a *completed* rebase as
  an in-progress operation, which had permanently blocked `dev retire` and
  `dev sweep --merged-worktrees` for any worktree that had ever been rebased.
- Development builds derive `--version` only from `vMAJOR.MINOR.PATCH` tags, so an unrelated tag in
  the repository can no longer be reported as the CLI version.

## [0.1.10] - 2026-08-29

### Added

- `dev journal` Markdown/JSON reports over calendar-day ranges, with author,
  repository, granularity, truncation and optional Git diff metrics controls.
- `dev summary` machine-wide Markdown/JSON snapshots with adaptive detail,
  attention filtering, recent commits, runtime controls and optional sizes.
- Fully paginated forge inventory with visibility filtering and a versioned,
  cache-first stale-while-revalidate REMOTE experience.

### Fixed

- Activity sampling now attributes sessions running in linked worktrees outside
  the canonical repository path.

## [0.1.9] - 2026-08-29

### Added

- Agent-safe retirement: `dev retire` closes covering runtime sessions and removes a linked worktree
  only from outside it, refusing active agents, mixed-purpose workspaces, dirty state, and in-progress
  Git operations; `dev sweep --merged-worktrees` reports and retires task-tracked and unmanaged
  worktrees whose branches are contained in the base.
- `dev prepare` and `dev artifact` arm and finalize exact agent transcripts after their writer exits,
  and `dev git uncommit/recommit/pull-rebase/amend-all/setup` add guarded Git transactions.
- `dev done --merged --base-ref <ref>` verifies a branch merged outside dev, with `--confirm-squash`
  as the explicit operator attestation for squash merges.

### Fixed

- `dev done` no longer closes the runtime, removes the worktree, or deletes the branch; it records
  MERGED and hands cleanup to `dev retire`, so a process can never delete the worktree it is running in.

## [0.1.8] - 2026-08-29

### Added

- An agent skill manager: `dev skill list/add/update` inventories project and global agent skills
  with their agents, sources, and update state, backed by a SKILLS dashboard view and a `dev doctor`
  check for the skill provider.

## [0.1.7] - 2026-08-29

### Added

- A remote repository fleet: `dev fleet list/status/sync/open` and `dev fleet config` inventory
  repositories, tasks, and live runtime state across SSH-reachable machines running their own `dev`,
  with a FLEET dashboard view, per-host degradation states, and a regenerable `fleet` cache.

## [0.1.6] - 2026-08-29

### Added

- An interactive `dev done` finish wizard that analyzes a dirty checkout against the base and offers
  commit, discard, or cancel, plus a `--dirty auto|fail|commit|discard` policy with `-m/--message`
  and `-y/--yes` for non-interactive callers.
- Semantic color for human-readable output, controlled by a global `--color auto|always|never` and
  disabled automatically for `NO_COLOR`, `TERM=dumb`, non-TTY writers, and `--json`.

## [0.1.5] - 2026-08-28

### Added

- Catalog-backed repository quick notes with durable Markdown storage, rebuildable full-text search, CLI commands, and TUI add/browse workflows.

## [0.1.4] - 2026-08-28

### Added

- Shared ASCII workflow orientation in `dev --help` and `dev help`, plus bilingual Mermaid diagrams for the full change-stream loop and lifecycle states.

## [0.1.3] - 2026-08-28

### Added

- Azure DevOps Services repository inventory, search, cloning, and opt-in forge configuration.

### Fixed

- Corrected command/config documentation to remove the unsupported `dev wt plan --json` example, include Azure forge configuration, and describe shell navigation without implying ordinary command output is evaluated.
- Corrected bundled skill reference coverage and agent-rule numbering.

## [0.1.2] - 2026-08-28

### Added

- A bilingual English/Traditional Chinese MkDocs knowledge site with strict source/site checks and GitHub Pages deployment.

## [0.1.1] - 2026-08-28

### Added

- Agent-ready repository context output, TUI copy actions, and an expanded worktree tree with per-checkout state.
- Exact-pane, fail-closed safeguards for launching parallel agents in newly created Herdr worktrees.
- An interactive, context-aware `dev start` wizard for managed task creation.
- Runtime session activation so opened or reused task surfaces can be focused or attached.

### Fixed

- Focused starts now activate their runtime session after the interactive wizard completes.

## [0.1.0] - 2026-08-28

### Added

- The HOT/WARM/COLD/DONE task lifecycle with direct, branch-only, and managed-worktree checkout modes.
- A TASKS/REPOS/TRY/REMOTE terminal dashboard backed by the same services as the non-interactive CLI.
- Try catalog identity, personal metadata, archive/restore, graduation, and guarded filesystem transitions.
- Rich Git inventory for upstream divergence, conflicts, staged, unstaged, and untracked paths.
- Managed worktree placement and provisioning with explicit ignored-file handling and per-ecosystem dependency strategies.
- Repository discovery, remote-risk inspection, logical size accounting, and durable activity statistics.
- Recursive machine bootstrap with non-destructive symlink indexing and guarded physical move plans.
- Adoption of existing worktrees, runtime sessions, and unmerged branches into the task registry.
- Managed `.gitignore` generation from GitHub templates plus project-local sections.
- XDG-based configurable repository, worktree, task, catalog, cache, and runtime layouts.
- An embedded and installable `dev-cli` agent skill with a generated command reference checked in CI.
- Homebrew, Go, and source installation paths, shell completion, and directory-changing shell integration.

<!-- 0.1.1 through 0.1.11 were tagged retroactively on 2026-08-29 from an already-linear history:
     the features had landed on main one branch at a time but were never released. Each tag sits on
     that feature's last commit, so the CHANGELOG at those commits still lists everything under
     [Unreleased]; this file at HEAD is the accurate record. -->

[Unreleased]: https://github.com/daviddwlee84/dev-cli/compare/v0.3.11...HEAD
[0.3.11]: https://github.com/daviddwlee84/dev-cli/compare/v0.3.10...v0.3.11
[0.3.10]: https://github.com/daviddwlee84/dev-cli/compare/v0.3.9...v0.3.10
[0.3.9]: https://github.com/daviddwlee84/dev-cli/compare/v0.3.8...v0.3.9
[0.3.8]: https://github.com/daviddwlee84/dev-cli/compare/v0.3.7...v0.3.8
[0.3.7]: https://github.com/daviddwlee84/dev-cli/compare/v0.3.6...v0.3.7
[0.3.6]: https://github.com/daviddwlee84/dev-cli/compare/v0.3.5...v0.3.6
[0.3.5]: https://github.com/daviddwlee84/dev-cli/compare/v0.3.4...v0.3.5
[0.3.4]: https://github.com/daviddwlee84/dev-cli/compare/v0.3.3...v0.3.4
[0.3.3]: https://github.com/daviddwlee84/dev-cli/compare/v0.3.2...v0.3.3
[0.3.2]: https://github.com/daviddwlee84/dev-cli/compare/v0.3.1...v0.3.2
[0.3.1]: https://github.com/daviddwlee84/dev-cli/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.44...v0.3.0
[0.2.44]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.43...v0.2.44
[0.2.43]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.42...v0.2.43
[0.2.42]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.41...v0.2.42
[0.2.41]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.40...v0.2.41
[0.2.40]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.39...v0.2.40
[0.2.39]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.38...v0.2.39
[0.2.38]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.37...v0.2.38
[0.2.37]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.36...v0.2.37
[0.2.36]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.35...v0.2.36
[0.2.35]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.34...v0.2.35
[0.2.34]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.33...v0.2.34
[0.2.33]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.32...v0.2.33
[0.2.32]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.31...v0.2.32
[0.2.31]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.30...v0.2.31
[0.2.30]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.29...v0.2.30
[0.2.29]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.28...v0.2.29
[0.2.28]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.27...v0.2.28
[0.2.27]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.26...v0.2.27
[0.2.26]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.25...v0.2.26
[0.2.25]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.24...v0.2.25
[0.2.24]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.23...v0.2.24
[0.2.23]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.22...v0.2.23
[0.2.22]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.21...v0.2.22
[0.2.21]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.20...v0.2.21
[0.2.20]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.19...v0.2.20
[0.2.19]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.18...v0.2.19
[0.2.18]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.17...v0.2.18
[0.2.17]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.16...v0.2.17
[0.2.16]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.15...v0.2.16
[0.2.15]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.14...v0.2.15
[0.2.14]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.13...v0.2.14
[0.2.13]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.12...v0.2.13
[0.2.12]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.11...v0.2.12
[0.2.11]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.10...v0.2.11
[0.2.10]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.9...v0.2.10
[0.2.9]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.8...v0.2.9
[0.2.8]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.7...v0.2.8
[0.2.7]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.6...v0.2.7
[0.2.6]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.5...v0.2.6
[0.2.5]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.4...v0.2.5
[0.2.4]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.3...v0.2.4
[0.2.3]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.2...v0.2.3
[0.2.2]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.1...v0.2.2
[0.2.1]: https://github.com/daviddwlee84/dev-cli/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/daviddwlee84/dev-cli/compare/v0.1.11...v0.2.0
[0.1.11]: https://github.com/daviddwlee84/dev-cli/compare/v0.1.10...v0.1.11
[0.1.10]: https://github.com/daviddwlee84/dev-cli/compare/v0.1.9...v0.1.10
[0.1.9]: https://github.com/daviddwlee84/dev-cli/compare/v0.1.8...v0.1.9
[0.1.8]: https://github.com/daviddwlee84/dev-cli/compare/v0.1.7...v0.1.8
[0.1.7]: https://github.com/daviddwlee84/dev-cli/compare/v0.1.6...v0.1.7
[0.1.6]: https://github.com/daviddwlee84/dev-cli/compare/v0.1.5...v0.1.6
[0.1.5]: https://github.com/daviddwlee84/dev-cli/compare/v0.1.4...v0.1.5
[0.1.4]: https://github.com/daviddwlee84/dev-cli/compare/v0.1.3...v0.1.4
[0.1.3]: https://github.com/daviddwlee84/dev-cli/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/daviddwlee84/dev-cli/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/daviddwlee84/dev-cli/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/daviddwlee84/dev-cli/releases/tag/v0.1.0
