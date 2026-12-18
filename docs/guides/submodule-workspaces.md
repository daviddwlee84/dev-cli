---
description: Initialize complete submodule workspaces, select task branches, and retire child repositories before their parent.
authority: project
status: evolving
verified_on: 2026-11-13
tested_with: Git 2.55.0
---

# Submodule workspaces

A superproject records commit IDs for its submodules. A complete workspace
contains the outer worktree and an independent checkout of each child repository.
It does not copy uncommitted work from the original checkout.

## Find the development entry in a portable catalog

Keep `catalog.yaml` in a private repository. List roots, not their children:

```yaml
schema_version: 1
superprojects:
  - repo: github.com/example/tools-hub
standalone:
  - repo: github.com/example/utility
```

```bash
dev repo tree --catalog catalog.yaml
dev repo tree --catalog catalog.yaml --json
```

Use unique `host/owner/repo` keys (subgroups allowed). Only local scan roots
and their `origin` identities are matched. Multiple independent copies are
`ambiguous`; no checkout is picked, initialized or fetched. Each level reads
its own index, not a remote or pinned revision snapshot. `x-policy`, `x-tier`
and `x-role` are display hints. `expanded: false` means descendants have not
been fully inspected, not that none exist.

`dev repo list --submodules` lists initialized rows only. For current checkout
state and child worktrees, use `dev git submodule status`.

## Add a repository as a submodule

```bash
dev git submodule add                           # source/path/mode wizard
dev git submodule add owner/library libs/library --dry-run --json
dev git submodule add owner/library libs/library --checkout=pinned --ref=v1.2.0 --yes
dev repo add-as-submodule owner/library libs/library --checkout=default-branch --yes
```

`source` may be an exact known name, `owner/name`, or a network Git URL.
The picker merges known local remotes and the existing private forge cache;
it never refreshes providers implicitly. Ambiguous names need selection or an
exact URL. Local repositories supply a remote URL, not their working files or
local object store. Local-only sources, credential-bearing URLs and adoption of
existing directories are not supported. Use `dev repo remote --refresh` explicitly
when the cached inventory needs updating.

The parent is the nearest checkout containing cwd, including a linked worktree
or a submodule; `--parent PATH` selects another exact checkout. Paths are relative
to that checkout's root, defaulting to the source name. A path crossing an existing
child repo is rejected: select that child as the parent instead. The parent must
have a commit and be on a branch. Existing targets/stores, symlinks, conflicts,
in-progress Git operations and modified `.gitmodules` block addition; unrelated
staged/dirty work is preserved. Filters/encodings on `.gitmodules` are unsupported.

The wizard offers `pinned` and `default-branch`; non-interactive default is
`pinned`. `--ref` selects a fetched commit/tag/branch only in pinned mode;
otherwise the new clone's actual default branch determines the commit. Default-
branch mode creates a tracking branch without assuming its name is `main`.
Both modes stage a fixed gitlink. This is not an `update --remote` policy and
does not change future clone/worktree initialization or create task-member intent.
Use `dev git submodule develop` separately when the child belongs to a managed task.

`--submodules=recursive|none` overrides the parent's effective initialization
policy for the new child's descendants only. Addition stages `.gitmodules` and
the new gitlink, never commits, pushes, creates a runtime, or changes other
checkouts' shared submodule configuration. Non-interactive mutation needs a source
and `--yes`; `--json` never prompts. `--dry-run` neither writes nor connects and
marks unresolved refs as pending rather than claiming a verified commit.

JSON includes `operation`, `parent`, `source`, relative `path`, `checkout`,
optional `ref`, `submodules`, `phase`, `git_dir`, optional `head`/`branch`,
`staged`, and optional `warnings`. Phases distinguish `planned`, `not-added`,
`clone-incomplete`, `cloned`, `added-unstaged`, `added`,
`initialization-incomplete`, and `complete`; failures exit nonzero while still
reporting any partial result. A failed clone/ref/staging step may retain files
and metadata. Inspect the exact paths, finish metadata/staging manually where
needed, and use `dev git submodule init` inside the new child to retry missing
descendants. Do not rerun add over existing paths, force-delete partial clones,
or use the retirement-only `recover` command for an interrupted addition.

REPOS/REMOTE `y u` copies a network clone URL; REPOS uses the selected checkout's
origin (or asks among remaining remotes), REMOTE uses CloneURL then SSHURL.
It never copies the browser URL as a substitute or fetches to resolve one.

## Initialize and develop

```bash
dev repo clone owner/dotfiles-all
dev work start dotfiles-all --task platform-change --base main \
  --submodule dotfiles --submodule dotfiles-windows
# In the new managed worktree:
dev git submodule status
dev git submodule develop another/module --submodule-base another/module=origin/main
```

Clone and worktree creation initialize recursively by default. Each child starts
at the parent's gitlink in detached HEAD; that is the reproducible starting
point, not an error. Selected children get the outer task's branch name at that
same commit. Existing branches are not overwritten or silently adopted. Direct
and branch-only task modes do not automatically switch child branches.

```toml
[submodules]
init = "recursive" # or "none"
develop = ["dotfiles", "dotfiles-windows"]
```

The global config and `.dev-cli/config.toml` support these settings. Explicit
flags/wizard choices override project settings, which override global settings.
The clone's project settings are read after acquiring the outer repository.
`--submodules=none` skips initialization. `--no-provision` skips dependency setup,
not Git initialization. No child is automatically advanced to the latest main.

A child whose `.gitmodules` entry declares `update = none` is on demand:
recursive initialization (clone, worktree creation, `dev git submodule init`)
leaves it uninitialized, as plain `git submodule update --init` does, and
`status` marks it. Selecting it with `dev work start --submodule PATH` or
`dev git submodule develop PATH` initializes it at its gitlink. An absent
on-demand child has nothing local to publish, so it does not block parking or
completion; a populated directory at its path remains an unknown blocker.
The trade-off: dev cannot check that such a child's recorded gitlink exists on
its remote, so a gitlink changed without a local checkout (for example with
`git update-index`) is not caught before publication.

`dev git submodule init --dry-run` inspects locally. Without `--dry-run`, it fills
missing checkouts and may contact their configured sources. It preserves existing
checkout HEADs and dirty content; a nonempty uninitialized directory is blocked.
Initialization failure retains partial results, reports a failure, and prevents
runtime handoff/agent dispatch. Retry initialization before continuing setup.

## Superproject-workspace child and task worktrees

The `superproject-workspace` agent skill manages the same kind of superproject
differently: it never opens a worktree of the outer repository, and opens
worktrees *of the children* from the canonical checkout instead:

| Kind | Path |
|---|---|
| Single child | `<worktree-root>/<child-path>/<branch-slug>` |
| Cross-repo task | `<worktree-root>/_tasks/<task>/<child-path>` |

**Use one model per task.** Either use dev's full outer worktree (`dev work
start --submodule PATH`) and work on the child branch in place, without extra
child worktrees, or open child/task worktrees with the skill from the canonical
checkout. A child initialized inside a dev outer worktree keeps its Git store
under `<super>/.git/worktrees/<id>/modules/<child>`; child worktrees registered
there are orphaned (`fatal: not a git repository`) when the outer worktree is
removed. The skill refuses to create them; dev blocks retirement while they exist.

`<worktree-root>` defaults to `.worktrees` inside the superproject, which
contradicts dev's rule that managed worktrees stay outside repositories. Move
it per clone, outside the repository:

```bash
git config --local superproject.worktreeRoot ~/Worktrees/my-superproject
```

A tracked `.superproject` `[workspace] worktree-root` applies to every clone;
the local setting wins over it.

dev detects the convention from `x-policy` keys in `.gitmodules` or a
`.superproject` file at the checkout root. `dev git submodule status` then
prints the effective worktree root (and a hint when it is inside the
repository) and lists every additional worktree of each child. Worktrees under
the root are labelled as superproject-workspace child or task worktrees, with
the skill command that closes them (`task close <task>` or `worktree remove
<child> <branch>`). `--json` adds `convention` (`detected`, `sources`,
`worktree_root`, `worktree_root_source`, `worktree_root_inside_repository`) and
`child_worktrees` (`submodule`, `name`, `path`, `branch`, `head`, `store`,
`convention_managed`, `layout`, `task`, `guidance`) to the existing object.
`store` is `canonical` for `<super>/.git/modules/...` or `outer-worktree` for
a store that dies with a linked outer worktree. Recursive cleanup still blocks
on any additional child worktree, and its message carries the same label and
command. dev never creates, closes or removes these worktrees itself.

## Integrate from the inside out

For a cross-platform change, commit, integrate and push each affected child
first. Then stage the matching gitlinks together and commit the outer change.
For `dotfiles-all`, a change affecting both platforms gets one outer pointer
commit containing both gitlinks and matching cross-repository documentation.

The manager verifies prerequisites; it does not automatically commit, push or
merge child work. Outer `--push` is not a recursive child push. Gitlink updates
and conflict resolution remain explicit.

`dev status`, `dev repo context`, `dev work list --json`, and repository UI evidence
include submodule state. `dev git submodule status --json` exposes the complete local
graph. Uninitialized, unavailable and failed observations never mean clean.
These reads do not fetch or query remotes.

Repository discovery never descends into a repository, so `dev repo list` shows
a superproject as one row. Add `--submodules` to list every initialized child
checkout (nested superprojects included) as its own row, categorized as
`<superproject>/<parent dirs>`; it combines with `--dirty`, `--local-only` and
the other filters, and `--json` rows gain `superproject` and `submodule_path`.
Uninitialized children are omitted rather than reported as clean.

```bash
dev repo list --submodules --dirty
dev repo list --submodules --local-only --json
```

## Park and retire

Run cleanup outside the target checkout and its runtime:

```bash
dev work park platform-change --cold --push --recursive
dev work resume platform-change --fetch
# After the outer task has been integrated:
dev work retire platform-change --recursive
dev work sweep --merged-worktrees --recursive # report first
```

Cold requires committed, pushed, reconstructible work, but not integration.
Retire additionally proves selected children are integrated into their recorded
base. Workspace-member intent is versioned separately from task TOML and is
used to reconstruct selected branches at the gitlinks when resuming.

`--recursive` authorizes disposal of the workspace's independent child clones,
including private refs and objects. It remains required for linked-worktree
removal even when every gitlink is empty. The outer branch stays unless
separately requested; canonical and shared repositories are never disposed.
`--force` cannot bypass child checks. `dev repo flow` offers explicit recursive managed
and unmanaged checkout actions; the done cleanup wizard asks about child disposal.

For linked-worktree removal only, a never-initialized or fully empty gitlink can
be proved empty locally: its child path is absent or truly empty and there is no
retained child Git store. Such a child needs no initialization, download, remote
recovery proof or push merely to remove the outer checkout. This does not change
clone/worktree initialization defaults or child publication requirements.
Deinitialized retained data, orphan Git stores, local or ignored files, unexpected
`.git` entries, symlinks/reparse points, external ownership and incomplete
observations block this empty-child path.

Physical emptiness is not removal permission. Manually deleting a tracked gitlink
directory makes the parent dirty, blocking ordinary non-force removal before
admin pruning. Cleanup never silently creates or restores empty placeholders to
bypass this guard. A never-initialized, Git-created empty directory can pass these
checks; an absent child alone does not prove the parent safe to remove.

Empty children still have ownership guards. Task and artifact claims are checked
by child path, not by Git discovery that could inherit the parent repository.
Any matching non-discarded artifact intent, including a finalized one, blocks
empty-child removal conservatively; discarded records still participate in plan
authority. Layout changes, child initialization or new claims invalidate the
reviewed plan.

Before disposing an initialized child clone, dev compares it with fresh refs from
its declared recovery origin using an isolated fetch. A configured origin or
ahead=0 alone is not proof. Unpublished refs, local-only reflog/unreachable objects,
stash, dirty/untracked/ignored content, unfinished artifacts, other task claims,
runtime activity, and additional child worktrees block cleanup. Filtered/LFS
data, sparse/partial layouts and private Git configuration or files without a
complete preservation proof also block. `objects/info/alternates` remains an
intentional blocker; the empty-child exception does not relax real-store recovery.

The child origin must match its declared source. Remote failure or changing refs
halts cleanup. Raw Git/external writers and later remote history deletion remain
outside dev's cooperative locking and run-local proof guarantees.

## Interrupted cleanup

Initialized children are staged from deepest to shallowest into a private
temporary area on the same filesystem, including in mixed empty/initialized
workspaces. Only empty modules admin scaffolding in the exact reviewed layout
may be pruned under the existing locks. Directory identity and emptiness are
revalidated immediately before native directory-only removal; empty checkout
directories stay for ordinary non-force `git worktree remove`. This is not a
force-removal or recursive file-deletion workaround, and general worktree safety
guards remain. The workflow does not use `submodule deinit` to rewrite shared
superproject settings.

Partial admin-pruning failures are reported; they never count as task retirement
success. Real child stores retain their journals and rollback behavior.
Each move has a synced journal. A failed outer removal restores original child
paths when they remain unclaimed. An interruption or reused path retains the
quarantine and reports its exact `journal.json`:

```bash
dev git submodule recover /exact/.dev-submodule-retirement-ID/journal.json --dry-run
dev git submodule recover /exact/.dev-submodule-retirement-ID/journal.json
```

Recovery restores rather than reusing an old proof to delete data. A removed
outer checkout can be reconstructed only when its retained branch still matches
the recorded commit. Reused or nonempty restore paths block restoration. Rerun
the ordinary recursive cleanup after recovery for a fresh plan and remote proof.

Refresh shell integration after upgrading to use recursive post-done handoff.
Older wrappers reject the new recursive action instead of guessing its meaning.
