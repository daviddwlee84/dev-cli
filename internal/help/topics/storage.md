# State, data, and cache locations

`dev` follows XDG and separates intent, durable observations, and regenerable
cache so cleanup cannot erase the wrong thing. `paths.state_dir` defaults to
`$XDG_DATA_HOME/dev` and may be overridden in config.

| Path | Contains | Reconstructible? |
|---|---|---|
| `$XDG_CONFIG_HOME/dev/config.toml` | user policy | no |
| `$XDG_CONFIG_HOME/dev/remotes.toml` | SSH fleet inventory/auth sources | no |
| `<state_dir>/tasks/*.toml` | state/owner/next/task note | partially |
| `<state_dir>/assets/*.toml` | catalog identity, metadata summary, experiment lifecycle | partially |
| `<state_dir>/stats.db` | Git backfill, session samples, WakaTime imports | not always |
| `<state_dir>/notes/<repo-id>/*.md` | multiple timestamped repository thoughts | no |
| `$XDG_CACHE_HOME/dev/notes.db` | note full-text search index | yes |
| `$XDG_CACHE_HOME/dev/remotes.json` | complete versioned forge inventory | yes |
| `$XDG_CACHE_HOME/dev/fleet/v1/` | last successful per-host dev snapshots | yes |
| `$XDG_CACHE_HOME/dev/gitignore/` | fetched GitHub templates | yes |

These note-like fields have different scopes:

- task `--next` is the next executable action;
- `dev work park --note` records context on one task;
- `dev repo mark --note` stores one catalog metadata summary;
- `dev repo note` stores multiple durable observations attached to a repository.

Inspect paths:

```bash
dev self config path
dev activity stats path
dev repo note path --all
dev self cache path
dev self cache list
```

Clear only regenerable cache:

```bash
dev self cache clear remote
dev self cache clear notes
dev self cache clear fleet
dev self cache clear gitignore
dev self cache clear licenses
dev self cache clear all
```

Clear durable stats only with an explicit scope and confirmation:

```bash
dev activity stats clear --repo api
dev activity stats clear --source git
dev activity stats clear --repo api --source wakatime
dev activity stats clear --all
```

`stats.db` is not called a cache because session samples and WakaTime imports
may not be reconstructible. Git-derived rows can be regenerated with
`dev activity stats backfill [--repo api]`.

Quick notes remain ordinary Markdown and can be synced or backed up as files,
but `dev` does not synchronize them. Synchronize `state_dir/notes` together
with the catalog assets when stable repository attachment must travel between
hosts. `notes.db` contains full note bodies for search. Note files and the index
use mode 0600 on Unix; Windows privacy follows the containing directory's ACL.
The index is still disposable: `dev self cache clear notes` followed by
`dev repo note search ...` rebuilds it from Markdown.


REPOS display snapshots (`repos-v1.json`) and dated skill-source comparisons
(`skill-checks-v1.json`) are disposable: `dev self cache clear repos|skills` clears
one, and `all` includes both. Management receipts under `<state_dir>/skills/runs`
are operation records. Heatmap backfill checkpoints live with durable stats;
clearing Git stats resets the matching checkpoints, while cache clearing does
not touch activity or receipts.

For history retention, reviewed knowledge and source-package boundaries, see
`dev help ai-artifacts`.

## Development storage

`dev disk` shows the ten largest entries. `dev disk scan` reports all nonempty
buckets in configured repositories, initialized submodules, registered worktrees
and known development caches. Use `--repo NAME` to scope to a repository, or
repeat `--path DIR` to measure explicit paths instead of default discovery.
Combine them to include both. Git metadata and symbolic links are skipped.
Nested buckets own their bytes, so a parent row excludes separately listed
children. Rust build directories need a Cargo manifest or build marker.
Use `--path` for unusual build roots and scratch directories.

```sh
dev disk volumes --json
dev disk scan --kind rust --top 20 --older-than 14d --min-size 100MiB --refresh
dev disk advise --path ~/datasets
dev self cache clear size --dry-run
```

`--kind` accepts rust, python, node, go, data, dev and other. Filters apply
before ranking. Modification times give no proof of last use. Measurements
may be cached locally for two minutes. Explicit paths bypass that cache.
Each JSON report includes `volumes`, `items`, `measured_at`, `cached` and
`warnings`. File sizes exclude directory overhead. Where available,
`allocated_bytes` counts hard links once and `estimated_reclaimable_bytes`
excludes multiply linked files. Null means unknown or unsuitable for an
estimate. Clones and snapshots can reduce actual savings.

`dev disk advise` favors SSDs for builds and frequently used models. Consider
a separate disk for cold datasets only after backup. Below 10% or 20 GiB free
triggers a warning, below 5% or 10 GiB is critical. macOS and Linux report
volume relationships when available. Check `physical` and `backing_mount`
before adding capacities. Windows retains logical scans with unknown device
details. No disk command deletes or relocates files. Cache clear without
`--dry-run` removes selected dev caches immediately.
