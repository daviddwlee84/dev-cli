---
description: 尋找 dev-cli command groups、產生式精確 flags、configuration layers 與穩定 automation surfaces。
authority: project
status: generated-plus-authored
verified_on: 2026-09-24
lang: zh-TW
---

# 命令與設定

`dev git submodule add [source] [path]` 與 `dev repo add-as-submodule` 共用
`--parent`、`--checkout=pinned|default-branch`、pinned 專用的 `--ref`、
`--submodules=recursive|none`、`--dry-run`、`--yes`、`--json`。只 stage 新增的
metadata／gitlink，失敗回報部分結果 phase；見 [Submodule 工作區](../guides/submodule-workspaces.zh-TW.md)。

Clone／worktree acquisition 共用 `[submodules] init = "recursive"`（或 `"none"`）與 `develop = ["path"]`，`.dev-cli/config.toml` 可覆寫。CLI 提供 `--submodules`、可重複的 `start --submodule`／`--submodule-base`，以及明確清理旗標 `--recursive`。見 [Submodule 工作區](../guides/submodule-workspaces.md)。

!!! note "術語規則"
    有公認中文譯名且本文使用中文時，首次以「中文 (English original)」呈現。產品名稱與 Git／CLI／agent domain terms 可直接保留英文；沒有公認譯名不得自創。程式碼、API／tool 名稱、CLI flag、套件名與路徑一律不翻譯。

用人工整理的 map 理解 intent，再用 embedded generated reference 查精確 flags。Generated block 來自 binary 的 Cobra command tree，並由 `dev agent skill sync --check` 驗證。

## Command map

Root 列出 17 個主要入口；既有頂層命令保留為永久捷徑，arguments、輸出與
completion 保持相容。`dev help --tree` 預設展開兩層，`--depth 0` 展開全部，
可追加命令路徑聚焦子樹，用 `--aliases` 顯示捷徑。見 [v0.3 遷移指南](cli-v0.3.zh-TW.md)。

| 目標 | Commands |
|---|---|
| 追蹤工作 | `work list/start/park/resume/done/adopt/retire/sweep` |
| Repository／Remote | `repo list/context/new/clone/fork/setup/open/cd/browse/sync/remote/mark`, `repo bootstrap`, `repo note …`, `repo flow [repo]` |
| 實驗 | `tries try/open/list/graduate/demote`, `tries deprecate/reactivate/archive/restore/delete` |
| Git 與 checkout 支援 | `git uncommit/recommit/pull-rebase/amend-all/setup`, `git ignore`, `git worktree …`, `git submodule …`, `git hygiene …` |
| Coding agent 支援 | `agent skill …`, `agent mcp …`, `agent instructions …`, `agent prompt …`, `agent artifact …`, `agent artifact prepare` |
| 活動 | `activity journal`, `activity stats …` |
| dev 安裝與設定 | `self config …`, `self cache …`, `self doctor`, `self version`, `self upgrade`, `self completion`, `self shell-init`, `self feedback …` |
| 獨立入口 | `snippet`, `ssh`, `fleet`, `dotfile`, `pr`, `summary`, `triage`, `status`, `tui`, `help` |


已安裝 binary 的精確資訊請執行 `dev <command> --help`；本站描述的是 freshness metadata 指定的 repository version。

## Repository shell 導覽（v0.3.3）

`dev repo cd lazyset` 等同 `dev repo open lazyset --runtime none`。
名稱／路徑解析、completion 與錯誤行為共用 `repo open`，但即使設定檔或
全域旗標指定其他 runtime，也固定使用 no-multiplexer backend；不更動
其他命令的 runtime 設定。已安裝 shell wrapper 時會切換目前 shell 的目錄；
沒有 wrapper 時則印出正確 quoting 的 `cd` 指令。

`repo open` 與 `repo cd` 都可以省略 repository：在互動式 terminal 中會開啟設定的
fuzzy picker（reference 對到多個 repository 時也一樣），非互動呼叫則維持錯誤。
Repository completion 會以不分大小寫方式比對 `Category/Name`，且在 bare
repository name 唯一時也會提供它，因此 `dev repo open 3d-<TAB>` 會為
`Personal/3d-printing` 補完成 `3d-printing`。

## 按需閱讀 Help（v0.2.24）

`dev --help` 列出指令；精確語法與 flags 查相關 leaf command 的 `--help`，
使用流程查 `dev help <topic>`。Dashboard 按 `?` 或點 footer 的 **Help**
開啟目前分頁的 **Keys**、**Guide**、**Manual**；Manual 與 CLI help 共用
所有內嵌主題及 workflow TL;DR。詳見
[目前分頁的 Help](../guides/tui-repos-bootstrap.zh-TW.md)。

Bundled skill 的短入口只放核心用途、必要邊界與進階 reference 的條件連結。
`dev --skill`、`dev agent skill print` 與 `dev agent skill install` 寫入的 `SKILL.md`
仍逐 byte 相同。安裝會保留完整 references，但 agent 不必預先載入；只有
進階協作、retirement、provisioning、SSH 或 transfer 工作才讀對應文件。

值為 true 的 `dev --skill`、`dev agent skill print` 與 `dev help` 直接印出內嵌
內容，不載入應用程式 config、不檢查 release、不刪除 Windows 升級遺留
binary。錯誤的 arguments、flags 或 color 值仍會失敗；`--skill=false`
維持一般啟動流程。本次不新增 CLI flags 或 JSON 欄位。

## Graduate 介面（v0.3.1）

`dev tries graduate [try]` 保留 `--name`、`--category`，新增 `--yes`／`-y`、
`--remote-url`、`--forge auto|github|gitlab|none`、`--namespace`、
`--visibility private|public|internal`；既有 `--remote`、`--private`、`--push`
繼續支援。TTY 使用審閱 wizard，除非 `--yes` 或 `--dry-run` 選擇直接路徑；
非 TTY 直接執行。Remote 保留規則、各模式預設與部分失敗見
[Try 畢業](../guides/try-graduation.zh-TW.md)。Try JSON 新增可選
`experiment.graduated_name`，既有 schema-1 欄位不變。

## 高價值 structured interfaces

```bash
dev work list --json
dev repo list --json
dev repo context [repo] --json
dev repo remote --json
dev fleet machine-id <host> --json
dev fleet files [repo-or-path] --to <host> --json
dev repo new NAME --json
dev repo clone <ref> --json
dev repo setup [repo-or-path] --preset PRESET --json
dev repo note list [repo] --json
dev repo note search <query> --json
dev repo note show <note-id> --json
dev ssh init --json
dev ssh list --json
dev ssh list --format tsv
dev ssh show <alias> --json
dev ssh setup <alias> --dry-run --json
dev ssh probe <alias> --json
dev ssh remove <alias> --dry-run --json
dev agent skill list --all --json
dev agent mcp list --all --json
dev pr list --json
dev agent prompt list --json
dev agent prompt render <pr-triage|session-close|workspace-closeout>
dev work sweep --ephemeral-worktrees --json
dev git hygiene report --json
dev repo bootstrap --json
```

不要解析 human table，應優先使用 JSON 或 agent-ready Markdown context。Table 針對 terminal 最佳化，columns/width 可能變化，但 structured contract 不一定改變。`repo context --json` 是 additive schema-v1 report：unavailable facts 保持 null/error entries 並附 explicit provenance，不會變成 zero values。`fleet files --json` 是 content-free output，絕不包含 file hash 或 body。

`dev agent skill list --json` 保留既有 array 與 keys，只新增 repository、checkout、installation、presence/integrity、registry 與 lock metadata。`dev agent mcp list --json` 從 `servers`/`diagnostics`/`coverage` envelope 起版；exact Claude local row 另有 `local_project_path`。每個 server field 都已 sanitized。Declaration state 可包含 Claude documented project approvals，但不得解讀為 health 或一般化的 effective merged config。

每個 `dev repo list --json` row 都包含 `notes.count`。最新 note 存在時，同一 object 會加入 `notes.latest_id`、`notes.latest_preview` 與 `notes.latest_updated`；count 為零時省略這些 optional fields。`dev repo note list --json` 與 `dev repo note search --json` 回傳完整 note records 的 arrays，`dev repo note show --json` 則回傳一筆完整 record。

## SSH host 與 fleet contracts

`dev ssh` 維持 OpenSSH authority，只擁有 exact root
`Include ~/.ssh/dev.d/*.conf`、canonical `~/.ssh/dev.d/<alias>.conf` files，以及
explicit generated fleet registration。`ssh init` 沒有 `--apply` 時只回報。
`ssh list` 與 completion 都是 static，絕不執行 `ssh`、`Match exec`、resolver、
agent 或 network；`ssh show` 刻意使用 plain `ssh -G`，`ssh probe` 則執行一次
sharing disabled 的 fresh BatchMode login。

`ssh setup` 用一個 command 處理 new/managed/foreign alias。Connection flags
（`--hostname`、`--user`、`--port`、`--proxy-jump`、`--identity-file`、
`--identities-only`）只適用 new 或 managed alias。`--config-only` 在 local
verification 後停止。Public-key bootstrap 使用 `--key` 或 `--generate-key`；互動執行
未帶兩者時會開啟 key picker（本機 keys、generate 或路徑）。Noninteractive full setup
必須提供其一並加上 `--target-os`，noninteractive 軟體 key generation 需要
`--no-passphrase`。Route/platform controls 是 `--hop-os`、
`--install-on-working-jump` 與 `--windows-admin-authorized-keys`。`--dry-run`
不執行 OpenSSH evaluation、network access、generation 或 write。`--fleet` 是
fresh ordinary alias login 後才執行的 explicit final step；`--fleet-name` 不會
imply 它。Dry-run 明確選取 agent key 時，仍可能查詢該本機 SSH agent。

本機 `--generate-key` 接受 `--key-type ed25519|ed25519-sk|ecdsa-sk`（預設 `ed25519`）。
FIDO type 另有 `--sk-provider internal|<absolute library>`、`--sk-resident`、
`--sk-verify-required`、`--sk-application ssh:...`；不能套用到既有 key／agent／認證模式。
SK generation 要求原生互動確認，工具／裝置能力未知時會明確回報，不會保證已就緒。
已知不相容的 toolchain 會被擋下；審閱過的自訂 toolchain 可嘗試操作，但不做被動硬體探測。
Managed alias 使用 v2 `SecurityKeyProvider`。Fleet-source profile import 期間的新硬體
產生，以及自動 `apple-secure-enclave` 建立仍不可用。Local-file 結果與 hardware
created／unknown 分開回報；不會自動重試 enrollment 或刪除 credential。
詳見 [SSH hardware keys](../guides/ssh-hosts.zh-TW.md)。

每個 SSH JSON form 都輸出一個含 `schema_version`、`kind` 與 stable
status/action/error codes 的 object；operational failure 仍輸出一份 safe document，
child diagnostic 留在 stderr。Kinds 是 `ssh_init_plan|ssh_init_result`、
`ssh_list`、`ssh_show`、`ssh_setup_plan|ssh_setup_result`、`ssh_probe` 與
`ssh_remove_plan|ssh_remove_result`。`ssh list --format tsv` 每個 definition 一列，
共有六欄：alias、status、ownership、source、line、comma-separated fleet names。
Schema、partial/unknown outcome 與 no-private-key/no-revocation boundary 請見
[SSH Host 設定與佈建](../guides/ssh-hosts.zh-TW.md)。

Fleet 的 durable input 是 merge，不是單一 file：先載入 user-authored primary
`remotes.toml`，再依 lexical order 載入 strict dev-owned sibling
`remotes.d/ssh-<alias>.toml` fragments，最後 apply defaults。
`remote_os = "posix"|"windows"` 決定 target launcher/path semantics，也納入 cache
identity。`dev fleet config show` 印 effective merge、redact secret 並標示 generated
origin；`config edit` 與 TUI edit action 仍只開 primary file。Generated fragments
由 `dev ssh setup/remove --fleet` 擁有，且不能包含 `machine_id`。

`dev fleet machine-id <host>` 執行 content-free `_capability` exchange，只回報
`unpinned`、`match` 或 `mismatch`，絕不寫入 optional UUID pin。`dev fleet files`
在 explicit `--apply` 前保持 report-only；它使用分開的 `[local_files].include`／
`--file` allowlist，apply 需要 matching pin，且 `--yes` 絕不 imply `--replace`。
Windows transport 允許 capability helper 做 identity diagnostics，但在 content
送出前 block native file payload helpers。

### Pull-request schema 與 effective scope

`dev pr list --json` 輸出 object，包含 `schema_version: 1`、`generated_at`、
`scope`、`state`、`roles`、optional normalized `repositories`、provider readiness、
`warnings` 與 `pull_requests`。即使仍有 useful rows，partial role/provider failure 也會出現在
`warnings`。`scope` 是實際執行的 surface：account/all 要求
merged/closed/all 時，collection 會 narrow 到 local，JSON 回報 `"local"`。
`--repo` 同時 filter account rows 與 local query targets。Personal local
inventory 對每個 repository 的每個 requested role（預設 author 與 reviewer）可能各發
一個 paginated query。每一列都帶 provider `host`；local enterprise remote 的 host 若與
`GH_HOST`／`GITLAB_HOST` 不同，會被報告而不是查到錯誤 endpoint。完整 GitHub row 也會帶 optional `head_repo` 與
`is_cross_repository`；local evidence 依 source repository join，若 source 已刪除或未知，
絕不 fallback 到 target repository 中同名但無關的 branch。

Request 的 optional `local` object 把 task intent 與 live checkout health 分開。
它包含 `expected_branch`、observed `live_branch`，以及互相獨立的
`branch_checked_out`、`checkout_exists`、`worktree_registered`、
`status_available` booleans，另有 optional `status_error`。只有 expected branch
確實被證明 checked out 且 status available 時才出現 optional `git`；其中包含
`dirty`、`ahead`、`behind` 與 optional `upstream`。Missing/cold/unregistered status
因此不會透過 zero value 看似 clean。Schema 1 是 add-only。

### PR actions 與 repository pagination

`dev pr list --scope repo --repo github:owner/name` 新增 explicit single-repo
surface，也接受 repository URL。既有 account/local scope 仍接受 bare `owner/name`，但
新 scope 不會用它猜 provider。Repository scope 預設包含所有作者，支援
`--role all|author|reviewer|author,reviewer`、`--page-size`（預設 50）與 opaque
`--cursor`。續讀必須保持 account、repository、state、role、page size 相同。新增的
`pagination` object 包含 `next_cursor`、`complete`、`total`、`total_lower_bound`、
`relationship`；下限不是 exact total。

`dev pr view <URL> [--json|--web]`、`diff <URL> [--no-pager|--web]` 與
`checkout <URL>` 共用 exact provider URL resolution。Checkout 支援 `--repo`、
`--source-remote`、`--try`、`--clone [--path PATH]`、`--provision`、`--dry-run`、
`--no-open`、`--json`，不建立 task 或 fork。`merge <URL> --squash
[--sync-base none|ff-only|rebase]` review immediate merge；`sync-base <URL>
--strategy ff-only|rebase` 可獨立更新 confirmed merged request 的 base。兩者都接受
`--repo`、`--dry-run`、`--yes`、`--json`；JSON 不省略確認。見 [PR workflow](../guides/pull-request-inbox.zh-TW.md)。

Dashboard PR page 使用獨立的 session freshness 設定：

```toml
[tui.remote.prs]
large_repo_threshold = 50
page_size = 50
cache_ttl = "5m"
```

以上是 effective defaults，不改變 `forge.cache_ttl` 的 repository inventory／statistics
policy。Zero 使用 PR defaults；負值及超過 100 的 page size 會被拒絕。

### Ephemeral-worktree report 與 apply contract

`dev work sweep --ephemeral-worktrees --json` 輸出一個 object，包含
`schema_version: 1`、generation time、canonical repository/common-dir identity、
provider inactivity threshold、explicit-base/branch-deletion request、sorted
capabilities/diagnostics/candidates 與 summary counts。Candidate 只包含 validated
provider/run/agent IDs、normalized states/times、worktree path/branch/registry
HEAD、live Git facts 與 counts、task/artifact/caller/runtime facts、stable checks/
classification、獨立 branch-deletion audit、planned actions 與 stable fingerprint。
它絕不包含 metadata filenames 或 prompt、script、log、result-body、transcript
content。Empty collections 一律是 arrays；schema 1 是 add-only。

Candidate 另有 `provider-git-identity` check。只有 source 記錄 branch、HEAD、
common-dir 與 opaque non-replayable registration generation，且 live collection
獨立比對一致時才 eligible。Claude Code 2.1.259 不記錄該 identity，因此目前 Claude
Workflow candidate 會把此 check 顯示為 `unknown` 並保持 report-only。Path/name/GitDir
reuse 不會被接受為 identity。

JSON form 僅供 report；`--json --apply` 會被拒絕。Human apply 要求 interactive
terminal，且每個 eligible candidate 都要個別確認。它拒絕 `--yes`、
`--close-unknown`、`--assume-no-runtime`，也拒絕搭配 `--no-runtime` apply。
`--stale-days` 指 provider inactivity（預設 14、最小 1），不是 commit age。
`--ephemeral-worktrees` 與 `--merged-worktrees` 互斥。

Branch 預設保留，包括含有 base-unique commits 的 branch。`--delete-branches`
要求 `--apply` 與 explicit `--base`；只有兩個 tip 都能解析且 unchanged、branch
contained、zero unique commits 時，candidate branch action 才 safe。Apply 在
common-dir lock 下重新收集全部 proof，只接受相同 fingerprint。Result 內部有
version，狀態為 removed、partial、skipped-changed 或 failed；worktree remove 後若
branch step 失敗，會回報 partial 並保留 branch。

### Prompt recipe 與 structured behavior

`dev agent prompt list --json` 回傳 sorted recipe metadata（`name`、`summary`、`scope`、
optional `target_usage`、`context_version`）。三個 recipe 是 `pr-triage`、
`session-close` 與 `workspace-closeout`。

`dev agent prompt render <recipe>` 印出 Markdown prompt；其中 JSON envelope 含
`schema_version: 1`、recipe/context versions、generation time、host、scope、optional
target、capabilities、warnings 與 recipe context。Collection 是 read-only，missing
evidence 保持明確。

`dev agent prompt agents [--json]` 是 sorted、redacted profile inventory。Human output 有
`PROFILE DEFAULT RUN OPEN DESCRIPTION`；direct launcher 只顯示 executable basename，
shell launcher 顯示 `shell`，unavailable mode 顯示 `—`。每個 JSON object 都有
`name`、`description`、`default` 與 nested `run`／`open` object；後者包含
`configured`、`kind`（`command|shell|none`）與 `executable`。兩種 form 都不會輸出
argv、shell source、executable directories、environment、prompt text 或 config path。

| Command | Process contract |
|---|---|
| `dev agent prompt run <recipe> [--agent NAME] [--dry-run]` | Collection 前先解析 global profile 與其 run launcher；之後才啟動沒有 user stdin 的 batch process，prompt 可走 stdin/file/argv，default timeout 為 10 分鐘。 |
| `dev agent prompt open <recipe> [--agent NAME] [--dry-run]` | Collection 前先解析 global profile/open launcher，並先檢查 non-dry TTY；之後才啟動 file/argv transport、沒有 default timeout 的 foreground process。 |

`--agent` 優先；否則選 unique configured default；再不然選 sole agent。多個 agent
且沒有 default 時視為 ambiguous 並失敗。Selection 不是 mode-local：selected profile
缺少 requested mode 時會失敗，不會改用另一個 profile。Diagnostic 會列出 sorted
mode-capable profiles 並指向 `dev agent prompt agents`。Dynamic completion 會載入 parsed
`--config`、依 run/open capability 過濾 names、透過 shared completion format sanitize
description；invalid config 則得到 no candidates 與 no file completion。Dry-run 顯示
resolved mode、cwd、transport、timeout、safe command marker 與完整 prompt，不啟動任何
東西。Checkout 中的 real launch 會在 collection 提供 cwd 後受 writer-occupancy guard。
`dev` 絕不 parse reply、啟動 agent loop、改變 permission 或把 advice 當成 lifecycle
authorization。`open` 不會建立、focus 或 reuse Herdr/tmux/Zellij surface；在 Herdr 內
會留在 current pane。詳見 [Prompt handoff](../guides/prompt-handoffs.zh-TW.md)。

## Repository bootstrap

Repository setup 仍與 acquisition 分開。Acquisition 部分，`new`/`create` 會區分
plain repository name 與清楚的 clone reference：

| Command | 行為 |
|---|---|
| `dev repo new` | interactive wizard；第一個欄位可輸入新 name 或 clone reference |
| `dev repo new NAME` / `dev repo create NAME` | 建立新的 local repository；若輸入清楚的 Git URL、local Git path 或 owner/name，則改走 clone 並保留 history/remote |
| `dev repo clone [owner/name\|url]` | clone 至 configured destination，再選擇是否套 preset；setup 預設關閉 |
| `dev repo clone OWNER/REPO --fork` | 建立或重用個人 GitHub fork、clone 目前 source，並設定 fork/source remotes |
| `dev repo fork [repo-or-path]` | 將既有 checkout 連至已驗證的個人 GitHub fork；預設目前 repository |
| `dev repo setup [repo-or-path]` | repeat-safely merge native initializers 與 preset files 至既有 clean checkout；預設目前 repository，沒有明確要求時不 commit |

改走 clone 的 `new` 會保留 source `origin`，因此拒絕 new-upstream creation flags；也會
拒絕 `--template*`，因為後者的明確語意是「把 content 複製進 fresh history」。

`new`、`clone` 與 `setup` 的 controls 包含 `--preset`、可重複的 `--component`、`--path`、用 `--set` 傳入 typed input、用
`--enable`/`--disable` 選擇 item、`--check-in <auto|commit|stage|none>`、
`--dry-run`、`--yes`、`--json`，以及 `--handoff <stay|cd|open|start>`。
`repo new` 另支援 `--template`、`--template-ref`、`--template-subdir`。JSON mode
不互動，也不會改變 directory 或開啟 runtime。Dry-run 不會修改 target repository；
clone setup 必須等 clone 存在後才能產生詳細 plan。每個 command 實際支援的精確 flags
請看下方 generated reference。

Fork commands 需要已登入的 `gh`，目標限於該使用者的個人 GitHub account。重用既有
fork 前會驗證它與 source 的關係。Fork acquisition 會 clone 目前 source，因此不會
從可能過時的 fork head 開始。完成後 `origin` 指向 fork，`upstream` 指向 source。
既有 checkout 優先從 `upstream`、其次 `origin` 辨識 source；可用
`repo fork --source-remote NAME` 明確選擇。Native remote rename 會保留 branch
pull target 的 repository identity。`remote.pushDefault` 設為 `origin`，原本指向
source 的 branch `pushRemote` overrides 也會改指 fork；remote 衝突或指向無關目標的
explicit push 設定會阻擋套用。

兩種 fork 流程都支援 `--dry-run`、`--json` 與 `--yes`。Dry-run 會讀取 local 與
GitHub state，但不修改；非互動修改需要 `--yes`。Fork 不會隱含執行 setup、push
branch 或開 PR。部分完成時，會保留並回報已建立的 fork、checkout 與已完成的
configuration steps；普通 clone 行為不變。

Wizard 會在 target repository mutation 前顯示 selected scaffold 與 workflow
summary。Built-in presets 為：

- `minimal`：`main`、README 與 initial commit；保留既有 scripted
  `repo new NAME` behavior。
- `agent-ready`：在 `minimal` 上加入 common ignores、簡短的 `AGENTS.md`，
  以及指向本地 plans 的 `.claude/settings.json`。等使用者明確交代專案用途後，
  agent 才維護已驗證的專案指引。預設不建立 `.gitkeep`、空的 plans 或 SpecStory
  目錄；由寫入工具按需建立。明確匯入 orphan plans 時，也只在複製符合的檔案時建目錄。
  Common ignore block 只排除 `.specstory/statistics.json`；history、project
  identity 與 config 仍會被 Git 看見。未修改的舊 `agent-history-hygiene`、
  `project-knowledge-harness` 建議預設隱藏；明確選取或自訂後仍可使用。
  既有 `--enable` IDs 與繼承 preset 保持相容。選取後 dev 會安裝
  skill，並在 initial commit 前執行經 review 的內建 initializer 來建立對應 project
  surfaces；這兩個 built-ins 不會執行剛下載的 skill scripts。同一 source 且 agent
  targets 完全相同的 skills 會共用一次 installer invocation，各 skill 的 setup phase
  仍分別執行。History initializer 會建立 `.pre-commit-config.yaml`、
  `.gitleaks.toml`，再另外確保 `.specstory/.gitignore` 含有 SpecStory 的
  `.project.json`、`statistics.json` 規則，不會忽略應納入追蹤的
  `.specstory/history/`。既有 custom ignore content 與 mode 會保留，只補上缺少的
  managed rules。

選完 preset 後，wizard 先提供語言／工具 components 與相關 optional skills，再詢問
預設為 no 的「Customize preset and template options?」。只有選取 skill 才詢問 agent
targets；舊 deployment input 也只在選取 knowledge skill 後出現。

內建 components 為 `python`、`go`、`node`、`rust`、`java`、`ruby`，各自加入對應
語言的 gitignore。Python 另提供預設不勾選的 `python-project-best-practice` skill，
不會執行其專案初始化。安裝沿用可信任的直接 `skills` provider 與原生
`skills-lock.json`，不另寫 skill copier，也不加入 npx fallback。

`--component python --component node` 取代 preset 儲存的清單；`--component none`
清空它。Gitignore templates 依穩定順序合併並忽略大小寫去重；`--gitignore` 仍是最終
覆蓋。Component skills 自動出現在 picker，不需重複宣告 catalog。相同 ID 的相同
定義會去重；衝突定義或同名 native skill 會在 scaffold mutation 前拒絕，
因為不同 agent 可能共用 skill 目錄。
Components 不接受 setup scripts；要執行初始化仍使用明確的 preset。
File 的 `default = false` 讓檔案預設不建立但保留 `--enable`；`enabled = false`
則移除項目。`--enable claude-plans-directory` 可明確恢復舊 `.gitkeep`。

Preset 可加入 `string`、`bool`、`choice` typed inputs、text templates、hooks 與
project skills。Hooks 依固定 `before_commit`、`after_commit`、`after_remote` phases
執行。安全形式是 argv `command`；shell `run` 必須明確宣告，且只有
`interactive = true` 才載入 interactive shell。Required failure 會停止後續
commit/remote steps；optional failure 只回報 warning。已產生的 local files 會保留供
recovery。Native initializers 與 preset files 可 repeat-safe 套用；custom hooks 與
skill setup 必須自行保證 idempotency。

### Snapshot templates

`dev repo new NAME --template SOURCE` 會用 content snapshot 建立全新 repository。
`SOURCE` 可為 local directory/repository、Git URL 或 owner/name。Git source 可用
`--template-ref` 指定任意 branch、tag 或 commit；`--template-subdir` 則指定作為新
repository root 的乾淨 relative directory。未指定 ref 時，local Git working tree 會
包含現存 tracked files，以及未被 Git ignore 的 untracked files；ignored build/cache
content 會省略。Non-Git directory 則 snapshot 完整 current tree。

新 repository 不會繼承 source history 或 remotes。Dev 會排除每個 source `.git`
entry、拒絕 traversal、symlink 與 special files、保留 regular-file modes，並在建立
destination 前驗證完整 snapshot。若 snapshot 與 selected scaffold 寫入同一路徑，
snapshot 優先；scaffold 仍會補齊缺少的 files 並執行 selected initializers。
Source 與 destination traversal 都相對於 held `os.Root` handles 進行；file bytes 來自
已開啟且驗證過的 source handle，不會再次依 mutable pathname lookup。

Confirmation 與 human dry-run output 會顯示 bounded selected-path preview；local source
若是 live working-tree/directory snapshot 而非 commit，也會明確 warning。含 credential
的 URL userinfo 會從 summaries、structured output 與 clone/template errors 移除。

Preset 可用 scalar `template`、`template_ref`、`template_subdir` 宣告同一操作。它們依
一般 inheritance 規則 resolve，explicit CLI flags 優先，因此可以一個 starter catalog
repository 搭配每個 subfolder 各一個 child preset。

### Check-in policy

Interactive wizard 提供 `commit`、`stage`、`none`；script 也可傳 `auto`：

| 值 | 行為 |
|---|---|
| `commit` | `git add -A`，以 `--message`／preset message commit，再執行 `after_commit` setup |
| `stage` | 執行 `before_commit` setup 後 `git add -A`；保留 staged checkout，不執行 `after_commit` |
| `none` | generated changes 保持 unstaged、uncommitted |
| `auto` | `repo new` 使用 `initial_check_in` 與相容的 `initial_commit`；clone/setup 則不自動 check-in |

`stage` mode 會 best-effort 在正確的 worktree Git directory 寫入
`LAZYGIT_PENDING_COMMIT`。[Lazygit v0.59.0 會讀取此
file](https://github.com/jesseduffield/lazygit/blob/v0.59.0/pkg/gui/controllers/helpers/working_tree_helper.go#L191-L216)，並將它作為小寫 `c` 的 initial message；大寫
`C` 與 Git 本身不使用此 integration。不同內容的既有 draft 會保留並回報 warning，
不會被覆寫。這是 implementation-detail adapter，不是 `commit.template`。

Staging 才是 durable outcome：optional lazygit draft 若無法寫入，dev 會發出 warning
並保留 staged index，不會 rollback。

Staged setup 不能建立 upstream；`handoff=start` 也要求已 commit 的 setup，因為新
worktree 會漏掉 staged files。`stay`、`cd`、`open` 仍可供 review。`repo setup
--commit` 保留為 `--check-in=commit` 的 compatibility alias；`--message` 同時適用於
commit 與 stage。Structured result 保留 `committed`，並在適用時加入 `staged`、
`staged_paths`、`commit_message`、`commit_draft_provider` 與不含 file content 的
`template` summary。

### Upstream publishing

提供 publishing 選項前，dev 會以 read-only 方式 probe `gh` 與 `glab`。只有 CLI 已
安裝且完成 authentication 的 provider 才會出現；否則 wizard 顯示對應的安裝或 login
指引。預設 local-only，新 publish 的 repository 預設 private。

Publishing 會沿用 local repository name 與 configured description，再詢問 provider
namespace/owner、visibility，以及是否 push initial/current branch。Dev 會在必要的
local setup 與 commit steps 成功後建立空的 GitHub 或 GitLab repository，再新增／驗證
`origin`，並可選擇以 upstream tracking push。Provider、name-conflict 或 push failure
絕不刪除 local checkout，也不會刪除已建立的 upstream。

從 `repo setup` publish 時必須使用 `--check-in=commit`（或相容的 `--commit` flag），
避免新建 upstream 漏掉本次產生的 setup changes。`--check-in=stage` 與任何新 upstream
不相容；對新 repository 而言，`none` 只有搭配 `--push=false` 才能建立刻意保持空白的
upstream。

### Handoff

`stay` 只輸出結果；`cd` 透過受信任的 `shell-init` wrapper 改變 parent shell；
`open` 開啟 configured Herdr/tmux/Zellij runtime，runtime 為 `none` 時退回 `cd`；
`start` 會固定此 repository 並接續現有 task wizard。Setup 留下 uncommitted files、
導致新 worktree 會遺漏它們時，`start` 不可用。Repository bootstrap 與
預設的 `dev work start` 都不會啟動 coding agent。明確使用 worktree mode 的
`dev work start --run '<shell command>'` 時，只有本次新建 first-class Herdr worktree
回傳 exact root pane 才會 dispatch command；之後是否轉跳仍由 `--focus` 獨立控制。

Repository、task-start 與 finish wizard 共用的 TTY text fields 都使用 inline editor：
Left/Right、Home/End、Delete/Backspace、cursor 位置插入與 Esc/Ctrl-C cancellation 會
被解讀為 terminal actions，不會成為 raw escape bytes。Buffered 或 piped non-TTY input
仍維持 line-oriented behavior。

## `dev repo flow [repo]` preview

`dev repo flow [repo]` 是獨立 full-screen command，只接受 interactive TTY；它沒有 JSON/non-interactive contract。省略 `repo` 時，canonical/linked checkout 會開啟同一 Git common-directory repository 並 focus exact current surface；Git 之外則非同步開 repository picker。明確 `repo` 會覆蓋 cwd。

Startup 與 `r` 只載入 local topology/evidence。`R` 才提供 Fetch refs、Refresh PR/MR 或 Both；每個 choice 都先產生 exact guarded plan，再要求 approval。Provider review observation 只在 current run 保存最低限度的 existence、`open`/`draft`/`merged`/`closed`、URL、provider 與 observed time，不代表 CI checks 或 approvals。`runtime=none` 保持 unobserved，也不提供 `--assume-no-runtime` 等 expert override。詳細 keys、row kinds、partial ledger 與 escape boundary 見 [Repository Flow 預覽](../guides/repository-flow.zh-TW.md)。

## `dev work done` finish flags

`dev work done` 對 branch/worktree task 透過 `--ff`（rebase 到 base 再 fast-forward）、`--pr`（push 並開啟 pull/merge request）或 `--merged`（依 `--base-ref` 驗證外部 integration）處理。未指定 integration choice 時，在 TTY 上會開啟 interactive finish wizard —— 提示內容見[變更流工作流程](../guides/change-stream-workflow.zh-TW.md)。

Dirty checkout 由 `--dirty <auto|fail|commit|discard>` 處理（預設 `auto`）：

| 值 | 行為 |
|---|---|
| `auto` | interactive：提示 commit 或 discard；non-interactive：直接失敗，等同 `fail` |
| `fail` | dirty checkout 時拒絕 finish |
| `commit` | 用 `--message`/`-m` commit 全部變更（未指定時 interactive 會提示輸入） |
| `discard` | reset tracked 變更並移除 untracked files；具破壞性，沒有 TTY 時需要 `--yes` |

`--yes`/`-y` 用來確認選定的 finish plan；non-interactive 的 `--dirty discard` 必須要有它，其他情況則是跳過 interactive 確認步驟。`--push` 會依 selected integration push 對應 branch/base。成功的 local 或 externally verified integration 只記錄 DONE/MERGED，保留 worktree 與 branch 給獨立的 `dev work retire`，明確選定的 task pane 關閉則另行記錄；`--keep-worktree` 只保留為 no-op compatibility warning，`--delete-branch` 則會報錯並指向 `dev work retire --delete-branch`。`--merged` 可用 `--confirm-squash <merge-commit>` 對 squash result 作明確 operator attestation，不能由 provider status 自動推斷。

Managed worktree 的 bare interactive `dev work done` 在 MERGED 後會增加 cleanup
選擇：保留、retire 並保留 branch，或 retire 並刪除 contained branch。它會先
preview covering runtime panes 與 agent 狀態；caller-owned Herdr workspace 交給
fresh external coordinator。Explicit mode 與 non-interactive invocation 仍停在 DONE。
Parent agent 會保留並阻擋 FF，可重新檢查、改 PR 或取消。只有 exact idle/done
task-worktree pane 可在最後 Apply 核可後關閉。一般前景程序需要另行確認 FF
改檔；兩個 interactive cleanup 入口都需要 `CLOSE <workspace-id>` 才能終止
已知程序。背景 jobs 未檢查。Canonical dirty 仍可改 PR、stash+restore、typed
`DROP` 或取消。詳見[retirement 範圍](../guides/agent-safe-retirement.zh-TW.md#task-worktree-scope)。

## Retirement containment flags

`dev work retire [task-or-worktree] --base <ref>` 覆寫整合驗證目標，依序解析本機分支、
remote-tracking ref（例如 `origin/main`）、commit。Apply 重新解析同一輸入；
類型／ref／OID 改變即拒絕。未指定 override 時，task 記錄的 fork-point commit
會保留；若不能證明整合，仍會阻擋並要求 `--base <branch>`。`dev work sweep --base`
也將 override 傳入 DONE task；`--merged-worktrees` 對 managed task 同樣使用
已驗證的 base。移除無關 sibling 不再使已核准 sweep 批次的剩餘項目過期。

`done --merged --base-ref X` 將 X 帶入 cleanup 提示、wizard 與外部 coordinator
handoff（`dev work retire --base X <task>`）。可選的 `--delete-branch`（sweep 使用
`--delete-branches`）仍執行 `git branch -d`：Git 檢查 upstream／HEAD，不是
`--base`，所以對非 HEAD base 清理可能在移除 worktree 後回報部分完成。

## Configuration

```bash
dev self config init
dev self config show
dev self config path
dev self config scaffolds init
dev self config scaffolds show
dev self config scaffolds path
dev self config scaffolds edit

dev fleet config init      # user-authored primary remotes.toml
dev fleet config show      # effective primary + generated remotes.d merge
dev fleet config edit      # primary only
dev ssh init               # report dedicated OpenSSH Include plan
dev ssh init --apply       # confirmation 後安裝
```

`config init` 偵測 local roots 並寫出 explicit defaults。Config file 不存在仍可運作；built-in defaults 讓核心 Git behavior 可用，但 generated config 能讓 machine policy 可 review，因此較推薦。

主要 sections：

| Section | 控制內容 |
|---|---|
| `[paths]` | scan roots、project/tries/worktree roots、worktree template、state path |
| `[runtime]` | `auto`、Herdr、herdr-core（Herdr Desktop）、tmux、Zellij 或 none，以及 metadata settings |
| `[worktree]` | local ignored-file provisioning、linked dirs、setup commands、strategies、timeout |
| `[local_files]` | portable files 的 host ceilings；project overlay 提供獨立的 off-machine candidate allowlist |
| `[forge]` / `[[forge.azure_devops]]` | 完整 remote inventory 的 cache TTL，以及 opt-in Azure organization/project targets |
| `[picker]` | optional external selector argv；空 array 會選用 built-in picker |
| `[bootstrap]` | recursion、symlink handling、index/layout policy |
| `[tui]` / `[[tui.tools]]` / `[tui.open]` | columns、sorting、external-tool bindings 與 Enter 的 open-target picker |
| `[stats]` | sampler 與 optional WakaTime import |
| `[update]` | `check`（預設 `true`）— 允許每天一次的「有新版」提示與其背景 cache refresh；`DEV_NO_UPDATE_CHECK` 可覆寫 |
| `[[agent]]`、`[agent.run]`、`[agent.open]` | host-only name、optional description、global default selection 與各自獨立的 batch/foreground prompt launcher；沒有 built-in entry |

Interactive repository selection 使用直接 argv vector，絕不當作 shell source：

```toml
[picker]
command = ["fzf", "--height=60%", "--layout=reverse", "--border", "--prompt", "{prompt}> "]
```

Executable 必須遵守 line-selector contract：從 stdin 讀候選項，並把選取的原始整行
寫到 stdout。預設使用 `fzf`；相容 selector 可替換整個 array。多選一律使用 built-in picker，不受 external command 設定影響。Executable 缺少時會
fallback 到 dev 的 Bubble Tea picker，`command = []` 則強制使用該 fallback。
這是 global host policy，repository 不能 override。Non-TTY caller 維持 deterministic
line prompt。

`DEV_TUI_TRACE=/absolute/new-file.json` 會啟用單次 TUI startup/readiness trace。
Target 必須是 absolute 且尚不存在；dev 絕不 overwrite。Private、bounded document
在 TUI teardown 後才寫入，只包含 relative categorical timings 與 aggregate row
counts，不包含 names、paths 或 raw payloads；它不是 configuration、cache、durable
stats、stdout 或 network telemetry。
Dashboard 與 `dev repo flow` 這類 full-screen invocation 的 optional update-cache network refresh 也會延後到 initial view return 之後；這不會把 Flow 自己的 local `r` 變成 remote refresh。

Repository quick-note Markdown 是 configured `paths.state_dir/notes` 下的 durable data；該路徑預設為 `$XDG_DATA_HOME/dev/notes`。`$XDG_CACHE_HOME/dev/notes.db` 的 full-text index 是 disposable，會從 Markdown 重建；調整 `paths.state_dir` 不會移動 cache。

### Agent prompt launcher

沒有 built-in agent entry。Launcher 是 user config 中的 host-only policy；repository
`.dev-cli/config.toml` 不允許 `agent` section。

```toml
[[agent]]
name = "my-agent"
description = "Local review and implementation agent"
default = true

[agent.run]
command = ["my-agent", "--batch"]
input = "stdin"
timeout = "10m"

[agent.open]
command = ["my-agent", "{{prompt_file}}"]
input = "file"
```

`[[agent]]` 有 required `name`、optional `description` 與 `default`，以及 nested
`run`/`open` launchers。Name 不能有 surrounding whitespace、採 case-insensitive
compare，且必須 unique；最多一個 entry 可為 default。每個 entry 至少設定一種 mode。
Selection 在所有 profiles 間仍採 explicit/default/sole，之後要求該 exact profile 的
requested mode；另一種 mode 維持 unavailable，不會 inherit 或 fallback。

每個 launcher 必須在 `command`（direct argv）與 `shell`（static shell text）中二選一，
設定 required `input`，以及僅限 `shell` 的 optional `load_shell_rc`。只有 `run` 接受
optional non-negative `timeout`；`open` 會拒絕 timeout。`load_shell_rc = true` 使用 `$SHELL -lic`；否則 shell launch 使用
`$SHELL -c`。Shell text 不可含 prompt placeholder，因此 prompt data 絕不 interpolate
into command string。

Transport constraints 是 exact：

- `stdin`：僅限 `run`；不可有 placeholder；finite prompt 取代 child stdin。
- `file`：`command` 需要有且只有一個完整 `{{prompt_file}}` element；`shell` 必須引用
  `$DEV_PROMPT_FILE`／`${DEV_PROMPT_FILE}`。Temporary directory/file modes 為
  0700/0600，process exit 後 cleanup。
- `argv`：僅限 `command`，有且只有一個完整 `{{prompt}}` element；rendered prompt
  上限 100 KiB。

Embedded placeholder form 會被拒絕。Omitted/zero timeout 對 `run` 解析為 10 分鐘；
`open` 沒有 deadline，也不接受 timeout。Recipe 與 runtime safety 請見
[Prompt handoff](../guides/prompt-handoffs.zh-TW.md)。

### Scaffold presets

Global repository recipes 位於 `$XDG_CONFIG_HOME/dev/scaffolds.toml`（或 root
`--scaffolds` override）。每個 authored file 都必須宣告 `version = 1`。精簡 preset
範例：

```toml
version = 1
default_preset = "team"
default_agents = ["claude-code", "codex"]

[presets.team]
extends = "agent-ready"
components = ["go", "editor"]
handoff = "cd"
initial_check_in = "stage"
template = "acme/starter-catalog"
template_ref = "v2"
template_subdir = "services/go"

[[presets.team.inputs]]
id = "service"
type = "string"
default = "api"

[[presets.team.files]]
id = "service-readme"
source = "service/README.md" # 此檔案旁的 templates/service/README.md
destination = "docs/service.md"

[[presets.team.hooks]]
id = "verify"
phase = "before_commit"
command = ["make", "test"]
required = true

[components.editor]
description = "Editor support"
gitignore = ["VisualStudioCode"]

[[components.editor.skills]]
id = "team-style"
source = "owner/team-skills"
name = "team-style"
default = false
```

Skill setup 一般會指定 installed skill 內的 project-local script。明確選取的舊 setup 可使用
`builtin = "agent-history-hygiene"` 或
`builtin = "project-knowledge-harness"`；這些固定且經 review 的 initializer 不會執行
下載回來的 skill code。

Preset 最多 extend 一個 parent。Scalar 會 override；simple lists 會 replace；files、
hooks 與 skills 依 `id` merge，inherited item 可用 `enabled = false` 停用。
`[[presets.*.files]]` 的 rendering source 必須留在 config source 旁的 `templates/`
tree；這個 file-level mechanism 與前述 repository snapshot `template` scalar 不同。
Destination 必須留在 repository 內，skill setup script 也必須位於 installed skill
directory 內。`initial_check_in` 接受 `commit`、`stage`、`none`；legacy
`initial_commit` boolean 仍可讀，但同一 preset 不可同時設定兩者。

### Safe project overlays

Repository 可 commit 兩個固定檔案：

- `.dev-cli/config.toml`：allowlisted worktree provisioning、分開提出的 portable
  local-file patterns 與 repository setup wizard defaults。
- `.dev-cli/scaffolds.toml`：使用同一 versioned schema 的 project presets、
  templates、hooks 與 skill setup。

```toml
# .dev-cli/config.toml
version = 1

[worktree]
include = [".env.example"]
strategy = "reinstall"

# 只提出 candidates；export 仍需 explicit fleet files --to。
[local_files]
include = [".env", ".mcp/**"]

[repo.setup]
preset = "team"
handoff = "cd"
check_in = "stage"
```

Effective precedence 由低至高為 built-ins、global config/scaffolds、legacy
`.dev.toml`、target repository 的 `.dev-cli/*`，最後是 explicit CLI 或 wizard
choices。`.dev.toml` 為相容性仍可讀；新的 project configuration 應使用
`.dev-cli/config.toml`。Global `default_preset` 與 project `[repo.setup]` 的 preset、
handoff、check-in fields 只用來預填 interactive wizard choices；它們不會改變
scripted defaults，後者由對應 flags 控制。Legacy `commit` boolean 仍可讀，但同一
layer 不可與 `check_in` 並用。

`[local_files].include` 絕不繼承 `[worktree].include`：佈建 local checkout 不等於授權 export secret。Project overlay 只能提出 portable include list；host-owned count/size/path ceilings 來自 global config，repository 不能提高。Command 仍保持 report-only，直到 explicit `--apply`、target pin 與 confirmation 都具備。

Project files 不能 override host paths、state location、runtime backend、forge
inventory 或 credentials、stats、update、bootstrap 或 TUI policy，也不能靜默 publish
repository。執行來自 `.dev-cli/config.toml` 的 post-create command，或來自 project
`.dev-cli/scaffolds.toml` 的 hook／skill setup 前，dev 會依 canonical repository 加
execution-content hash 詢問 trust；executable content 變更後必須重新同意，
non-interactive 且沒有 matching trust record 時 fail closed。Legacy `.dev.toml` 保留其
compatibility behavior。Credential 與 host-specific path 應放 user config 或 ignored
environment file，絕不放 committed project overlay。

Project-authored skill setup 必須使用 local source，讓實際 bytes 能納入 trust hash。
Remote project skill 仍可安裝，但不能宣告 executable setup；global preset 則仍屬於
host-owned policy。

## 彩色輸出

所有 human-readable 介面都透過一組 semantic role 套用 ANSI color：`title`/`header`/`prompt`（bold cyan）、`label`/`dim`（dim）、`success`（green）、`warning`（yellow）、`danger`（bold red）、代表 PR/review handoff 的 `review`（magenta），以及 Markdown 用的 `strong`/`code`。本身帶有意義的值依其意義上色，而非固定 role：

| 值 | 綠色 | 黃色 | 紅色 |
|---|---|---|---|
| Git status | `clean` | `dirty`、`ahead`、`behind`、`no checkout` | `conflict`、`error` |
| Task state | `hot`、`done` | `warm`、`cold`、`parked` | — |
| Fleet host | `ok` | `stale`、`no-dev` | `unreachable`、`timeout`、`incompatible` |
| Skill update | `current` | `update` | `missing`、`failed` |
| Artifact intent | `finalized` | `armed`、`finalizing` | `failed` |

`dev activity journal` 與 `dev summary` 輸出 Markdown，因此其 heading 與 fenced code block 的樣式與 `dev help <topic>` 的 quick-reference 頁面相同。在 command help 中只有你會實際輸入的名稱 —— command 名稱與 flag spec —— 會上色；description 保持原色，且 cobra 計算出的欄位對齊不受影響，因為 terminal 不會給 escape sequence 任何寬度。

用全域的 `--color <auto|always|never>` flag 控制（預設 `auto`）。`auto` 在 output 未連接 terminal、`NO_COLOR` 被設為任何非空值，或 `TERM=dumb` 時會停用 color。此設定同樣會傳到 interactive dashboard，因此 `dev --color never` 也會讓儀表板不上色。`--json` output 不論 mode 為何都不會上色。目前沒有對應的 config-file 欄位 —— `--color` 與 environment 是僅有的控制方式，因此 pipe `dev` 的輸出不需要額外傳 `--color never` 就是乾淨的。
## Shell integration

```bash
eval "$(dev self shell-init zsh)"
dev self shell-init fish | source
```

Child process 不能改變 parent working directory，因此受信任的 `shell-init` output 會定義 wrapper。Navigation 與 post-MERGED retirement 執行時，wrapper 從 private child-only file descriptors 讀取 NUL-terminated path 與窄化的固定 retire action，先 `builtin cd` 再以 exact task ID 執行；它不會 evaluate 一般 `dev` output 或 arbitrary shell code。

## 完整 generated command reference

以下內容由 `internal/skill/dev-cli/references/commands.md` include，並跳過 generated-file preamble。CLI flags 與 command names 保留英文：

--8<-- "internal/skill/dev-cli/references/commands.md:7"

## 保持同步

```bash
go run ./cmd/dev agent skill sync --check
```

Command help 改變時透過 `dev agent skill sync` regenerate；不要手動修改 generated block。

## 來源

- [`internal/cli/root.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/cli/root.go)
- [`internal/cli/flow.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/cli/flow.go)
- [`internal/config/config.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/config/config.go)
- [`internal/cli/prompt_command.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/cli/prompt_command.go)
- [`internal/handoff`](https://github.com/daviddwlee84/dev-cli/tree/main/internal/handoff)
- [`internal/scaffold/types.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/scaffold/types.go)
- [`internal/projectconfig/types.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/projectconfig/types.go)
- [`internal/skill/dev-cli/references/commands.md`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/skill/dev-cli/references/commands.md)
- [`internal/cli/color.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/cli/color.go)
- [`internal/cli/done.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/cli/done.go)
- [`internal/cli/ssh.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/cli/ssh.go)
- [`internal/sshhost`](https://github.com/daviddwlee84/dev-cli/tree/main/internal/sshhost)
- [`internal/fleet/config.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/fleet/config.go)
- [`internal/fleet/managed.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/fleet/managed.go)
- [`internal/cli/fleet_files.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/cli/fleet_files.go)
- [`internal/localfiles`](https://github.com/daviddwlee84/dev-cli/tree/main/internal/localfiles)
- [`internal/machineid`](https://github.com/daviddwlee84/dev-cli/tree/main/internal/machineid)

## Agent 內容轉移

使用 `dev agent skill transfer plan <name> --from-agent universal --to-agent claude-code --mode mirror`
預覽逐項 skill 連結。`--mode copy` 建立獨立內容，`--mode move` 先完成目的端再清理來源。
以 `--from-repo`／`--to-repo` 選定 checkout，再用 `transfer apply --plan <id>` 套用。
`transfer status` 顯示本機紀錄，`transfer undo <id>` 與 `transfer refresh <id>` 建立新的受保護計畫。
私人復原內容位於設定的 state 目錄，不會出現在 JSON 報告。

跨 repo 重用上游 skill 時，先以相同來源／目的地選項執行 `dev agent skill transfer prepare <name>`，
再執行 `transfer plan <name> --mode install --prepared <id>`。只有 prepare 可以下載。
初始相容設定固定 `skills@1.5.23`，並在寫入 agent 檔案前驗證原生 lock 來源與暫存內容。
版本、schema 或 hash 不符時會停止，不會默默升級或改為複製。

`dev agent mcp transfer` 與 `dev agent instructions transfer` 共用相同的受保護流程。
MCP 另有明確的 `check`；三個 family 都能 `export` 選配 recipe，再為單一 `recipe`
entry 建立 plan。原生 scope mapping、stanza 所有權、憑證 reference 與平台限制，
請見[完整互通流程](../guides/agent-interop.zh-TW.md)。Skill JSON rows 與 MCP JSON
envelope 可新增 `interop`、`interop_coverage`；`receipts-only` 不代表原生 client
已載入或已完成工具認證。

## Dashboard 生命週期新增功能

新增命令：`dev repo browse`／`dev repo browse [repo-or-path] --remote <name> --print`；`dev work sweep --task <id>`；`dev tries delete <ref>`（alias `rm`）支援 `--dry-run`、`--json`、`--yes`、`--permanent`、`--confirm-delete <id>`、`--assume-no-runtime`；`dev tries restore <ref> --from <restored-path>`。[行為與確認規則](../guides/dashboard-actions.md)。

## 明確的 SSH 主機管理

`dev ssh manage` 比對 SSH alias、fleet profile 及選用的 Herdr 0.9.0 saved
machines。名稱各自保留；註冊、改名／移除及 Herdr 啟用／停用都先選擇再預覽。
`dev ssh format`、`organize`、`restore` 提供可選的本機設定交易與私有復原。
既有 `ssh list` JSON／TSV 與 fleet snapshot 契約保持相容。詳見
[SSH 主機管理](../guides/ssh-hosts.md)。

## Local triage report and intent

`dev triage --json` 包含 schema version、產生時間、來源完整度、items 與 cached-remote evidence。Item 保留普通 repo／Try 類型、branch/checkout 身分、findings、操作候選、暫緩意圖與可重建目錄。`--report`、`--kind`、可重複 `--root`、`--all`、`--stale-days` 控制盤點。意圖與 batch ledger 位於 `<state_dir>/triage/`，與 task TOML 分開。參見[本地工作整理](../guides/local-triage.md)。

## Dashboard 導覽與整理入口

Dashboard Enter 開啟 repository／task 列或進入 FLEET 主機導覽；Space 展開／收合 REPOS／FLEET 樹，平面列表不使用 Space。REPOS／TRY 的 `Ctrl+O` 提供整理目前項目、篩選結果或全部本地工作，多選集中在獨立 triage。`1–7` 依序切換 TASKS、REPOS、FLEET、TRY、REMOTE、SKILLS、MCP。TASKS 狀態篩選移到 action menu，`a` 仍顯示 done。點資料欄標題循環升序 → 降序 → 預設，例如 FLEET 的 HOST 可按主機聚集。排序只操作當前快照、每頁獨立保留於 session，未知值置底。Footer 保留兩行主要操作與導覽，另有版本／更新資訊列，工具／狀態篩選／排序放進 `Ctrl+O`，`?` 開啟目前分頁的 Keys／Guide／Manual。既有 `4–7` 自訂工具需改綁；`x`／Ctrl+A 不再是 dashboard 選取保留鍵。
小寫 `f` 現在保留給 REPOS favorites；原本使用它的自訂工具必須改綁其他可用按鍵，例如大寫 `F`。

Triage 用 repo／Try 群組 checkbox，支援滑鼠與 Ctrl+A 全選／取消篩選結果。返回 dashboard 時保留失敗摘要。Git 同步診斷包含類別、exit code、截長且遮罩的輸出與下一步；舊 receipt 無法還原已丟棄的原因。重試必須重新 preview，不會暗中登入、fetch 或 rebase。詳見[本地整理](../guides/local-triage.md)。


### Skills maintenance and local presentation caches

`dev agent skill manage [--repo <ref> | --all]` 是互動 wizard；不提供非互動套用捷徑。
原有 `skill update <skill> --project|--global --yes` 保持相容。
`skill list --json` 新增可選的 `update_checked_at`（RFC3339 時間）。
`dev self cache clear repos` 清除 repository 顯示快照；`dev self cache clear skills`
清除附時間的來源比較 cache，`all` 包含兩者。`stats.db` 與 skills run receipts 不受影響。
詳見 [Skills 管理](../guides/skills-management.zh-TW.md)。

## Dashboard 掃描設定加入（v0.2.24）

首次進入 REPOS 會預選啟動 repo 並保留排序；點反白列開啟 actions menu。
啟動 Git repo 未被掃描涵蓋時，可點提示列預覽把主 repo 根目錄加入
`paths.repo_paths`，或把其父目錄加入 `paths.scan_roots`。使用本次實際設定檔
（包含 `--config`），保留註解、項目順序與省略欄位的預設值，不新增設定來源。
精確路徑適合零散 repo；父目錄會涵蓋同層專案，需另行確認。
自動寫入沿用 macOS/Linux 的安全檔案交易，私有復原紀錄位於
`$XDG_DATA_HOME/dev/config-recovery`；symlink 設定檔、不支援的 TOML 格式
或平台提供手動修改與編輯器入口。載入失敗不代表未納管；成功儲存後重新掃描，
重載失敗會另外回報。CLI flags 與既有 JSON 契約不變。

## Dotfiles 與 dashboard fleet

`dev dotfile status --json` 是有版本的唯讀設定／來源／revision report。
`dev fleet dotfile status --host NAME` 接受可重複的精確主機選擇。
本機 `--chezmoi-config PATH` 與 dev `--config` 分開，不傳給遠端。Setup 可指定
`--repo URL` 或選用 `--preset david`；非互動預設只回報，`--yes` 才初始化，
`--apply` 另行要求套用。Diff／apply／update 為明確原生操作。詳見
[Dotfiles](../guides/dotfiles.zh-TW.md)。

```toml
[tui.fleet]
background_refresh = true
```

預設在初始畫面後五秒或提早進入 FLEET 時，對缺少／過期快取預熱一次，
不跳出認證提示。設為 false 可只保留明確更新；主機列、快取搜尋與主機動作仍可用。

## FLEET Herdr catalog 狀態

FLEET 預設隱藏本機；a 或選單可在本次 session 將本機以收合狀態顯示於最後。
隱藏本機時，搜尋與 coverage 同樣排除本機。HERDR 由共享的本機 catalog 查詢
呈現未加入／啟用／停用／混合／unknown，與 repository STATE、runtime LIVE
分開。Herdr 內外皆可逐 profile 啟用／停用／移除，遠端 sessions 保留，完成後
只刷新 catalog metadata。連線資格與 catalog 清理分開；--no-runtime 跳過 Herdr，
background_refresh 只控制 repository 的自動 SSH 讀取。這份 UI metadata 不改動
fleet snapshot JSON。詳見[主機控制](../guides/remote-fleet.zh-TW.md#dashboard-host-tree)。

## SSH 診斷

`dev ssh diagnose <target> [--compare-qos] [--timeout 60s] [--json]` 執行明確且
有期限的網路觀察。階段、平台與本機輸出隱私請見 [SSH 診斷](../guides/ssh-hosts.zh-TW.md#ssh-diagnosis)。

## Feedback 報告與修復來源

`dev self feedback draft` 保存本機報告；`issue <id>` 預覽公開內容，`--search` 查詢相關
issue，`--publish --yes --revision <revision>` 表達對該確切內容／目標的既有授權。
`repair <id> --base <ref>` 保存 guarded plan；`--apply --plan <id> --yes` 準備隔離
checkout/task。Optional `[feedback].source_repo` 指定絕對或 home-relative 的本機
dev-cli 路徑。詳見 [feedback 與修復](../guides/feedback.zh-TW.md)。

## Discovery 與 machine registry interfaces

`ssh list --tailscale` 明確查詢 optional Tailscale status；`--lan` 讀取 LAN cache。
預設 alias JSON 與六欄 TSV 不變。Combined JSON 新增 `machines`、`sources`、
`observed_at`；combined TSV 為 row ID、label、state、comma-separated aliases。
`ssh discover --source tailscale|lan` 輸出 `ssh_discovery` document。LAN 接受
`--interface`、repeatable `--cidr`、`--ports`（預設 22）、`--refresh`，範圍受限且
只掃描直接連接的 network。

`ssh setup [alias]` 新增 interactive multi-select、`--from tailscale:<peer>|lan:<ip:port>`、`--auth existing`、`--to fleet|herdr|both`、
`--machine`、`--herdr-label`、`--herdr-session`。Source-aware setup 預設只處理
local config／mapping，key 安裝必須明確選擇。Preview/result 使用
`ssh_onboarding_plan`／`ssh_onboarding_result`。Source dry run 可讀取 local Tailscale
status，但不寫 config、registry、key、cache，也不登入。

`ssh machine show [machine-id]` 讀取 durable registry。`adopt`、`link`、`unlink`、
`merge` 依操作接受 `--machine`、repeatable `--source`、`--label`、`--into`、
`--apply`、`--yes`、`--json`，不支援的組合會被拒絕。Actions 預設 preview。
Snapshot/transaction documents 包含 `schema_version`、machine revisions 與 scoped
bindings；registry UUID 不取代 remote fleet 的 `machine_id` pin。詳見
[SSH onboarding](../guides/ssh-hosts.zh-TW.md)。

## SSH vault-key creation

`ssh key create` 不接受 positional arguments。Flags 包括 `--provider 1password|bitwarden`、
`--title`（預設 `SSH key`）、`--account`、`--vault`、`--desktop`、`--dry-run`、`--yes`、
`--json`，以及 Bitwarden 的 `--experimental`、`--native-context`。互動執行可審閱目前
account；使用 `--yes` 或非互動的實際 RPC creation，必須指定確切 `--account` ID。
1Password 要求確切 vault ID；Bitwarden 使用 personal vault，並且需要**兩項同意**。
Native-context 委由原生 profile／設定處理 authority，不是 endpoint attestation；
`--yes` 不能代替其中一項。

`--desktop` 要求 `--provider bitwarden`，不可搭配 account／vault／experimental／
native-context scopes。即使有 `--yes`，仍必須互動確認 GUI 步驟完成並明確選取 fingerprint。
實際 desktop handoff 不接受 `--json`，但允許 intent-only `--dry-run --json`。
Title 與 creation 由原生 GUI 管理；dev 不猜測 item ID，也不宣稱有 creation receipt。

Vault-create dry-run 只驗證靜態意圖，不執行 provider／agent；account／vault／agent
觀測仍是 unknown。實際建立會取得新的 service-bound plan。Native-context metadata
包含審閱過的 profile／tool，不含 session 值或 hash。Bitwarden native-context 建立成功仍
維持 `result.binding_status: unknown` 與 `result.endpoint_status: unverified`；只有
`result.native_context_status` 會成為 `observed_consistent`。這個預期的 binding uncertainty
與 `result.status: created` 分開，不是重試建立的理由。公開結果保留 item ID／fingerprint
與 created／unknown／context 狀態，不含
private material 或完整 public-key line。Agent 尚不可見或後續 SSH setup 失敗，不會撤銷
已建立 item，也不代表自動 retry、import、改寫原生設定或刪除 item。Desktop handoff 使用
同一 socket 的完整 public inventory 與明確的新可見 key 選取，不猜測 vault item ID。
JSON 為 `schema_version: 1`、`kind: ssh_key_create`。Dry-run 是 `status: intent_only`、
`preview.intent_only: true`，不是 apply-ready。作用前狀態包含 `blocked`、
`confirmation_required`、`canceled`、`not_started`；RPC 結果為 `created` 或 `unknown`，
已建立的 receipt 仍可能伴隨非零 partial／context error。Desktop 狀態為 `observed`、
`no_new_visible_keys`、`unavailable`。`result.agent_status` 可為 `not_checked`、
`not_selected`、`unavailable`、`not_visible`、`offered`；offered 只是可列出，不是簽章證明。
`result.receipt` 只有公開 item／attempt metadata，不含 `public_line`。Controller-local
`attempt_id` 用來區分各次審閱過的建立嘗試，包含尚無 item ID 的 unknown 結果；它不是
vault item ID 或認證證明。同一次結果重複送達可 reconciliation，但不同 unknown 嘗試不能
合併遺失；UI receipt 不依附暫存 dialog 或 immutable SSH review 的生命週期。
Receipt 的 `observation` 是 controller-local 順序計數，不是 provider revision 或時間戳；
較舊結果不能覆蓋較新的 context uncertainty。已知的 created、item ID 與 fingerprint 事實
會保留；非空 identity 衝突列於 `conflicting_identities`，不互相靜默覆蓋。這些 reconciliation
欄位與保留回執不提供 key-selection 或 apply authority。
沒有 serialized-plan apply flag。詳見 [vault creation](../guides/ssh-hosts.zh-TW.md)。

## SSH key catalog 與 picker behavior

`ssh key list` 接受 `--json`、`--no-agent`、`--alias <alias>`、可重複的
`--agent bitwarden|1password|secretive|<absolute socket>` 與明確的 `--on fleet:HOST`（不可與 `--agent` 併用）。
來自 named agent 的 candidate 帶有 `agent: {provider, socket}`。`ssh setup --identity-agent <agent>`
會從該 agent 選取 `--key`（SHA256 fingerprint 或 `.pub` path），並寫入含 `IdentityAgent` 的 v2
managed alias；錯誤代碼為 `agent_provider_unavailable`、`agent_key_not_found`，需要手動更改
原生設定的 foreign alias 則為 `identity_agent_manual`。`--identity-agent` 不能與本機 key
產生、只配置或既有認證模式併用；`--no-agent` 與 `--agent` 也互斥。預設 local catalog 不執行 `ssh -G`；明確 alias mode 才評估 configured identities／agent settings。
JSON 使用 `schema_version: 1`、`kind: ssh_key_list`，包含 candidates、completeness
及 diagnostics。Local listing 不修權限或登入；`--on` 會明確連線至選定 source。

Interactive setup 可由 catalog 或 manual path 選 existing key。窄範圍 permission
preflight 是另外確認的 repair，先於後續 wizard steps；取消後仍保留已完成 tightening。
Fleet／Herdr registration 改成兩個 optional checkbox，零項、單項、兩項分別對應
既有 registration 行為。多選使用 built-in Bubble Tea；單選仍預設 configured fzf。
詳見 [SSH key selection](../guides/ssh-hosts.zh-TW.md)。

## SSH key permission reports 與 fixes

`ssh key doctor` 接受 `--fix`、`--yes`、`--json`、repeatable `--key PATH`。沒有
`--key` 時，bounded metadata scan 包含 public companions 與 exact standard
private-only key names；明確 paths 則限制 scan／repair scope，仍包含 canonical SSH
setup paths。不讀 key contents、不呼叫 agent、OpenSSH、key generation 或 remote
authentication。

預設為 read-only report；repairable findings 成功退出，blocked／incomplete scan
則失敗且不寫入。`--fix` 預覽 exact changes 並確認；noninteractive／JSON apply
需要 `--fix --yes`。單一 guarded permission plan 在 partial failure 保留 completed
changes，之後再驗證 state。Setup 仍只用 baseline／selected-key scope。Key-list
specific safety diagnostics 指向這個 command；malformed key data 仍需手動修正。
JSON kind 為 `ssh_key_doctor_plan`／`ssh_key_doctor_result`，包含 scope、completeness、
key paths、permission plan 及 optional result／recheck。詳見
[SSH key doctor](../guides/ssh-hosts.zh-TW.md#ssh-key-doctor)。


## Fleet SSH sources、connection 與 password contexts

`ssh discover --source fleet --host NAME` 接受 repeatable source names 與
`--refresh`，不遞迴探索 fleets。JSON kind 是 `ssh_fleet_discovery`，每個 source 有
自己的 status／optional inventory。`ssh list --fleet` 在既有 JSON document 加入
cached `fleet_ssh_sources`，不做 remote refresh。Selector 是 percent-encoded
`fleet:HOST/ALIAS`，或已快取的精確 `fleet-ssh:` profile ID。
Cache entry 無法讀取時保留 local aliases 與 valid source rows，並以 `complete: false`
及 `fleet_ssh_diagnostics` 回報，不會變成 empty success。

`ssh setup LOCAL_ALIAS --from fleet:HOST/ALIAS` 匯入經預覽的本機 ProxyJump route。
預設只設定 configuration；`--auth existing`、本機 key selection、
`--hop-key local-alias=key-path` 與 registration 保持明確選取。Dry run 需要 cached
source／route metadata，不執行 OpenSSH。`ssh connect ALIAS [--on fleet:HOST]
[--key-id SHA256:...]` 在選定 host 開一個互動 session，不接受額外 remote command。
`ssh key list --on fleet:HOST [--alias ALIAS] [--no-agent] [--json]` 回傳帶 source scope
的 metadata（`ssh_remote_keys`），remote paths 不會變成本機 identities。

`ssh key derive PRIVATE_KEY [--apply] [--yes] [--json]` 只預覽／建立 `~/.ssh` 內缺少
的 `.pub`。JSON kind 是 `ssh_key_derive_plan`／`ssh_key_derive_result`；已有 companion
保留，apply 與 permissions repair／key installation 分開。

Setup／connect 接受 `--password-store system|bitwarden`（預設 system）。成功驗證後
的保存選項預設 No，Never 只持久套用在該 credential context。
`$XDG_CONFIG_HOME/dev/ssh-credentials.toml` 只存 ask/never policy、provider reference、
pending／unknown metadata，不存 secret。Explicit fleet password sources 保有優先權；
discovery 不使用 saved-reference resolver，remote source-to-target credentials 也不屬於
controller save flow。見 [SSH workflows](../guides/ssh-hosts.zh-TW.md#fleet-source-profiles-routes)。

## Repository hygiene

`dev git hygiene` 支援 staged/worktree/history、各 repo 的 block/warn/off 政策、本機私人
規則，以及 macOS／Linux／Windows 的預覽改寫與恢復。CI 只使用公開規則。
Schema 1 的覆蓋範圍及 hook 契約見 [hygiene 工作流程](../guides/hygiene.zh-TW.md)。

`dev git hygiene report` 讀取此 checkout 最新保存的掃描，不重新掃描；
`--scope staged|worktree|history` 選該範圍的最新掃描，`--report ID` 選確切報告。
最新查詢以 checkout 為單位，不包含 snapshot。已保存的報告是歷史觀測；
`checkout_current` 只比對根目錄，不比對來源 bytes。`--rescan` 要求新觀測
（預設 worktree）；`--range`、可重複的 `--file`、`--timeout`（預設 20m）與
`--audit` 都需搭配它。`--report` 不可與 `--rescan` 同用。

`--by severity,rule,file,category` 選擇分組（預設 `severity,rule,file`）；
`--top N` 預設 10，`0` 顯示全部。`--disposition block,warn,accepted`、`--rule`、
`--category secret,known,generic` 與可重複的 `--path <glob>` 在彙總前篩選；
無效 glob 會被拒絕，回報的 filter 值依政策遮罩；
`--findings` 加入逐筆 finding。Agent 應優先使用 `dev git hygiene report --json`
（`hygiene_summary` schema 1），不要解析 scan 輸出；詳見
[摘要契約](compatibility.zh-TW.md#hygiene-summary-json-contract)。

`--values` 加入遮罩後的相異值；除非 `--report` 指定已擷取值的掃描，否則隱含
`--rescan`。原始值與所在行內容只留在權限為 0600 的私人
`<report-id>.values.review.txt`，不進入 stdout、JSON 或掃描紀錄。
`dev git hygiene review-path <plan-or-report-id>` 只印出 plan 提案或原始值檢閱檔的位置，
不輸出內容；勿將該檔貼到聊天、Git 或 CI。新增 `file_id` 區別確切檔案；舊資料
的遮罩路徑計數會標示 `file_counts_complete: false`。`values_status` 回報
complete／truncated／failed。數量／byte 上限會省略過大值並標記 `values_truncated`；
附屬檔失敗仍保存 partial 報告，附 `values_capture_failed`、不提供 review-path
提示。彙總已保存報告以 0 結束；不完整的 rescan 先輸出摘要，再以非零狀態退出。

`hygiene repair-encoding --file PATH [--invalid replace|remove]` 預覽工作檔
UTF-8 修復；`--apply --plan ID --yes` 套用已審閱計畫，artifact 另需
`--writer-stopped`。Index bytes 保持不變。Schema 1 保留
`unsupported_text_encoding`，coverage gap 新增可選 `encoding` 診斷與歷史
`commit`；修復 plan 的檔案也附編碼診斷。修復不代表 secret scan 通過。

`hygiene manage [repo...] [--all]` 提供批次 repo 設定，`--json` 只預覽；
`setup --migrate-hooks` 預覽精準的已知 hook／規則遷移。
`rules import --from machines` 讀取本機 Tailscale／LAN／Fleet 快取中的私人候選。
`skill manage` 可依 agent scope 移除勾選的已驗證安裝；原本 bundled
`skill uninstall` 的意義不變。

## Agent history policy

### Native closeout 新增介面（v0.2.40）

`prepare` 預設 `--closeout product-first`，要求 products 已 commit 且 index 為空。
可選 `--specstory-path PATH` 保存 capture 範圍內精確 provider／UUID 匯出檔的
選取。Source-commit 與 archive finalizer 重新檢查選取、live writer guards 與
native intent revisions；`--revision HASH` 可綁定精確審閱紀錄。

`prepare --closeout co-commit --session claude:UUID --specstory-path PATH
--message-file PATH` 則要求一個 `--plan PATH` 或明確 `--no-plan`，且 index 只有
審閱後的 product changes。可選 `--closeout-helper` 指定已安裝 canonical v2 的
scripts directory；`--allow-large` 同意新增大於 2 MiB 的 untracked transcript。
真實 wrapper 必須不帶 `--allow-commit` 啟動。Queue 不會啟動／關閉 agent：保留
真實 ACK，回報 finalization queued 後退出，不再操作 repository。`--run-id` 只
修復已排入之精確 run 的 binding，不新增 queue／ACK。

外部 `artifact finalize --intent ID --allow-commit [--revision HASH]` 對
canonical prepare-only 及一次可 commit 的呼叫執行 guards；結果未知只 reconcile。
`--preview-review --json` 為唯讀，不可搭配 `--allow-commit`、`--review-file` 或
`--rotation-confirmed`。套用精確 private review 需 absolute `--review-file`；
`--rotation-confirmed` 代表實際憑證輪替，不是 fixture review。審閱規則、helper
安裝邊界及平台限制見 [AI 產物](../guides/ai-artifacts.zh-TW.md)。

Product-first 的 `prepare --json` 與 `artifact finalize --json` 使用 schema 1、
kind `artifact_preparation`／`artifact_finalization`。Co-commit 使用 schema 1、
kind `co_commit_handoff`，保留 partial status、request ID、native revision／intent、
helper 觀測，並在 queue 成功時保留 canonical v2 `queue_ack`。Human queue output
也以一行完整緊湊 JSON 保留 ACK，供 recorder 記錄。`artifact list --json` 使用
schema 1、kind `artifact_handoffs`；`handoffs` 每個 row 的已保存 Intent 欄位與
`co_commit_observation` 或 `observation_error` 分開。List／status／readiness 不
修改或 reconcile 紀錄。

### 保存設定

`dev agent artifact setup` 與 `dev repo setup --artifacts` 共用審閱 plan。
`.dev-cli/artifacts.toml` 保存 project ID、track/archive/unmanaged 模式、
specstory/files 來源、capture 策略、literal 路徑與 export 規則。本機 archive／
protection binding 與有簽章的 receipts 留在 `paths.state_dir/agent-history/`，
屬於 private 持久資料，不是 cache。

Capture/provider identity、source retention、off/check/redact 副本保護與
發行排除是獨立選擇。支援限制、preview/apply 命令與歷史遷移詳見
[AI 產物](../guides/ai-artifacts.md)。

## SSH dashboard settings (v0.2.34)

```toml
[tui.ssh]
background_refresh = true
```

這個選項只控制 SSH 頁啟用時的 Tailscale 背景狀態更新；LAN 掃描及連線測試仍須明確觸發。`ssh diagnose --ping --network-only ALIAS` 觀測 ICMP／TCP／banner，不嘗試 SSH authentication；省略 `--network-only` 可做完整驗證。`--network-only` 不可搭配 `--compare-qos`。

## Dashboard open targets

```toml
[tui.open]
mode = "ask"        # ask（預設）| default
default = "runtime" # runtime | herdr-desktop | herdr-core | herdr | sheprd | tmux | zellij | cd
```

`mode = "ask"` 時，只要安裝了兩個以上的 target，Enter 開啟本地 checkout 前就會詢問，並預選
`default`。`mode = "default"` 一律使用 `default`，不詢問。探測都是唯讀的（binary lookup、
server 與視窗狀態）。`C` 不受此表影響、一律 cd，且現在是 dashboard 保留鍵，綁在 `C` 的
`[[tui.tools]]` 需要改綁。

## Dashboard 的 optional 觀測

Dashboard 版本提示沿用既有更新設定與 release 快取，不執行升級。REMOTE 統計是
optional、帶時間的觀測。既有 remote JSON／cache v2 與 snippet JSON schema 1
新增 optional `metrics` 物件（Gist 另有 `node_id` 身份），既有欄位意義保持不變。
每個 count 包含 `state`、optional `value`、`observed_at` 與 optional 有界錯誤。
刷新失敗可保留舊數值／時間並標 `state: error`，此時 `attempted_at` 記錄較晚的
嘗試時間。缺欄位／null 不代表零，inventory `complete` 與統計分開。舊快取仍可讀；
GraphQL 權限不足或較舊 GitLab schema 只使統計不可用，repository 列表仍可操作。
請見 [dashboard 指南](../guides/dashboard-actions.zh-TW.md)。

## 開發儲存空間

`dev disk` 顯示最大的十筆資料。`dev disk scan` 統計已設定的儲存庫、已初始化的子模組、
已登錄的工作樹和常見開發快取。用 `--repo NAME` 限定儲存庫，或重複指定 `--path DIR`
取代預設探索。兩者並用會合併範圍。略過 Git 中繼資料與符號連結，父目錄扣除已列出的
子項目。Rust 建置目錄需有 Cargo 清單或建置標記。特殊路徑或暫存目錄請用 `--path`。

```sh
dev disk volumes --json
dev disk scan --kind rust --top 20 --older-than 14d --min-size 100MiB --refresh
dev disk advise --path ~/datasets
dev self cache clear size --dry-run
```

`--kind` 可用 rust、python、node、go、data、dev 或 other。先過濾再排序。
修改時間無法證明上次使用時間。量測快取最多沿用兩分鐘，指定路徑會略過快取。
JSON 含 `volumes`、`items`、`measured_at`、`cached` 與 `warnings`。
容量不含目錄本身。可取得時，`allocated_bytes` 對硬連結只計一次，
`estimated_reclaimable_bytes` 排除多重連結。空值表示未知或不適合估算。
複製區塊與快照可能讓實際回收空間較少。

`dev disk advise` 優先建議將編譯產物及常用模型放在 SSD。冷資料應先備份再評估外移。
剩餘低於 10% 或 20 GiB 時警告，低於 5% 或 10 GiB 時標示嚴重。
macOS 和 Linux 會盡可能顯示卷宗關係。加總容量前請確認 `physical` 與
`backing_mount`。Windows 保留邏輯容量掃描，硬體資訊標為未知。
磁碟指令不刪檔或搬移。清理 dev 快取若省略 `--dry-run` 會立即執行。
