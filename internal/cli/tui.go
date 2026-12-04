package cli

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/daviddwlee84/dev-cli/internal/agentmcp"
	"github.com/daviddwlee84/dev-cli/internal/agentskill"
	"github.com/daviddwlee84/dev-cli/internal/agenttarget"
	"github.com/daviddwlee84/dev-cli/internal/catalog"
	"github.com/daviddwlee84/dev-cli/internal/config"
	"github.com/daviddwlee84/dev-cli/internal/diskusage"
	"github.com/daviddwlee84/dev-cli/internal/experiment"
	"github.com/daviddwlee84/dev-cli/internal/forge"
	"github.com/daviddwlee84/dev-cli/internal/gitx"
	"github.com/daviddwlee84/dev-cli/internal/inventory"
	"github.com/daviddwlee84/dev-cli/internal/note"
	"github.com/daviddwlee84/dev-cli/internal/pathx"
	"github.com/daviddwlee84/dev-cli/internal/perftrace"
	"github.com/daviddwlee84/dev-cli/internal/repo"
	"github.com/daviddwlee84/dev-cli/internal/runtime"
	"github.com/daviddwlee84/dev-cli/internal/safefile"
	"github.com/daviddwlee84/dev-cli/internal/task"
	flow "github.com/daviddwlee84/dev-cli/internal/taskflow"
	"github.com/daviddwlee84/dev-cli/internal/tui"
	"github.com/daviddwlee84/dev-cli/internal/wt"
	"github.com/spf13/cobra"
)

const tuiCapabilityFileMaxBytes = agentmcp.DefaultMaxFileBytes

func newTUICmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tui",
		Short: "Interactive dashboard over the inventory",
		Long: `Browse and act on your work in progress.

Shows exactly what "dev ls" shows, from the same code path, plus the ability
to open, park and annotate a task without retyping its name.

Eight lists, switched with tab:

  TASKS   change streams dev is tracking — what am I working on
  REPOS   durable repositories under the scan roots — what do I have here
  FLEET   repositories and active work across configured SSH machines
  TRY     scratch experiments and retained lifecycle history
  REMOTE  forge repositories; Ctrl+O switches to Gists and GitLab snippets
  SKILLS  startup-context/global agent skills; A toggles all repositories
  MCP     startup-context static declarations; A toggles all repositories
  SSH     machine identities, aliases, cached Tailscale/LAN discovery and connections

The footer shows the running version and a dev upgrade hint when a newer
release is known. It uses the existing update toggle and 24-hour cache.
REMOTE loads statistics after its inventory: repository stars/forks/open issues
and PRs/MRs, plus Gist stars/forks/comments. Click column headers or use Ctrl+O
sort columns, including fields hidden on narrow screens. Unknown counts stay
last; 0 is measured zero, ? unknown, — unavailable and ~ stale.

Space on a REMOTE repository explicitly loads its PR/MR children. Lists, pages,
details and refresh stay on demand; cursor movement never queries requests.
Above 50 open requests, the default scope is authored/requested-review; actions
can show all. PR actions inspect, preview diffnav, open a task-free checkout or
Try, and review squash merge/base synchronization. REPOS and REMOTE also offer
Open in gh-dash for supported GitHub repositories with the extension installed.

Navigation is vim-style, with arrows and mouse alongside:

  j k        move                 ctrl+d ctrl+u   half a page
  g G        top / bottom         h l / tab       previous / next view
  /          filter as you type   esc             clear, then quit
  left click select row/tab       wheel            move three rows
  click selected row / right click / Ctrl+O opens actions

TASKS remains the initial view. The first visit to REPOS selects the repository
containing the startup directory without changing the list's ordering. Subdirectories
and linked worktrees resolve to their main repository; manual navigation takes over.
An unlisted Git repository outside discovery has clickable Add this repo / Scan
parent directory entries in REPOS and its action menu. Review the config file,
path and scope before saving to repo_paths or scan_roots. Comments and existing
entries are preserved; unsupported automatic edits offer the config editor.

Actions depend on the list:

  TASKS   enter open · p park · c edit next
  REPOS   enter ad hoc · space worktrees · m metadata · s worktree task · d direct task
  FLEET   enter Herdr/SSH open · Git changes are read-only here
  SSH     enter connect · n setup · c discover · p probe · Ctrl+O mappings/actions
  TRY     enter open · n create · space lifecycle/metadata actions
  REMOTE  space PR tree · enter open · c clone · Ctrl+O PR actions / snippets
  SKILLS  a add · c check · u update · e open file · y copy · A context/all
  MCP     e open config · y copy · A context/all · r reload static declarations

  y       REPOS yy/yp/yb/ys/yw; SKILLS/MCP yp path · ys summary · yf raw file
  H       calendar-year heatmaps; automatic local Git backfill
  e       edit the current view's config/file; returning reloads that source
  O / R   cycle / reverse REPOS or TRY sort
  r       reload this view        1–8 switch views (custom tool 8 keeps its key)
  0       clear filters            a include history  ? help  q quit

External tools are configured, not fixed — see [[tui.tools]] in the config,
and "dev tui tools" for what is bound here. They run in the selected row's checkout;
the dashboard suspends while they do and redraws afterwards, and bindings for
programs that are not installed are not offered.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runTUI(app)
		},
	}
	cmd.AddCommand(newTUIToolsCmd(app), newTUIFleetHostCmd(app))
	return cmd
}

func newTUIToolsCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "tools",
		Short: "List the external tool bindings and whether each one works here",
		Long: `Show which programs the dashboard will hand the terminal to.

Bindings come from [[tui.tools]] in the config; with none configured, the
built-in set applies. A configured list replaces the defaults entirely, so
what is bound is always exactly what is written down.

Add your own — an editor, a script, anything you already reach for:

    [[tui.tools]]
    key  = "V"
    name = "nvim"
    run  = "nvim ."

    [[tui.tools]]
    key  = "B"
    name = "vibe"
    run  = "vibe"

The command runs through your shell in the selected row's checkout, so
arguments, environment variables and your own scripts all behave as typed.
Set interactive = true only for aliases/functions from your shell rc; that
binding runs through $SHELL -lic and the mode is shown in this listing.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			configured := len(app.Cfg.TUI.Tools) > 0
			source := "built-in defaults"
			if configured {
				source = config.Contract(app.Cfg.Source)
			}
			fmt.Fprintf(app.Out, "tool bindings from %s\n\n", source)

			t := app.newTable("KEY", "NAME", "MODE", "RUNS", "AVAILABLE")
			style := app.outStyle()
			configuredTools := app.Cfg.EffectiveTools()
			for i, tool := range externalTools(app) {
				status := "yes"
				if tool.Probe != nil && !tool.Probe(ctxOf()) {
					status = style.warning("no — not on PATH")
				} else {
					status = style.success(status)
				}
				// Command is [shell, -c/-lic, run]; show the run itself.
				run := tool.Command[len(tool.Command)-1]
				mode := "shell"
				if i < len(configuredTools) && configuredTools[i].Interactive {
					mode = "interactive"
				}
				t.Add(tool.Key, tool.Name, mode, run, status)
			}
			t.Render(app.Out)

			if !configured {
				fmt.Fprintln(app.Out, "\nOverride them with [[tui.tools]] in your config; see \"dev tui tools --help\".")
			}
			fmt.Fprintln(app.Err, "\nA tool cannot take a key the dashboard already uses; dev reports the clash on load.")
			return nil
		},
	}
}

// interactive reports whether a real terminal is attached. Piping `dev` into
// anything must produce the plain listing, not terminal control sequences.
func interactive() bool {
	return terminalPair(os.Stdin, os.Stdout)
}

func tuiStartRequest(r tui.RepoRow, branch, base string) wt.CreateRequest {
	return wt.CreateRequest{
		RepoPath: r.Repo.Path, RepoName: r.Repo.Name, Branch: branch,
		Base: base, Category: r.Repo.Category,
		Label: worktreeRuntimeLabel(r.Repo.Name, branch),
	}
}

func tuiStartedTask(r tui.RepoRow, name, branch, base string, res *wt.CreateResult, rt runtime.Runtime) *task.Task {
	t := &task.Task{
		Name: name, Repo: r.Repo.Name, RepoPath: r.Repo.Path,
		Branch: branch, Base: base, WorktreePath: res.Path, Mode: task.ModeWorktree,
		State: task.Hot, Owner: config.Hostname(),
	}
	setTaskRuntime(t, rt, res.Runtime)
	return t
}

// tuiRemoteCloneDestination joins a project_root-relative Category/.../Name
// reference chosen in the REMOTE clone prompt. An empty reference keeps the
// historical <project_root>/<remote name> destination.
func tuiRemoteCloneDestination(app *App, relative string) (string, string, error) {
	if filepath.IsAbs(relative) || filepath.VolumeName(relative) != "" {
		return "", "", fmt.Errorf("clone destination %q must be relative to project_root", relative)
	}
	relative = strings.TrimSpace(strings.ReplaceAll(relative, "\\", "/"))
	// A rooted reference such as /x is not absolute on Windows; reject it on
	// every platform rather than silently treating it as relative.
	if strings.HasPrefix(relative, "/") {
		return "", "", fmt.Errorf("clone destination %q must be relative to project_root", relative)
	}
	category, name := "", relative
	if i := strings.LastIndexByte(relative, '/'); i >= 0 {
		category, name = relative[:i], relative[i+1:]
	}
	destination, err := repoDestination(app.Cfg.Paths.ProjectRoot, category, name, "")
	if err != nil {
		return "", "", fmt.Errorf("%q is not a safe clone destination: %w", relative, err)
	}
	return destination, name, nil
}

func cloneRemoteFromTUI(ctx context.Context, app *App, row tui.RemoteRow, relative string) (string, error) {
	if strings.TrimSpace(relative) == "" {
		relative = row.Repo.Name
	}
	destination, name, err := tuiRemoteCloneDestination(app, relative)
	if err != nil {
		return "", err
	}
	discoverable, err := repositoryPathDiscoverable(app.Cfg, destination)
	if err != nil {
		return "", fmt.Errorf("verify REMOTE clone destination %s: %w", config.Contract(destination), err)
	}
	if !discoverable {
		return "", fmt.Errorf("%s is outside paths.scan_roots/repo_paths; add paths.project_root to scan_roots before cloning from REMOTE",
			config.Contract(destination))
	}
	if _, err := os.Lstat(destination); err == nil {
		return destination, fmt.Errorf("%s already exists; add it to scan_roots/repo_paths or move it before cloning", config.Contract(destination))
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("inspect clone destination %s: %w", config.Contract(destination), err)
	}
	acquired, err := repo.Acquire(ctx, repo.AcquireRequest{
		Config: app.Cfg,
		Kind:   repo.AcquireClone, Name: name,
		CloneRef: row.Repo.CloneURL, Destination: destination,
	})
	if err != nil {
		if _, statErr := os.Lstat(destination); statErr == nil {
			return destination, fmt.Errorf("%w; inspect the destination now present at %s before retrying", err, config.Contract(destination))
		}
		return "", err
	}
	return acquired.Path, nil
}

func startDirectFromTUI(ctx context.Context, app *App, rt runtime.Runtime, row tui.RepoRow, name string) (string, error) {
	if err := guardSharedCheckout(ctx, app, rt, row.Repo.Path); err != nil {
		return "", err
	}
	status, err := gitx.StatusOf(ctx, row.Repo.Path)
	if err != nil {
		return "", err
	}
	if status.Detached || status.Branch == "" {
		return "", fmt.Errorf("direct task needs a named branch; this repo has detached HEAD")
	}
	id := task.MakeID(row.Repo.Name, status.Branch)
	replaceDoneRevision := ""
	existing, err := existingTaskForStart(app.Tasks, id)
	if err != nil {
		return "", err
	}
	if existing != nil && existing.State != task.Done {
		return "", fmt.Errorf("task %s already exists (state %s)", existing.ID, existing.State)
	}
	if existing != nil {
		replaceDoneRevision = existing.Revision()
	}
	handle, err := rt.Open(ctx, row.Repo.Path, row.Repo.Name+"/"+name)
	if err != nil {
		return "", err
	}
	tracked := &task.Task{
		Name: name, Repo: row.Repo.Name, RepoPath: row.Repo.Path,
		Branch: status.Branch, Base: status.Branch, Mode: task.ModeDirect,
		State: task.Hot, Owner: config.Hostname(),
	}
	setTaskRuntime(tracked, rt, handle)
	if replaceDoneRevision != "" {
		err = app.Tasks.ReplaceDone(tracked, replaceDoneRevision)
	} else {
		err = app.Tasks.Save(tracked)
	}
	if err != nil {
		if handle.Created && handle.Handle != "" {
			_ = rt.Close(ctx, handle.Handle)
		}
		return "", err
	}
	annotate(app, rt, tracked)
	return fmt.Sprintf("tracking %s directly on %s; no branch/worktree created", name, status.Branch), nil
}

func runTUI(app *App) error {
	app.traceTUI = true
	runCtx, cancelRun := context.WithCancel(context.Background())
	defer cancelRun()
	finishSetup := app.trace.Start(perftrace.TUISetup, perftrace.Fields{})
	// --color, NO_COLOR and TERM=dumb governed every other surface but stopped
	// at the dashboard, which resolved its own palette independently.
	tui.SetColorEnabled(app.outStyle().enabled)
	appState := newTUIAppState(app)
	runtimeResolver := newTUIRuntimeResolver(app)
	projectRootResolver := newTUIProjectRootResolver(app.trace, runCtx)
	localLoader := newTUILocalLoader(app, runtimeResolver)
	localLoader.current = appState.Current
	fleetBackend := newTUIFleetBackend(appState.Current)

	reload := func(ctx context.Context) ([]inventory.Row, error) {
		rt, err := runtimeResolver.Resolve(ctx)
		if err != nil {
			return nil, err
		}
		tasks, err := appState.Current().Tasks.List()
		if err != nil {
			return nil, err
		}
		return inventory.Collect(ctx, tasks, rt, inventory.Options{}), nil
	}
	reloadRepos := func(ctx context.Context) ([]tui.RepoRow, error) {
		rt, err := runtimeResolver.Resolve(ctx)
		if err != nil {
			return nil, err
		}
		// Keep Try repositories in the model's local snapshot so cached REMOTE
		// rows can be matched and cleared correctly. The REPOS view filters them.
		return collectReposWithOptions(ctx, appState.Current(), rt, repoCollectOptions{IncludeTries: true})
	}
	reloadRemote := func(ctx context.Context, locals []tui.RepoRow) ([]tui.RemoteRow, error) {
		return collectRemotesForRows(ctx, appState.Current(), locals)
	}
	capabilityTargets := func(ctx context.Context, locals []tui.RepoRow, scope tui.CapabilityScope) ([]agenttarget.Target, error) {
		current, err := projectRootResolver.ResolveTarget(ctx)
		if err != nil {
			return nil, err
		}
		return tuiCapabilityTargets(locals, current, scope), nil
	}
	reloadSkills := func(ctx context.Context, locals []tui.RepoRow, scope tui.CapabilityScope) ([]agentskill.Skill, error) {
		targets, err := capabilityTargets(ctx, locals, scope)
		if err != nil {
			return nil, err
		}
		result, err := inventory.CollectAgentSkills(ctx, targets, inventory.AgentSkillOptions{})
		if err != nil {
			return result.Skills, err
		}
		if len(result.Diagnostics) > 0 {
			return result.Skills, tui.LoadWarning{Message: fmt.Sprintf("%d skill inventory diagnostic(s); run `dev skill list --all` for details", len(result.Diagnostics)), Issues: tuiSkillIssues(result.Diagnostics)}
		}
		return result.Skills, nil
	}
	reloadMCP := func(ctx context.Context, locals []tui.RepoRow, scope tui.CapabilityScope) ([]agentmcp.Declaration, error) {
		targets, err := capabilityTargets(ctx, locals, scope)
		if err != nil {
			return nil, err
		}
		result, err := agentmcp.Scan(ctx, targets)
		if err != nil {
			return result.Declarations, err
		}
		if len(result.Diagnostics) > 0 {
			return result.Declarations, tui.LoadWarning{Message: fmt.Sprintf("%d MCP inventory diagnostic(s); run `dev mcp list --all` for details", len(result.Diagnostics)), Issues: tuiMCPIssues(result.Diagnostics)}
		}
		return result.Declarations, nil
	}
	reloadTries := func(ctx context.Context, includeAll bool) ([]tui.TryRow, error) {
		rt, err := runtimeResolver.Resolve(ctx)
		if err != nil {
			return nil, err
		}
		return collectTries(ctx, appState.Current(), rt, includeAll)
	}
	openResolved := func(ctx context.Context, dir, label, statusLabel string) (tui.OpenResult, error) {
		if statusLabel == "" {
			statusLabel = label
		}
		target := tui.OpenTargetFrom(ctx)
		switch target {
		case tui.OpenTargetCD:
			return tui.OpenResult{Directory: dir}, nil
		case openTargetSheprd:
			if err := openInSheprd(ctx, dir); err != nil {
				return tui.OpenResult{}, err
			}
			return tui.OpenResult{Status: statusLabel + " open in Sheprd"}, nil
		}
		rt, explicit := openTargetRuntime(appState.Current(), target)
		if !explicit {
			var err error
			if rt, err = runtimeResolver.Resolve(ctx); err != nil {
				return tui.OpenResult{}, err
			}
		}
		handle, err := openCheckout(ctx, rt, dir, label)
		if err != nil {
			return tui.OpenResult{}, err
		}
		if rt.Name() == "none" {
			return tui.OpenResult{Directory: dir}, nil
		}
		result := tui.OpenResult{
			Status:        fmt.Sprintf("%s open in %s (%s)", statusLabel, rt.Name(), handle.Handle),
			RuntimeHandle: handle.Handle,
		}
		if explicit {
			result.Runtime = rt.Name()
		}
		return result, nil
	}
	openTargets := newOpenTargetCache(func() []tui.OpenTarget {
		active := "none"
		if rt, err := runtimeResolver.Resolve(runCtx); err == nil && rt != nil {
			active = rt.Name()
		}
		open := app.Cfg.EffectiveOpen()
		return computeOpenTargets(runCtx, active, openSettings{Mode: open.Mode, Default: open.Default}, defaultOpenTargetProbe())
	})

	actions := tui.Actions{
		Issues:    tuiIssueActions(appState),
		SSH:       sshTUIActions(appState),
		Discovery: tuiDiscoveryActions(appState, projectRootResolver),
		Workflow: func(ctx context.Context, request tui.WorkflowRequest) (tui.Workflow, error) {
			if request.Action == "skills-manage" || request.Action == "hygiene-manage" || request.Action == "hygiene" {
				return newTUIWorkflow(ctx, appState.Current(), request), nil
			}
			rt, err := runtimeResolver.Resolve(ctx)
			if err != nil {
				return nil, err
			}
			active := *appState.Current()
			active.runtimeInstance = rt
			return newTUIWorkflow(ctx, &active, request), nil
		},
		LoadRepoTopology: func(ctx context.Context, r repo.Repo) (gitx.RecoveryTopology, error) {
			return gitx.RecoveryTopologyOf(ctx, r.Path)
		},
		Reload:                reload,
		ReloadRepos:           reloadRepos,
		ReloadRemoteWithRepos: reloadRemote,
		LoadRemoteMetrics:     newTUIRemoteMetrics(appState.Current),
		MetricsTTL:            app.Cfg.Forge.CacheTTL.Duration,
		Snippets:              newTUISnippetActions(appState.Current),
		PRs:                   newTUIPRActions(appState.Current),
		GHDash:                newTUIGHDashActions(appState.Current),
		LoadFleetHosts:        fleetBackend.LoadHosts,
		LoadFleetHost:         fleetBackend.LoadHost,
		LoadFleetHostCache:    fleetBackend.LoadHostCache,
		LoadFleetHerdr:        fleetBackend.LoadHerdr,
		ListFleetHostActions:  fleetBackend.ListActions,
		RunFleetHostAction:    fleetBackend.RunAction,
		NavigateFleet:         fleetBackend.Navigate,
		ReloadSkillsWithRepos: reloadSkills,
		ReloadMCPWithRepos:    reloadMCP,
		LoadRemoteCache: func(context.Context) tui.RemoteCacheResult {
			rows, found, stale := cachedRemoteRows(appState.Current())
			return tui.RemoteCacheResult{Rows: rows, Found: found, Stale: stale}
		},
		Release: newTUIReleaseActions(appState.Current),
		CheckSkills: func(ctx context.Context, rows []agentskill.Skill) []agentskill.Skill {
			return agentskill.CheckUpdates(ctx, rows)
		},
		AddSkill: func() (*agentskill.MutationCommand, error) {
			projectRoot, ok := projectRootResolver.Current()
			if !ok {
				return nil, errors.New("project root is still loading")
			}
			return agentskill.AddCommand(context.Background(), projectRoot, agentskill.DefaultSource)
		},
		UpdateSkill: func(row agentskill.Skill) (*agentskill.MutationCommand, error) {
			projectRoot := row.Checkout
			if row.Scope == agentskill.ScopeGlobal || projectRoot == "" {
				var ok bool
				projectRoot, ok = projectRootResolver.Current()
				if !ok {
					return nil, errors.New("project root is still loading")
				}
			}
			managedName := row.Name
			if row.Lock != nil {
				managedName = row.Lock.Name
			}
			return agentskill.UpdateCommand(context.Background(), projectRoot, managedName, row.Scope)
		},
		Repos: tui.RepoActions{
			SetFavorite: func(ctx context.Context, row tui.RepoRow, desired bool) (*catalog.Entry, error) {
				return setRepositoryFavorite(ctx, appState.Current(), row, desired)
			},
			Create: func() (*exec.Cmd, error) {
				return tuiRepoNewProcess(appState.Current())
			},
			Patch: func(ctx context.Context, row tui.RepoRow, tags []string, note string) (string, error) {
				active := appState.Current()
				remove := []string(nil)
				if row.Asset != nil {
					remove = append(remove, row.Asset.Tags...)
				}
				marked, err := patchRepositoryCatalog(ctx, active, row.Repo, tags, remove, &note)
				if err != nil {
					return "", err
				}
				return "updated metadata for " + marked.Title(), nil
			},
		},
		Tries: tui.TryActions{
			Reload: reloadTries,
			Apply: func(ctx context.Context, request tui.TryRequest) (tui.TryActionResult, error) {
				target := tui.OpenTargetFrom(ctx)
				if request.Action == tui.TryOpen && (target == tui.OpenTargetCD || target == openTargetSheprd) {
					// The no-runtime backend yields the Try's validated path.
					result, err := applyTryAction(ctx, appState.Current(), runtime.None{}, request)
					if err != nil || target == tui.OpenTargetCD {
						return result, err
					}
					dir := result.CD
					result.CD = ""
					if err := openInSheprd(ctx, dir); err != nil {
						return result, err
					}
					result.Status += " in Sheprd"
					return result, nil
				}
				rt, explicit := openTargetRuntime(appState.Current(), target)
				if !explicit || request.Action != tui.TryOpen {
					var err error
					if rt, err = runtimeResolver.Resolve(ctx); err != nil {
						return tui.TryActionResult{}, err
					}
					explicit = false
				}
				result, err := applyTryAction(ctx, appState.Current(), rt, request)
				if explicit && result.RuntimeHandle != "" {
					result.Runtime = rt.Name()
				}
				return result, err
			},
		},
		Notes: tui.NoteActions{
			List: func(ctx context.Context, target tui.NoteTarget) ([]*note.Note, error) {
				active := appState.Current()
				entry, _, err := ensureNoteRepository(ctx, active, target)
				if err != nil {
					return nil, err
				}
				return active.Notes.List(entry.ID)
			},
			Search: func(ctx context.Context, target tui.NoteTarget, query string) ([]*note.Note, error) {
				active := appState.Current()
				entry, _, err := ensureNoteRepository(ctx, active, target)
				if err != nil {
					return nil, err
				}
				return active.Notes.Search(query, entry.ID, 100)
			},
			Add: func(ctx context.Context, target tui.NoteTarget, body string) (string, error) {
				active := appState.Current()
				entry, _, err := ensureNoteRepository(ctx, active, target)
				if err != nil {
					return "", err
				}
				n, err := active.Notes.Add(ctx, entry.ID, entry.Title(), body, nil)
				if err != nil {
					return "", err
				}
				return "added note " + n.ID[:8] + " to " + entry.Title(), nil
			},
			Delete: func(ctx context.Context, n *note.Note) (string, error) {
				if err := appState.Current().Notes.Delete(ctx, n.ID); err != nil {
					return "", err
				}
				return "deleted note " + n.ID[:8], nil
			},
			Edit: func(n *note.Note) (tui.NoteEdit, error) {
				return prepareTUINoteEdit(appState.Current(), n)
			},
		},
		Sizes: tui.SizeActions{
			Invalidate: func(targets ...diskusage.Target) error { return appState.Current().Sizes.Invalidate(targets...) },
			Start: func(ctx context.Context, targets []diskusage.Target, force bool) diskusage.Load {
				return appState.Current().Sizes.Start(ctx, targets, force)
			},
			Cancel: func(loadID uint64) { appState.Current().Sizes.Cancel(loadID) },
		},
		Local:        tui.LocalActions{Start: localLoader.Start},
		Tools:        externalTools(app),
		RepoColumns:  app.Cfg.EffectiveRepoColumns(),
		RepoSort:     app.Cfg.EffectiveRepoSort(),
		RepoReverse:  app.Cfg.TUI.Repos.Reverse,
		Copy:         clipboard.WriteAll,
		CloneSources: gitx.FetchCloneSources,
		ReadFile:     readTUICapabilityFile,
		EditFile:     prepareTUICapabilityEdit,

		// Open is navigation-only. The model rejects missing/unregistered and
		// cold worktree tasks before this callback so reconciliation and writer
		// ownership remain explicit `dev sweep` / `dev resume` operations.
		Open: func(ctx context.Context, t *task.Task) (tui.OpenResult, error) {
			checkout := checkoutOf(t)
			if _, err := os.Stat(checkout); err != nil {
				return tui.OpenResult{}, fmt.Errorf("%s has no checkout — run `dev resume %s`", t.Title(), t.ID)
			}
			// Enter is navigation only. Claiming a writer is an explicit
			// `dev resume`/start action with collision checks.
			return openResolved(ctx, checkout, t.Title(), "")
		},

		OpenTargets: openTargets.Get,

		OpenRepo: func(ctx context.Context, r tui.RepoRow) (tui.OpenResult, error) {
			path, err := repo.ValidateNavigation(ctx, r.Repo, "")
			if err != nil {
				return tui.OpenResult{}, err
			}
			return openResolved(ctx, path, r.Repo.Name, "")
		},

		OpenCheckout: func(ctx context.Context, r tui.RepoRow, checkout inventory.RepoCheckout) (tui.OpenResult, error) {
			path, err := repo.ValidateNavigation(ctx, r.Repo, checkout.Worktree.Path)
			if err != nil {
				return tui.OpenResult{}, err
			}
			branch := checkout.Branch()
			if branch == "" {
				branch = filepath.Base(checkout.Worktree.Path)
			}
			label := r.Repo.Name + "/" + branch
			return openResolved(ctx, path, label, "")
		},

		OpenRemote: func(ctx context.Context, r tui.RemoteRow) (tui.OpenResult, error) {
			if r.LocalPath == "" {
				return tui.OpenResult{}, fmt.Errorf("%s has no local checkout; press c to clone it", r.Repo.FullName)
			}
			return openResolved(ctx, r.LocalPath, r.Repo.Name, r.Repo.FullName)
		},

		OpenFleet: func(ctx context.Context, row tui.FleetRow) (*exec.Cmd, error) {
			active := appState.Current()
			if row.Repository == nil {
				return nil, fmt.Errorf("host %s has no repository selected", row.Host)
			}
			executable, err := os.Executable()
			if err != nil {
				return nil, err
			}
			args := []string{}
			if active.configPath != "" {
				args = append(args, "--config", active.configPath)
			}
			if active.remotesPath != "" {
				args = append(args, "--remotes", active.remotesPath)
			}
			if row.Local {
				args = append(args, "repo", "open", row.Repository.Path)
			} else {
				args = append(args, "fleet", "open", row.Host, row.Repository.Path)
				if row.EndpointID != "" {
					args = append(args, "--expected-endpoint", row.EndpointID)
				}
			}
			return exec.CommandContext(ctx, executable, args...), nil
		},

		CloneRemote: func(ctx context.Context, r tui.RemoteRow, destination string) (string, error) {
			return cloneRemoteFromTUI(ctx, appState.Current(), r, destination)
		},

		Park: func(ctx context.Context, selected *task.Task, next string) (string, error) {
			active := appState.Current()
			rt, err := runtimeResolver.Resolve(ctx)
			if err != nil {
				return "", err
			}
			actionApp := *active
			actionApp.runtimeInstance = rt
			execution, err := executeTaskLifecycle(ctx, &actionApp, func() (*task.Task, error) {
				return actionApp.Tasks.Get(selected.ID)
			}, flow.ParkWarmOptions{Next: next})
			if err != nil {
				return "", err
			}
			return execution.Task.Title() + " parked warm — worktree and branch kept", nil
		},

		SetNext: func(ctx context.Context, selected *task.Task, next string) error {
			active := appState.Current()
			current, err := active.Tasks.GetRecord(selected.ID)
			if err != nil {
				return err
			}
			updated := current.Task
			updated.Next = next
			persisted, err := active.Tasks.Update(ctx, &updated, current.Revision)
			if err != nil {
				return err
			}
			annotate(active, runtimeForTask(active, &persisted.Task), &persisted.Task)
			return nil
		},

		// Start is the bridge from "here are my repositories" to "here is what
		// I am working on" — the step that otherwise means dropping out of the
		// dashboard to type a command.
		Start: func(ctx context.Context, r tui.RepoRow, name string) (string, error) {
			active := appState.Current()
			rt, err := runtimeResolver.Resolve(ctx)
			if err != nil {
				return "", err
			}
			actionApp := *active
			actionApp.runtimeInstance = rt
			spec, err := buildStartSpecForRepository(ctx, &actionApp, r.Repo, startRequest{
				Name: name, Mode: task.ModeWorktree,
			})
			if err != nil {
				return "", err
			}
			started, err := executeStartSpec(ctx, &actionApp, spec, nil)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("started %s on %s", name, started.Task.Branch), nil
		},

		StartDirect: func(ctx context.Context, r tui.RepoRow, name string) (string, error) {
			active := appState.Current()
			rt, err := runtimeResolver.Resolve(ctx)
			if err != nil {
				return "", err
			}
			return startDirectFromTUI(ctx, active, rt, r, name)
		},

		Stats: tui.StatsActions{
			Read: func(ctx context.Context, target repo.Repo) (tui.StatsPanel, error) {
				return statsPanel(ctx, appState.Current(), target, false, false)
			},
			Refresh: func(ctx context.Context, target repo.Repo, force bool) (tui.StatsPanel, error) {
				return statsPanel(ctx, appState.Current(), target, true, force)
			},
		},

		EditConfig: func() (*exec.Cmd, error) {
			proc, _, _, err := configEditorProcess(appState.Current(), "")
			return proc, err
		},

		EditFleetConfig: func() (*exec.Cmd, error) {
			return fleetConfigEditorProcess(appState.Current(), "")
		},

		// loadFleetConfig applies defaults and re-runs the private-mode check,
		// so an edit that loosens remotes.toml's permissions while it holds a
		// plaintext password is caught here rather than at the next fan-out.
		ValidateFleetConfig: func() error {
			_, err := loadFleetConfig(appState.Current())
			return err
		},

		ReloadConfig: func(ctx context.Context) (tui.ConfigUpdate, string, error) {
			currentRuntime, err := runtimeResolver.Resolve(ctx)
			if err != nil {
				return tui.ConfigUpdate{}, "", err
			}
			oldRuntime := currentRuntime.Name()
			next, err := appState.Prepare(ctx)
			if err != nil {
				return tui.ConfigUpdate{}, "", err
			}
			status := "config + data reloaded"
			if nextRuntime := next.Runtime().Name(); nextRuntime != oldRuntime {
				status += fmt.Sprintf("; restart TUI to switch runtime %s → %s", oldRuntime, nextRuntime)
			}
			releaseChecksEnabled := updateCheckEnabled(next.Cfg)
			updatedPRs := newTUIPRActions(func() *App { return next })
			return tui.ConfigUpdate{
				Apply:                  func() { appState.Commit(next) },
				FleetBackgroundRefresh: &next.Cfg.TUI.Fleet.BackgroundRefresh,
				SSHBackgroundRefresh:   &next.Cfg.TUI.SSH.BackgroundRefresh,
				ReleaseChecksEnabled:   &releaseChecksEnabled,
				Tools:                  externalTools(next),
				MetricsTTL:             &next.Cfg.Forge.CacheTTL.Duration,
				PRs:                    &updatedPRs,
				RepoColumns:            next.Cfg.EffectiveRepoColumns(),
				RepoSort:               next.Cfg.EffectiveRepoSort(),
				RepoReverse:            next.Cfg.TUI.Repos.Reverse,
			}, status, nil
		},
	}

	// Enter the alternate screen immediately. Local inventory is loaded by
	// Init in the background rather than making the terminal appear frozen
	// while dozens of repos are probed.
	uiCtx, cancelUI := context.WithCancel(runCtx)
	model := tui.New(actions, nil, nil).WithTrace(app.trace).WithContext(uiCtx).WithFleetBackgroundRefresh(app.Cfg.TUI.Fleet.BackgroundRefresh).WithSSHBackgroundRefresh(app.Cfg.TUI.SSH.BackgroundRefresh).BeginLoading()
	model = model.WithVersion(versionFromBuild(), updateCheckEnabled(app.Cfg))
	finishSetup(perftrace.OutcomeSuccess)
	app.trace.Mark(perftrace.TUIProgramRunBegin, perftrace.Fields{})
	var final tea.Model
	var err error
	for {
		final, err = tea.NewProgram(model, tea.WithAltScreen(), tea.WithMouseCellMotion()).Run()
		cancelUI()
		if err != nil {
			break
		}
		finished, ok := final.(tui.Model)
		if !ok {
			err = errors.New("dashboard returned an invalid model")
			break
		}
		if handoffErr := finished.TerminalHandoffError(); handoffErr != nil {
			err = handoffErr
			break
		}
		handoff := finished.FleetHandoff()
		if handoff == nil {
			break
		}
		// A fresh Program owns a fresh input decoder. Merely suspending an old
		// Program can replay already-decoded Enter keys after native completion.
		result, runErr := handoff.Run(runCtx, app.In, app.Out, app.Err)
		uiCtx, cancelUI = context.WithCancel(runCtx)
		model = finished.ResumeFleetHandoff(uiCtx, result, runErr)
		if handoffErr := model.TerminalHandoffError(); handoffErr != nil {
			cancelUI()
			err = handoffErr
			break
		}
	}
	cancelRun()
	app.finishTrace()
	if err != nil {
		return err
	}
	// A directory choice can only be honoured once the alternate screen is
	// torn down, and only by the shell wrapper.
	if m, ok := final.(tui.Model); ok {
		if handoff := m.AfterExit(); handoff != nil {
			return handoff()
		}
		if dir := m.Chosen(); dir != "" {
			return app.cdDirective(dir)
		}
		if handle := m.Activation(); handle != "" {
			if name := m.ActivationRuntime(); name != "" {
				return activateRuntime(ctxOf(), app.runtimeNamed(name), handle)
			}
			rt, resolveErr := runtimeResolver.Resolve(ctxOf())
			if resolveErr != nil {
				return resolveErr
			}
			return activateRuntime(ctxOf(), rt, handle)
		}
	}
	return nil
}

func tuiRepoNewProcess(app *App) (*exec.Cmd, error) {
	executable, err := os.Executable()
	if err != nil {
		return nil, err
	}
	args := make([]string, 0, 8)
	if app.configPath != "" {
		args = append(args, "--config", app.configPath)
	}
	if app.scaffoldsPath != "" {
		args = append(args, "--scaffolds", app.scaffoldsPath)
	}
	args = append(args, "repo", "new", "--handoff", "stay")
	return exec.Command(executable, args...), nil
}

func readTUICapabilityFile(ctx context.Context, path string) (string, error) {
	resolved, err := pathx.Canonical(filepath.Clean(path))
	if err != nil {
		return "", err
	}
	root, err := os.OpenRoot(filepath.Dir(resolved))
	if err != nil {
		return "", err
	}
	defer root.Close()
	body, _, err := safefile.ReadStableRegular(ctx, root, filepath.Base(resolved), nil, tuiCapabilityFileMaxBytes)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// tuiCapabilityTargets makes SKILLS and MCP describe either what an agent
// launched from the startup context would see or every accepted repository.
// Global sources are still scanned once by the domain collectors.
func tuiCapabilityTargets(locals []tui.RepoRow, current agenttarget.Target, scope tui.CapabilityScope) []agenttarget.Target {
	repositories := make([]repo.Repo, 0, len(locals))
	for _, row := range locals {
		if !row.IsTry() {
			repositories = append(repositories, row.Repo)
		}
	}
	targets := agenttarget.FromRepositories(repositories)
	if scope == tui.CapabilityAllRepositories {
		return agenttarget.WithCurrent(targets, current)
	}
	if current.CheckoutRoot != "" && current.CommonDir != "" &&
		!sameCleanPath(current.CheckoutRoot, current.CommonDir) {
		return []agenttarget.Target{agenttarget.ReconcileCurrent(targets, current)}
	}
	return agenttarget.WithCurrent(targets, current)
}

func collectTries(ctx context.Context, app *App, rt runtime.Runtime, includeAll bool) ([]tui.TryRow, error) {
	options := experiment.ListOptions{All: includeAll}
	return collectTriesWithOptions(ctx, app, rt, options, nil, false)
}

func collectTriesWithOptions(ctx context.Context, app *App, rt runtime.Runtime, options experiment.ListOptions,
	sessions []runtime.Session, sessionsSet bool) ([]tui.TryRow, error) {
	options.ReadOnly, options.IncludeMissing = true, true
	service, err := newExperimentService(app)
	if err != nil {
		return nil, err
	}
	items, diagnostics, listErr := service.List(ctx, options)
	warnExperimentDiagnostics(app, diagnostics)
	if !sessionsSet {
		sessions, _ = rt.List(ctx)
	}
	rows := make([]tui.TryRow, 0, len(items))
	for _, item := range items {
		row := tui.TryRow{Item: item}
		if item.Entry != nil {
			if location, ok := item.Entry.LocationFor(config.Hostname()); ok {
				copy := location
				row.Location = &copy
			}
		}
		sizeRepo := item.Live.Repo
		if sizeRepo == nil && item.Live.CurrentPath != "" {
			if discovered, discoverErr := gitx.Discover(ctx, item.Live.CurrentPath); discoverErr == nil {
				sizeRepo = &discovered
			}
		}
		if sizeRepo != nil {
			worktreeCount := 0
			if worktrees, worktreeErr := gitx.Worktrees(ctx, item.Live.CurrentPath); worktreeErr == nil && len(worktrees) > 1 {
				worktreeCount = len(worktrees) - 1
			}
			row.SizeTarget = diskusage.FromGit(*sizeRepo, worktreeCount)
		} else if item.Live.CurrentPath != "" {
			row.SizeTarget = diskusage.Plain(item.Live.CurrentPath)
		}
		if item.Live.Present && item.Live.Repo != nil {
			row.Topology, row.TopologyErr = gitx.RecoveryTopologyOf(ctx, item.Live.CurrentPath)
		}
		if item.Live.Present {
			for _, session := range sessions {
				if session.Covers(item.Live.CurrentPath) ||
					(item.Live.RealPath != "" && session.Covers(item.Live.RealPath)) {
					row.Live = true
					row.Runtime, row.RuntimeHandle, row.RuntimeStatus = rt.Name(), session.Handle, session.AgentStatus
					break
				}
			}
		}
		rows = append(rows, row)
	}
	return rows, listErr
}

func applyTryAction(ctx context.Context, app *App, rt runtime.Runtime, request tui.TryRequest) (tui.TryActionResult, error) {
	service, err := newExperimentService(app)
	if err != nil {
		return tui.TryActionResult{}, err
	}
	resolve := func() (experiment.Item, error) {
		item, diagnostics, resolveErr := service.ResolveWithOptions(ctx, request.ID, experiment.ResolveOptions{
			IncludeDeprecated: true, IncludeArchived: true,
			IncludeEvicted: true, IncludeGraduated: true,
		})
		warnExperimentDiagnostics(app, diagnostics)
		return item, resolveErr
	}
	open := func(item experiment.Item, status string) (tui.TryActionResult, error) {
		if item.Entry == nil {
			return tui.TryActionResult{}, errors.New("Try catalog identity is unavailable")
		}
		location, located := item.Entry.LocationFor(config.Hostname())
		if !located || location.State != catalog.LocationPresent || item.Entry.MoveIntent != nil {
			return tui.TryActionResult{}, errors.New("restore or reconcile this Try before opening it")
		}

		if !item.Live.Present || item.Live.CurrentPath == "" {
			return tui.TryActionResult{}, fmt.Errorf("Try %s is not present on this host", item.DisplayName())
		}
		handle, openErr := openCheckout(ctx, rt, item.Live.CurrentPath, item.DisplayName())
		if openErr != nil {
			return tui.TryActionResult{}, openErr
		}
		result := tui.TryActionResult{Status: status, RefreshRepos: true}
		if rt.Name() == "none" {
			result.CD = item.Live.CurrentPath
		} else {
			result.Status += fmt.Sprintf(" in %s (%s)", rt.Name(), handle.Handle)
			result.RuntimeHandle = handle.Handle
		}
		if _, touchErr := service.Touch(ctx, item.ID); touchErr != nil {
			return result, fmt.Errorf("%s, but could not record activity: %w", status, touchErr)
		}
		return result, nil
	}

	switch request.Action {
	case tui.TryOpen:
		item, resolveErr := resolve()
		if resolveErr != nil {
			return tui.TryActionResult{}, resolveErr
		}
		return open(item, "opened "+item.DisplayName())

	case tui.TryCreate:
		created, createErr := service.ResolveOrCreate(ctx, experiment.CreateRequest{
			Name: request.Name, Clone: request.Clone, NoGit: request.NoGit,
		})
		warnExperimentDiagnostics(app, created.Diagnostics)
		if created.InitWarning != nil {
			app.warnf("could not git init: %v", created.InitWarning)
		}
		if createErr != nil {
			return tui.TryActionResult{}, createErr
		}
		status := "created " + created.Item.DisplayName()
		if created.Existing {
			status = "opened existing " + created.Item.DisplayName()
		}
		result, openErr := open(created.Item, status)
		result.RefreshRepos = true
		return result, openErr

	case tui.TryMark:
		item, resolveErr := resolve()
		if resolveErr != nil {
			return tui.TryActionResult{}, resolveErr
		}
		desired := catalog.NormalizeTags(request.Tags)
		remove := append([]string(nil), item.Tags...)
		note := request.Note
		updated, diagnostics, patchErr := service.Patch(ctx, experiment.PatchRequest{
			Ref: item.ID, AddTags: desired, RemoveTags: remove, Note: &note,
		})
		warnExperimentDiagnostics(app, diagnostics)
		return tui.TryActionResult{
			Status: "updated metadata for " + updated.DisplayName(), RefreshRepos: true,
		}, patchErr

	case tui.TryDeprecate:
		transition, transitionErr := service.Deprecate(ctx, experiment.TransitionRequest{Ref: request.ID})
		warnExperimentDiagnostics(app, transition.Diagnostics)
		return tui.TryActionResult{Status: "deprecated " + transition.Item.DisplayName()}, transitionErr

	case tui.TryReactivate:
		transition, transitionErr := service.Reactivate(ctx, experiment.TransitionRequest{Ref: request.ID})
		warnExperimentDiagnostics(app, transition.Diagnostics)
		return tui.TryActionResult{Status: "reactivated " + transition.Item.DisplayName()}, transitionErr

	case tui.TryArchive:
		transition, transitionErr := service.Archive(ctx, experiment.TransitionRequest{Ref: request.ID})
		warnExperimentDiagnostics(app, transition.Diagnostics)
		return tui.TryActionResult{
			Status: "archived " + transition.Item.DisplayName(), RefreshRepos: true,
		}, transitionErr

	case tui.TryRestore:
		transition, transitionErr := service.Restore(ctx, experiment.TransitionRequest{Ref: request.ID, To: request.To})
		warnExperimentDiagnostics(app, transition.Diagnostics)
		return tui.TryActionResult{
			Status: "restored " + transition.Item.DisplayName(), RefreshRepos: true,
		}, transitionErr

	}
	return tui.TryActionResult{}, fmt.Errorf("unknown Try action %q", request.Action)
}

// repoCollectOptions leaves an opt-in path for the future TRY view while the
// ordinary repository inventory suppresses active and deprecated Tries.
type repoCollectOptions struct {
	OnRow         func(tui.RepoRow)
	DeferTopology bool
	IncludeTries  bool
	// IncludeSubmodules adds initialized submodule checkouts as their own rows.
	IncludeSubmodules bool
	Sessions          []runtime.Session
	SessionsErr       error
	SessionsSet       bool
	Tasks             []*task.Task
	TasksSet          bool
	Repos             []repo.Repo
	ReposSet          bool
	Limiter           *inventory.Limiter
}

// collectRepos builds the default repository view: what exists, plus how much
// of it is in flight, excluding cataloged active/deprecated Tries.
func collectRepos(ctx context.Context, app *App, rt runtime.Runtime) ([]tui.RepoRow, error) {
	return collectReposWithOptions(ctx, app, rt, repoCollectOptions{})
}

func collectReposWithOptions(ctx context.Context, app *App, rt runtime.Runtime, options repoCollectOptions) ([]tui.RepoRow, error) {
	repos := options.Repos
	var err error
	if !options.ReposSet {
		repos, err = repo.Discover(ctx, app.Cfg.DiscoveryRoots(), repo.DefaultOptions())
		if err != nil {
			return nil, err
		}
	}
	if options.IncludeSubmodules {
		repos = repo.ExpandSubmodules(ctx, repos, func(path string, err error) {
			app.warnf("could not list submodules of %s: %v", path, err)
		})
	}
	assets, catalogComplete, err := joinRepoAssets(app, repos)
	if err != nil {
		return nil, err
	}
	if !options.IncludeTries {
		visibleRepos := make([]repo.Repo, 0, len(repos))
		visibleAssets := make([]*catalog.Entry, 0, len(repos))
		for index, repository := range repos {
			if suppressTryRepo(assets[index], catalogComplete) {
				continue
			}
			visibleRepos = append(visibleRepos, repository)
			visibleAssets = append(visibleAssets, assets[index])
		}
		repos, assets = visibleRepos, visibleAssets
	}
	collectRow, err := prepareRepoRowCollector(ctx, app, rt, options)
	if err != nil {
		return nil, err
	}
	out := make([]tui.RepoRow, len(repos))
	limiter := options.Limiter
	if limiter == nil {
		limiter = inventory.NewLimiter(8)
	}
	var wg sync.WaitGroup
	// Acquire before launching: favorites receive admission first, rather than
	// racing an unbounded goroutine per row for the shared TASKS/REPOS limiter.
	for _, favorite := range []bool{true, false} {
		for i, r := range repos {
			if (assets[i] != nil && assets[i].Favorite) != favorite {
				continue
			}
			release, ok := limiter.Acquire(ctx)
			if !ok {
				break
			}
			wg.Go(func() {
				defer release()
				row := collectRow(ctx, tui.RepoRow{Repo: r, Asset: assets[i]})
				out[i] = row
				if options.OnRow != nil {
					options.OnRow(row)
				}
			})
		}
	}
	wg.Wait()
	return out, ctx.Err()
}

// externalTools resolves the configured tool bindings.
//
// Configurable rather than fixed because which program you reach for is
// personal, and because the useful ones are often your own scripts and
// aliases, not just the well-known tools.
func externalTools(app *App) []tui.Tool {
	var out []tui.Tool
	for _, t := range app.Cfg.EffectiveTools() {
		run := t.Run
		name := t.Name
		if name == "" {
			name = firstWord(run)
		}
		command := []string{shellPath(), "-c", run}
		if t.Interactive {
			// The command string passed to shell -lic is parsed before some
			// shells finish loading aliases. Parse only eval "$1" up front,
			// then evaluate the configured command after rc loading, so both
			// aliases (vibe) and functions (claude-plans-here) work.
			command = []string{shellPath(), "-lic", `eval "$1"`, "dev-tui-tool", run}
		}
		out = append(out, tui.Tool{
			Key: t.Key, Name: name, Command: command,
			Probe: commandRunnable(run, t.Interactive),
		})
	}
	return out
}

// commandRunnable resolves the command's first word on PATH, expanding a
// leading environment variable so "$EDITOR ." checks the editor itself. The
// returned probe is run by a bounded Bubble Tea command, never by View.
func commandRunnable(run string, interactive bool) func(context.Context) bool {
	return func(ctx context.Context) bool { return checkCommandRunnable(ctx, run, interactive) }
}

func checkCommandRunnable(ctx context.Context, run string, interactive bool) bool {
	if ctx == nil {
		ctx = context.Background()
	}
	word := firstWord(run)
	if strings.HasPrefix(word, "$") {
		word = os.Getenv(strings.TrimPrefix(word, "$"))
		if word == "" {
			return false
		}
		word = firstWord(word)
	}
	if word == "" {
		return false
	}
	if interactive {
		// Ask the configured shell after it loads its rc files; LookPath
		// cannot see aliases or functions.
		probeCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		probe := exec.CommandContext(probeCtx, shellPath(), "-lic",
			`command -v "$1" >/dev/null 2>&1`, "dev-tool-probe", word)
		return probe.Run() == nil
	}
	if filepath.IsAbs(word) {
		_, err := os.Stat(word)
		return err == nil
	}
	_, err := exec.LookPath(word)
	return err == nil
}

func firstWord(s string) string {
	f := strings.Fields(s)
	if len(f) == 0 {
		return ""
	}
	return f[0]
}

func shellPath() string {
	if s := os.Getenv("SHELL"); s != "" {
		return s
	}
	return "/bin/sh"
}

// remoteCachePath is private because the inventory can contain names and URLs
// of private repositories.
func remoteCachePath() string {
	return filepath.Join(config.CacheHome(), "dev", "remotes.json")
}

func remoteCacheSourceID(app *App) string {
	parts := []string{
		"forge-source-v1",
		"GH_HOST=" + os.Getenv("GH_HOST"),
		"GITLAB_HOST=" + os.Getenv("GITLAB_HOST"),
		"GLAB_HOST=" + os.Getenv("GLAB_HOST"),
	}
	for _, target := range app.Cfg.Forge.AzureDevOps {
		parts = append(parts, "azure="+target.Organization+"\x00"+target.Project)
	}
	sort.Strings(parts)
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return fmt.Sprintf("%x", sum[:])
}

// cachedRemoteRows reads only the private JSON cache — no repository scan or
// subprocess — so it is safe on the startup path. Local clone markers are
// filled when the background local inventory arrives.
func cachedRemoteRows(app *App) ([]tui.RemoteRow, bool, bool) {
	cache, ok := forge.LoadCacheAny(remoteCachePath())
	sourceID := remoteCacheSourceID(app)
	if !ok || cache.SourceID != sourceID {
		return nil, false, false
	}
	out := make([]tui.RemoteRow, 0, len(cache.Repos))
	for _, rr := range cache.Repos {
		out = append(out, tui.RemoteRow{Repo: rr})
	}
	return out, true, !cache.FreshFor(app.Cfg.Forge.CacheTTL.Duration, sourceID)
}

// cachedRemotesForRepoRows uses the local repo data the dashboard already
// collected, avoiding another process-spawning scan on startup.
func cachedRemotesForRepoRows(app *App, locals []tui.RepoRow) ([]tui.RemoteRow, bool) {
	cache, ok := forge.LoadCacheAny(remoteCachePath())
	if !ok || !cache.FreshFor(app.Cfg.Forge.CacheTTL.Duration, remoteCacheSourceID(app)) {
		return nil, false
	}
	return matchRemoteRepoRows(cache.Repos, locals), true
}

func matchRemoteRepoRows(remoteRepos []forge.RemoteRepo, locals []tui.RepoRow) []tui.RemoteRow {
	byRemote := map[string]tui.RepoRow{}
	ambiguous := map[string]bool{}
	for _, r := range locals {
		if r.RemoteForge == forge.Unknown || r.RemoteName == "" {
			continue
		}
		key := string(r.RemoteForge) + "/" + strings.ToLower(r.RemoteName)
		if ambiguous[key] {
			continue
		}
		if _, exists := byRemote[key]; exists {
			delete(byRemote, key)
			ambiguous[key] = true
			continue
		}
		byRemote[key] = r
	}
	out := make([]tui.RemoteRow, 0, len(remoteRepos))
	for _, rr := range remoteRepos {
		row := tui.RemoteRow{Repo: rr}
		if local, ok := byRemote[string(rr.Forge)+"/"+strings.ToLower(rr.FullName)]; ok {
			row.LocalPath, row.LocalName = local.Repo.Path, local.Repo.Display()
			row.LocalKind = catalog.KindRepository
			if local.Asset != nil {
				row.LocalKind = local.Asset.Kind
			}
		}
		out = append(out, row)
	}
	return out
}

// cachedRemotes returns a fresh, already-local-matched cache for instant TUI
// navigation. Local paths are recomputed rather than cached because clones can
// move independently of the forge inventory.
func cachedRemotes(ctx context.Context, app *App) ([]tui.RemoteRow, bool) {
	cache, ok := forge.LoadCacheAny(remoteCachePath())
	if !ok || !cache.FreshFor(app.Cfg.Forge.CacheTTL.Duration, remoteCacheSourceID(app)) {
		return nil, false
	}
	return matchRemoteLocals(ctx, app, cache.Repos), true
}

func cachedRemotesAny(ctx context.Context, app *App) ([]tui.RemoteRow, forge.Cache, bool) {
	cache, ok := forge.LoadCacheAny(remoteCachePath())
	if !ok || (cache.SourceID != "" && cache.SourceID != remoteCacheSourceID(app)) {
		return nil, forge.Cache{}, false
	}
	return matchRemoteLocals(ctx, app, cache.Repos), cache, true
}

// collectRemotes aggregates configured forge CLIs, caches the normalised response, then
// marks remotes that already have a checkout under the configured scan roots.
// Calls run concurrently so one slow forge does not serialise the other.
type remoteCollectOptions struct {
	Locals       []tui.RepoRow
	LocalsSet    bool
	Providers    []forge.Forge
	ProvidersSet bool
}

func collectRemotes(ctx context.Context, app *App) ([]tui.RemoteRow, error) {
	return collectRemotesWithOptions(ctx, app, remoteCollectOptions{})
}

func collectRemotesForRows(ctx context.Context, app *App, locals []tui.RepoRow) ([]tui.RemoteRow, error) {
	return collectRemotesWithOptions(ctx, app, remoteCollectOptions{Locals: locals, LocalsSet: true})
}

func collectRemotesWithOptions(ctx context.Context, app *App, options remoteCollectOptions) ([]tui.RemoteRow, error) {
	type result struct {
		kind  forge.Kind
		repos []forge.RemoteRepo
		err   error
	}
	sourceID := remoteCacheSourceID(app)
	matchRows := func(repos []forge.RemoteRepo) []tui.RemoteRow {
		if options.LocalsSet {
			return matchRemoteRepoRows(repos, options.Locals)
		}
		return matchRemoteLocals(ctx, app, repos)
	}
	providers := options.Providers
	if !options.ProvidersSet {
		providers = configuredForges(app)
	}
	ch := make(chan result, len(providers))
	var wg sync.WaitGroup
	available := 0
	var unavailable []error
	expected := map[forge.Kind]bool{}
	var unavailableKinds []forge.Kind
	for _, f := range providers {
		if !f.Available() {
			// GitHub and GitLab remain opportunistic, but an explicit Azure
			// target should report why it did not contribute any repositories.
			if f.Kind() == forge.AzureDevOps {
				unavailable = append(unavailable, &forge.ErrNoCLI{Kind: forge.AzureDevOps, Bin: "az"})
				expected[f.Kind()] = true
				unavailableKinds = append(unavailableKinds, f.Kind())
			}
			continue
		}
		expected[f.Kind()] = true
		available++
		wg.Add(1)
		go func(f forge.Forge) {
			defer wg.Done()
			r, err := f.ListRepos(ctx)
			ch <- result{kind: f.Kind(), repos: r, err: err}
		}(f)
	}
	wg.Wait()
	close(ch)
	if available == 0 {
		if cached, ok := forge.LoadCacheAny(remoteCachePath()); ok && cached.SourceID == sourceID {
			rows := matchRows(cached.Repos)
			if len(unavailable) > 0 {
				return rows, errors.Join(unavailable...)
			}
			return rows, fmt.Errorf("no supported forge CLI is installed")
		}
		if len(unavailable) > 0 {
			return nil, errors.Join(unavailable...)
		}
		return nil, fmt.Errorf("no supported forge CLI is installed")
	}

	old, _ := forge.LoadCacheAny(remoteCachePath())
	if old.SourceID != sourceID {
		old = forge.Cache{}
	}
	byProvider := map[forge.Kind][]forge.RemoteRepo{}
	statuses := map[forge.Kind]forge.ProviderStatus{}
	for _, r := range old.Repos {
		byProvider[r.Forge] = append(byProvider[r.Forge], r)
	}
	for kind, status := range old.Providers {
		statuses[kind] = status
	}
	errs := append([]error(nil), unavailable...)
	successful := 0
	now := time.Now().UTC()
	for _, kind := range unavailableKinds {
		status := statuses[kind]
		status.Error = "provider CLI unavailable"
		statuses[kind] = status
	}
	for res := range ch {
		if res.err != nil {
			errs = append(errs, res.err)
			status := statuses[res.kind]
			status.Error = res.err.Error()
			if len(byProvider[res.kind]) == 0 && len(res.repos) > 0 {
				byProvider[res.kind] = res.repos
				status.FetchedAt = now
				status.Complete = false
			}
			statuses[res.kind] = status
			continue
		}
		successful++
		byProvider[res.kind] = retainRemoteMetrics(byProvider[res.kind], res.repos)
		statuses[res.kind] = forge.ProviderStatus{FetchedAt: now, Complete: true}
	}
	var remoteRepos []forge.RemoteRepo
	complete := true
	providerStatuses := map[forge.Kind]forge.ProviderStatus{}
	for kind := range expected {
		status, ok := statuses[kind]
		if !ok || !status.Complete {
			complete = false
		}
		if ok {
			providerStatuses[kind] = status
		}
		remoteRepos = append(remoteRepos, byProvider[kind]...)
	}
	sortRemoteRepos(remoteRepos)
	if successful > 0 {
		_ = forge.SaveCacheStateContext(ctx, remoteCachePath(), forge.Cache{
			Version: forge.CacheVersion, SourceID: sourceID, FetchedAt: now, Complete: complete,
			Providers: providerStatuses, Repos: remoteRepos,
		})
	}
	return matchRows(remoteRepos), errors.Join(errs...)
}

func sortRemoteRepos(repos []forge.RemoteRepo) {
	sort.SliceStable(repos, func(i, j int) bool {
		if !repos[i].UpdatedAt.Equal(repos[j].UpdatedAt) {
			return repos[i].UpdatedAt.After(repos[j].UpdatedAt)
		}
		return repos[i].Label() < repos[j].Label()
	})
}

func configuredForges(app *App) []forge.Forge {
	providers := forge.All()
	if app == nil || len(app.Cfg.Forge.AzureDevOps) == 0 {
		return providers
	}
	targets := make([]forge.AzureDevOpsTarget, 0, len(app.Cfg.Forge.AzureDevOps))
	for _, target := range app.Cfg.Forge.AzureDevOps {
		targets = append(targets, forge.AzureDevOpsTarget{
			Organization: target.Organization,
			Project:      target.Project,
		})
	}
	return forge.All(forge.NewAzureDevOps(targets))
}

func matchRemoteLocals(ctx context.Context, app *App, remoteRepos []forge.RemoteRepo) []tui.RemoteRow {
	locals, _ := repo.Discover(ctx, app.Cfg.DiscoveryRoots(), repo.DefaultOptions())
	assets, _, assetErr := joinRepoAssets(app, locals)
	if assetErr != nil {
		app.warnf("could not join catalog metadata to remote locals: %v", assetErr)
		assets = make([]*catalog.Entry, len(locals))
	}
	type localMatch struct {
		repository repo.Repo
		asset      *catalog.Entry
	}
	localByRemote := map[string]localMatch{}
	ambiguous := map[string]bool{}
	for index, r := range locals {
		if r.Bare {
			continue
		}
		kind, name := forge.IdentityFromURL(gitx.RemoteFromConfig(r.CommonDir, "origin"))
		if kind == forge.Unknown || name == "" {
			continue
		}
		key := string(kind) + "/" + strings.ToLower(name)
		if ambiguous[key] {
			continue
		}
		if _, exists := localByRemote[key]; exists {
			delete(localByRemote, key)
			ambiguous[key] = true
			continue
		}
		localByRemote[key] = localMatch{repository: r, asset: assets[index]}
	}
	out := make([]tui.RemoteRow, 0, len(remoteRepos))
	for _, rr := range remoteRepos {
		row := tui.RemoteRow{Repo: rr}
		if local, ok := localByRemote[string(rr.Forge)+"/"+strings.ToLower(rr.FullName)]; ok {
			row.LocalPath, row.LocalName = local.repository.Path, local.repository.Display()
			row.LocalKind = catalog.KindRepository
			if local.asset != nil {
				row.LocalKind = local.asset.Kind
			}
		}
		out = append(out, row)
	}
	// Linked-worktree Tries are intentionally absent from repo.Discover's project
	// inventory, so use their explicit catalog identity as a second safe source.
	applyCatalogRemoteMatches(app, out)
	return out
}

func applyCatalogRemoteMatches(app *App, rows []tui.RemoteRow) {
	if app == nil || app.Catalog == nil || len(rows) == 0 {
		return
	}
	entries, diagnostics, err := app.Catalog.ListWithDiagnostics()
	if err != nil {
		app.warnf("could not read catalog for remote matching: %v", err)
		return
	}
	for _, diagnostic := range diagnostics {
		app.warnf("%s", diagnostic.Error())
	}
	if len(diagnostics) > 0 {
		return
	}
	host := config.Hostname()
	byIdentity := make(map[string][]*catalog.Entry)
	for _, entry := range entries {
		location, ok := entry.LocationFor(host)
		if !ok || location.State != catalog.LocationPresent || entry.RemoteIdentity == "" ||
			liveCatalogLocationPath(location) == "" {
			continue
		}
		byIdentity[entry.RemoteIdentity] = append(byIdentity[entry.RemoteIdentity], entry)
	}
	for index := range rows {
		identity := catalog.NormalizeRemoteIdentity(rows[index].Repo.CloneURL)
		matches := byIdentity[identity]
		if identity == "" || len(matches) != 1 {
			continue
		}
		location, _ := matches[0].LocationFor(host)
		rows[index].LocalPath = liveCatalogLocationPath(location)
		rows[index].LocalName = matches[0].Name
		rows[index].LocalKind = matches[0].Kind
	}
}

func liveCatalogLocationPath(location catalog.Location) string {
	for _, candidate := range []string{location.CurrentPath, location.RealPath} {
		if candidate == "" {
			continue
		}
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
	}
	return ""
}

func prepareTUINoteEdit(app *App, n *note.Note) (tui.NoteEdit, error) {
	tmp, err := os.CreateTemp("", "dev-note-*.md")
	if err != nil {
		return tui.NoteEdit{}, err
	}
	path := tmp.Name()
	if _, err := io.WriteString(tmp, n.Body); err != nil {
		_ = tmp.Close()
		_ = os.Remove(path)
		return tui.NoteEdit{}, err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(path)
		return tui.NoteEdit{}, err
	}
	proc, _, err := editorProcess(path, "")
	if err != nil {
		_ = os.Remove(path)
		return tui.NoteEdit{}, err
	}
	return tui.NoteEdit{
		Command: proc,
		Complete: func(runErr error) error {
			if runErr != nil {
				_ = os.Remove(path)
				return runErr
			}
			body, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("read edited body (preserved at %s): %w", path, err)
			}
			if strings.TrimSpace(string(body)) == "" {
				_ = os.Remove(path)
				return fmt.Errorf("edited note body is empty; not saved")
			}
			_, err = app.Notes.Update(context.Background(), n.ID, n.Revision(), string(body), n.Tags)
			if err != nil {
				return fmt.Errorf("save edited note: %w; edited body preserved at %s", err, path)
			}
			_ = os.Remove(path)
			return nil
		},
	}, nil
}
