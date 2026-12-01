# Repository bootstrap

Create, clone, or initialize a repository from any directory.

`dev repo cd <repo>` is the shell-only form of `dev repo open <repo> --runtime none`.
It uses the same repository resolution and completion, without opening a runtime.
With the shell wrapper installed it changes the calling shell's directory;
otherwise it prints a quoted `cd` command. See `dev self shell-init --help`.
Without an argument, or with an ambiguous reference, both commands open the
configured fuzzy picker on an interactive terminal. Completion also matches a
unique bare repository name, e.g. `dev repo open 3d-<TAB>` for
`Personal/3d-printing`.

Clones initialize submodules recursively at gitlinks by default; they do not
advance children to main. Use `--submodules=none` or `[submodules].init = "none"`
to opt out. Initialization failure retains the clone without runtime handoff;
`dev git submodule init` retries missing children.

```bash
dev repo new                         # interactive wizard
dev repo create api                  # minimal scripted creation
dev repo new api --template owner/starter --check-in=stage
dev repo clone owner/api             # clone, optionally set up
dev repo clone owner/api --fork      # personal GitHub fork, latest source checkout
dev repo fork . --dry-run            # preview fork remotes for an existing checkout
dev repo setup . --preset agent-ready --check-in=stage
```

`repo new NAME` preserves the minimal contract: create the configured
`project_root[/category]/NAME`, initialize `main`, write README, and make an
initial commit. A bare `repo new` opens the richer wizard. `create` is an alias.
When the argument is clearly a Git URL, local Git path, or `owner/name`, both
`new` and `create` route to clone automatically and preserve source history and
its remote. Template and upstream-creation flags are rejected on this route;
use explicit `repo clone` when the operation should be unmistakable.
`repo setup` repeat-safely merges native initializers and preset files; custom
hooks and skill setup must provide their own idempotency. `--dry-run` does not
mutate the target repository.

The dashboard reuses this flow rather than maintaining a second repository
creator. In REPOS, `n` suspends the TUI into `dev repo new --handoff stay`; when
the wizard returns successfully, the dashboard refreshes local inventory only.

After choosing a preset, the wizard offers language/tool components and their
optional skills, then asks whether to customize template and detailed options.
Declining accepts the remaining README/gitignore/license/Claude/AGENTS defaults. The gate defaults
to yes when customization flags were supplied or a preset has a required input
without a default. Existing-repository setup uses the same condensed gate.

When both stdin and stdout are terminals, wizard text fields use an inline
editor: left/right, Home/End, Backspace and Delete edit the current value
instead of inserting terminal escape bytes such as `^[[C`. Esc or Ctrl-C
cancels the prompt. Piped input retains the line-oriented interface used by
scripts and tests; a bracketed default remains a hint accepted with Enter.

Bare `repo clone` selects exact clone URLs from the existing private forge cache,
with a manual source item for URLs, paths, and `owner/name`. It accepts stale or
incomplete candidates with a warning but never performs an implicit network
refresh; use `dev repo remote --refresh` deliberately. Outside a checkout, bare
`dev work start` selects a local repository from fast live discovery and fully
resolves it afterward; the in-repository path keeps its immediate current default.
The configured selector defaults to `fzf`, falls back to dev's built-in picker
when absent, and can be forced built-in with `[picker] command = []`.

## Personal GitHub forks

`repo clone OWNER/REPO --fork` creates or reuses a verified fork in the
authenticated `gh` user's personal account, clones the current source, and sets
`origin` to the fork and `upstream` to the source. It does not clone a stale fork
head. Ordinary clone behavior is unchanged; forking does not implicitly run setup.

`repo fork [repo-or-path]` connects an existing checkout to the same layout.
Source discovery prefers `upstream`, then `origin`; `--source-remote NAME`
chooses explicitly. Native remote renames preserve branch pull target identity.
Default pushes use `origin`, and branch `pushRemote` overrides aimed at the source
are redirected to the fork. Conflicting remotes and unrelated explicit push
targets are rejected rather than replaced.

Both commands support `--dry-run`, `--json`, and `--yes`. Dry-run reads local and
GitHub state without changes; non-interactive mutation requires `--yes`.
Neither command pushes or opens a PR. If a later step fails, the result reports
completed steps and retains any created fork, checkout, and configuration.

## Templates and check-in

To add a dependency inside a repository, use `dev git submodule add [source] [path]`
or `dev repo add-as-submodule`, not `repo clone`. The source picker combines
known local remotes and cached forge repositories. The wizard offers pinned or
remote-default-branch checkout; non-interactive default is pinned. Optional
`--ref` is pinned-only, `--parent` selects an exact checkout, and `--submodules`
controls descendants. Preview with `--dry-run`; non-interactive mutation requires
`--yes`. Only `.gitmodules` and the new gitlink are staged. Existing targets,
dirty `.gitmodules`, conflicts and unsafe paths block addition. Failures retain
partial clones and report their phase; inspect them instead of force deleting.
REPOS/REMOTE `y u` copies a clone URL without fetching.

`repo new` can seed the otherwise-empty repository from `--template`, using a
local directory, Git URL, or forge shorthand. `--template-ref` selects a
branch, tag, or commit and `--template-subdir` selects the directory that
becomes the new repository root. Presets expose the same settings as
`template`, `template_ref`, and `template_subdir`; `--template=none` disables a
preset template.

A template is a filesystem snapshot, not a clone: source history, remotes and
Git metadata are not copied. A local Git worktree without a ref uses its current
tracked files plus untracked files that are not ignored; ignored build outputs
and secrets stay out. A non-Git local directory snapshots its complete current
tree. A Git source with a ref, or a remote Git source, snapshots the resolved
commit. The confirmation/dry-run plan previews relative paths and warns when a
local source is live rather than pinned to a commit.

dev validates and reads the complete snapshot before changing the destination,
rejects traversal, symlinks and special files, excludes `.git`, and preserves
regular-file modes and empty directories. Held root, directory, and file
handles confine reads and writes if a path is swapped while the operation is in
progress. URL userinfo such as embedded credentials is redacted from plans,
results, and errors. Templates apply only to a new repository; use `repo clone`
when history should be retained.

`--check-in=auto|commit|stage|none` controls the generated changes:

- `auto` follows a new repository's preset (`initial_check_in`, or legacy
  `initial_commit`); clone/setup otherwise preserve history and default to no
  automatic check-in.
- `commit` stages and commits with the preset or `--message` text.
- `stage` runs `git add -A` and leaves the index ready for human review.
- `none` leaves generated changes unstaged.

`repo setup --commit` remains a compatibility alias for
`--check-in=commit`. Creating an upstream from `repo setup`, pushing a newly
created upstream, and handing changed setup directly to `start` require
`commit`. `stage` cannot create a new upstream; review and commit locally
first.

Stage mode also writes the suggested message to the worktree Git directory as
`LAZYGIT_PENDING_COMMIT`, so lazygit's lowercase `c` dialog opens with that
message. This is a best-effort lazygit implementation detail, not a Git commit
template: `.git/COMMIT_EDITMSG`, `commit.template`, uppercase `C`, and other Git
clients are not promised to consume it. An existing different lazygit draft is
preserved and reported rather than overwritten. Staging is the primary
operation: if the optional draft cannot be written, setup still succeeds with
the index staged and emits a warning telling the user to enter the message
manually.

## Presets

The built-in `minimal` preset matches scripted creation. `agent-ready` adds a
managed `.gitignore`, a short deferred `AGENTS.md`, and repository-local Claude
plan settings. Project-specific guidance is maintained after the user defines
the project. Empty artifact directories and `.gitkeep` files are not created;
Claude creates its plan directory when writing, or an explicit orphan import
creates it when a matching file is copied. The common ignore block
excludes only `.specstory/statistics.json`; history, project identity, and config
remain visible to Git. Optional skills may declare a setup entrypoint. For
`agent-history-hygiene` and `project-knowledge-harness`, dev installs the skill
but uses reviewed built-in initializers before the first commit instead of
executing newly downloaded code.

The built-in `agent-history-hygiene` initializer seeds
`.pre-commit-config.yaml`, `.gitleaks.toml`, and, when absent,
`.specstory/.gitignore`. That nested ignore contains only `/.project.json` and
`/statistics.json`; `.specstory/history/*.md` remains part of the review trail
and must not be ignored. If the nested file already exists, dev preserves its
custom rules and mode and appends only whichever required entries are missing.
If a parent `.gitignore` already ignores the entire `.specstory/` directory,
review and remove that broader rule yourself.

Language/tool components add gitignore templates and install-only skill
suggestions. Built-ins are python, go, node, rust, java, and ruby. Python's
python-project-best-practice skill is optional and does not run project setup.
Use --component repeatedly; --component none clears a preset's component list.
--gitignore overrides the combined templates. The existing skills provider owns
installation and skills-lock.json; dev does not replace it with a custom writer.

Legacy hygiene/knowledge suggestions are hidden unless selected or customized.
Their --enable IDs and configured setup remain available. The deployment input
is only prompted when the knowledge skill is selected. File default=false
keeps a file selectable without creating it; --enable claude-plans-directory
explicitly restores the old placeholder.

Global presets and components live in `$XDG_CONFIG_HOME/dev/scaffolds.toml` and are managed
with `dev self config scaffolds init|show|path|edit`. A repository may commit
`.dev-cli/config.toml` and `.dev-cli/scaffolds.toml`; only portable setup and
worktree policy is allowed there. Paths, state, runtime and credentials remain
host-owned global configuration.

Executable hooks, skill installation, component selections and skill definitions
from `.dev-cli/scaffolds.toml`, plus
`post_create` from `.dev-cli/config.toml`, are trusted by repository identity
and content hash. Legacy `.dev.toml` retains its compatibility behavior:

```bash
dev self config show --project
dev self config trust . --yes
dev self config trust . --revoke
```

Changing executable configuration invalidates the prior approval. Trust data
is private host state and is never committed.

## Publishing and handoff

The wizard offers GitHub or GitLab only when its CLI is installed and
authenticated. Local-only and private visibility are the defaults. Publication
uses the local repository name and configured description, follows required
local commit steps, and optionally pushes the initial/current branch. A remote
or push failure never deletes the checkout.

Final handoffs are explicit:

- `stay` prints the result.
- `cd` enters it through `dev self shell-init`.
- `open` opens the configured runtime, falling back to `cd` with no runtime.
- `start` continues into the normal tracked-task wizard.

Neither repository bootstrap nor `dev work start` launches a coding agent.

## Repository homepage

`dev repo browse` and `dev repo browse [repo-or-path]` open the repository homepage.
Use `--print` to output only the HTTPS URL, or `--remote <name>` to select a remote.
The default is the current branch's upstream, then origin, then the sole remote;
otherwise interactive use asks and scripts must select. Resolution is local and
never fetches or queries a forge. Unsupported SSH aliases are not guessed.
`dev repo context` remains the detailed local/context report.

## Forgotten local work

Use `dev triage` to find forgotten work across ordinary repositories and Tries,
including uncommitted files, all local branches, missing upstreams and linked
worktrees. `--report` and `--json` are read-only; local refresh never fetches or
reconciles the catalog. The organizer groups work by repo/Try before choosing actions.
Select rows and an action, Enter to preview, then approve. Fetch is a separate
round before push or fast-forward. Ignored paths block cleanup unless you have
explicitly declared their exact relative directory disposable for this clone.
Removal requires its displayed CLEAN token and retains the branch. No whole-repo
removal, automatic commit or rebase is performed. Press o for individual flow,
e for a shell, L to keep local, s to snooze, and R to edit disposable directories.

For history retention, reviewed knowledge and source-package boundaries, see
`dev help ai-artifacts`.

## Missing skill installers in the wizard

After a skill is selected, the wizard checks the trusted global `skills`
executable using path/metadata inspection only. If unavailable, it explains the
reason and asks for an explicit `skip` or `cancel`; it never installs a dependency
or executes `npx` during this check. Skipping removes only that skill and its
attached setup. Language components, Python gitignore, other selections and
independent hooks remain selected. This also covers skills preselected by custom
presets and the additional skills browser. Final preflight rechecks availability;
noninteractive requests still fail instead of silently skipping selections.

`repo new` and `repo setup` distinguish a real validation/provider error from
cancellation and return the original error with a nonzero exit status. Choosing
`stage` followed by `open` is valid for a local repository. A missing installer
can be bypassed by declining or explicitly skipping the optional skill.
