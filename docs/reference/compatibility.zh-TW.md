---
description: 記錄 dev-cli dependencies、upstream preview status、documentation constraints 與刻意未完成的 behavior。
authority: project-and-upstream
status: evolving
verified_on: 2026-11-13
tested_with: Claude Code 2.1.259
lang: zh-TW
---

# 相容性與已知限制

## Catalog 唯讀報告

`dev repo tree --catalog FILE --json` 和 `dev repo duplicates --catalog FILE --json` 各自使用 `schema_version: 1`，不改變既有 catalog、`list` 或 `triage` 格式。`roots[].nodes[]` 用 parent 和 path 表達同一入口下的 gitlink。入口可能是 `not_found_locally`、`ambiguous`、`unknown` 或 `partial`，請查看 diagnostics。`duplicates[]` 分開列出 `memberships`、`checkouts`、`usage` 和 `ref_inventory`。

`match` 只比對同名 ref 的 object ID。`different` 不代表未 push，`not_advertised` 不表示遠端不存在物件。`unknown` 和 `not_checked` 都不是備份證據。

## Graduate wizard 與記住的名稱（v0.3.1）

TTY graduation 改用 CLI／TRY 共用 wizard 預覽並確認。`--yes` 與非 TTY
仍直接執行；`--dry-run` 不提示輸入或發布。新增 `--remote-url`、`--forge`、
`--namespace`、`--visibility`，保留 `[try]`／`--name` 與既有 `--remote`、
`--private`、`--push`。存在任一 remote 都會阻擋新增／建立 remote 的請求，
本機搬移保留全部 remotes。遠端步驟失敗改回傳非零，保留本機成功與已完成
遠端效果，不自動重試或回滾。

Schema 1 的可選欄位 `experiment.graduated_name` 與時間／路徑一起記錄最後
成功的本機 graduation 名稱。舊紀錄仍可讀；有效 POSIX／Windows
`graduated_path` basename 在記憶體中提供 fallback，不在讀取時遷移。
明確名稱優先，category 不會被記住。見 [Try 畢業](../guides/try-graduation.zh-TW.md)。

## v0.3 命令路徑與 Try demotion

17 個主要入口整理命令導覽；所有舊 root 捷徑、flags、退出行為與已文件化 JSON
保持相容。`work` 不改名儲存中的 task modes／states；分類後命令保留靜態 help／
completion 與安全邊界。`gist` 仍限 GitHub；`try <name>` 即使名稱是管理動詞，
仍維持 create-or-open。升級後重新載入 shell integration。見 [遷移對照](cli-v0.3.zh-TW.md)。

`tries demote` 只讓曾 graduate 的 Try 退回實驗區，保留目前檔案、Git／remotes
與 catalog metadata，不撤銷 publication 或建立 symlink。使用權、不完整觀察、
不安全目的地與 stale plan 會阻擋搬移；原位置必須仍安全位於目前 Try root，
否則需要明確 `--to`。本次不提供一般 repo 轉 Try、自動整份 clone eviction、
mirror 同步或遠端 Tab 搜尋。

Demotion 觀察所有可用的 runtime backends；不完整 coverage 不能證明沒有使用者。
Windows 上的 demotion 與同時執行的 dev lifecycle writers 必須全部使用
v0.3.0 或更新版本，才能在目錄搬移期間共用 lease。舊版 dev、直接執行的 Git
與外部工具不在這項搬移保證內。

Submodule 新增與 REPOS／REMOTE clone-URL 複製是擴充指令／動作。新增只支援網路
來源及全新目標，預設 pinned，保留其他 staged 工作；不收編 local clone，也不改變
日後初始化政策。新增失敗以明確 phase 回報並保留資料，retirement recovery journal
不適用於新增。既有 JSON 欄位與複製快捷鍵不變；`y u` 是新增的 URL 快捷鍵。

Submodule 工作區採擴充方式：舊 task 與既有 JSON 欄位維持可讀，成員意圖另有
版本化紀錄。完整的已初始化子 clone 回收仍要求遠端證明；共享／外部 storage、
本地獨有資料與不支援的 filtered／私有 metadata 會阻擋。
`objects/info/alternates` 仍是刻意保留的阻擋條件。

遞迴初始化現在會略過宣告 `update = none` 的子 repo，除非 task 選中它；這種缺席
的子 repo 不列入發布檢查，因此其 gitlink 不會對照子 repo 的遠端驗證。舊版會強制 checkout。`dev git submodule status --json`
為 `superproject-workspace` 布局新增 `convention` 與 `child_worktrees`，既有 graph
key 不變。

移除 linked worktree 仍需 `--recursive`，包含從未初始化或完全空的 gitlink。
只有子路徑不存在／真正為空、沒有保留的 Git store，且通過所有權／觀測檢查，
才可由本地證明為空，不必僅為移除而初始化、下載、取得遠端證明或 push。
Deinitialized 資料、orphan store、本地／ignored 檔案、非預期 `.git`、
symlink／reparse point 或不完整觀測都不是空狀態證明。Task／artifact claims
依路徑保護空子項目；符合路徑且非 discarded 的 artifact intent 即使 finalized
仍會阻擋，discarded 紀錄也保留於 plan authority。

實體上為空不免除 parent cleanliness 檢查。手動刪除 tracked gitlink 目錄會使
parent 變 dirty，在管理目錄修剪前就阻擋一般不帶 force 的移除。清理不會默默
建立／恢復空目錄來繞過檢查；從未初始化、由 Git 建立的正常空目錄可通過。

只可在既有鎖內修剪精確審閱的空 modules 管理目錄，並在 native directory-only
removal 前立即重新驗證身分與空狀態。Checkout 目錄留給一般不帶 force 的 Git
移除，不使用遞迴刪檔替代手段。修剪部分失敗會回報，不算 task retirement 成功；
真實 Git store 的 journal／rollback 與一般 worktree 安全檢查維持不變。布局
改變、子項目初始化或新增 claims 都會使 plan 失效。初始化／發布政策不變。
Done 後遞迴 handoff 需重新載入 shell integration。
見 [Submodule 工作區](../guides/submodule-workspaces.md)。

!!! note "術語規則"
    有公認中文譯名且本文使用中文時，首次以「中文 (English original)」呈現。產品名稱與 Git／CLI／agent domain terms 可直接保留英文；沒有公認譯名不得自創。程式碼、API／tool 名稱、CLI flag、套件名與路徑一律不翻譯。

這頁把 graceful degradation 與真正 limitation 分開。Command/runtime code 或 version-sensitive Claude Code 文件變動時必須重新驗證。

## dev-cli capability matrix

| Capability | Dependency | 缺少時 |
|---|---|---|
| 核心 repository/task/worktree 操作 | Git | 無法使用；Git 是唯一 hard runtime dependency |
| grouped runtime 與 agent activity | Herdr server + CLI | `auto` 改試 tmux、Zellij，最後 none |
| Herdr Desktop space 與 hc agent activity | herdr-core（`hc`）server，Herdr Desktop 視窗為 optional | 在 hc terminal 內 `auto` 優先選 herdr-core；沒有視窗時改開一般 hc terminal；不支援 worktree grouping、exact-pane launch 與 `--run` |
| named terminal session | tmux 或相容 Zellij | `none` 保留核心 behavior 與 shell navigation |
| GitHub pull requests/remotes | authenticated `gh` | Git 可用時 branch 仍能 push，可能需 browser/manual flow |
| GitLab merge requests/remotes | authenticated `glab` | 同樣 graceful fallback |
| `dev repo flow` manual review observation | review-capable authenticated `gh`、`glab` 或含 Azure DevOps extension 的 `az` | local flow 與 fetch-only choice 仍可用；review query 保持 UNSUPPORTED/ERROR，不推斷 absence |
| repository bootstrap publishing | authenticated `gh` 或 `glab` | local repository/scaffold 仍可使用；wizard 會說明如何 login |
| remote repository snapshot template | Git，加上 source 所需的 network/authentication | validation 會在建立 destination 前失敗，rendered URL userinfo 會 redact；local template 仍可使用 |
| native skill inventory | local filesystem 加 versioned `skills@1.5.23` path registry | 永遠可用；explicit add/update 需要直接安裝的 `skills` executable，且可能使用 network；repository-local npm bins 會被跳過，cooperating mutations 會 serialized |
| static MCP inventory | 可讀取的 supported agent config files | 缺少 source 代表 empty；malformed/unsupported source 產生 fresh partial diagnostics，runtime health 刻意不提供 |
| setup-capable project skills | skills provider 與 entrypoint interpreter | 未選取的 skill 會跳過；selected required setup 若缺少 interpreter，會在 scaffold mutation 前失敗；先取得的 clone 會保留 |
| staged lazygit message prefill | 會讀取 `LAZYGIT_PENDING_COMMIT` 的 lazygit version | files 仍保持 staged，dev 會印出建議 message；一般 Git commit 仍可使用 |
| worktree dependency setup | ecosystem manager（`uv`、npm、Cargo 等） | plan 回報 missing tool 並保留 checkout |
| remote portable-file plan/apply | Git、執行相容 `dev` 的 SSH target、matching existing clone/branch/commit；apply 另需 verified machine UUID pin | content 傳送前失敗或保持 target 不變；不推斷 clone/task fallback |
| interactive dashboard | terminal input/output | 透過 pipe 執行 bare `dev` 時輸出 plain task list |
| independent `dev repo flow [repo]` | interactive TTY input/output | 直接拒絕並指向 `dev repo context [repo]` 或 `dev work list --all --json`；沒有 piped/JSON Flow mode |
| interactive repository picker | terminal input/output；optional configured `fzf`-compatible selector | selector 缺少時使用 dev 的 built-in picker；non-TTY input 保留 line prompt |
| repository-note search | linked `modernc.org/sqlite` 與 FTS5 | 不需要外部 `sqlite3` executable |
| static SSH alias discovery/completion | readable user OpenSSH config | unavailable/unsafe file 會診斷；不需要 `ssh` process 或 network |
| SSH effective values、fresh probe、bootstrap 與 fleet transport | system `ssh` client | static `ssh list`、dry-run 與 local config plan 仍可使用；effectful SSH operation 以 capability guidance 失敗 |
| explicit Tailscale peer discovery | optional local `tailscale` CLI 及 available daemon | 該 source unavailable；普通 SSH、cached inventory 與 explicit LAN discovery 仍可使用 |
| canonical machine registry | linked `modernc.org/sqlite` | 不需要 external database executable；registry 缺失時只有 empty read-only view，明確 enroll 才建立 |
| public companion derivation 與 Ed25519 generation | system `ssh-keygen` | 仍可使用 existing validated `.pub`；derivation/generation unavailable |
| Windows OpenSSH target bootstrap/fleet helper | remote PowerShell + OpenSSH server | POSIX target 仍可用；沒有 PowerShell 時 Windows-specific installer/launcher 失敗，不改用 shell fallback |
| Windows 上的 terminal multiplexing | 原生 Herdr 安裝及可連線的 server | Runtime `auto` 在沒有可用 backend 時退回 `none`；`dev self shell-init powershell` 仍能移動 shell |
| in-place self-update | standalone install（非 Homebrew/Scoop/`go install`） | `dev self upgrade` 改為委派給對應套件管理器的升級指令 |
| verified ephemeral worktree apply | Git、compatible bounded Claude Workflow metadata、known task/artifact state 與每個 available runtime inventory | report 仍可使用，但 missing/unknown proof 絕不符合 apply eligibility |

## 已確認的專案限制

### MCP inventory 是 static 且刻意不完整

`dev agent mcp list` 會讀取 Claude Code、Codex、Cursor、Gemini CLI 與 OpenCode 的 documented static files。Absolute `CLAUDE_CONFIG_DIR` 會搬移 Claude user sources；local Claude rows 會保留 project key，documented user/project/local/managed project approvals 則用來標註 declaration state。這個 narrow approval calculation 不是一般化的 runtime merge。Scanner 不會啟動 server、執行 helper、連線 endpoint、查詢 health 或解析 credentials。Plugin caches、hosted connectors、remote organization config、inline `OPENCODE_CONFIG_CONTENT` 與 command-line-only inputs 都會省略。對 inventory 做 automation 時必須保留 JSON `coverage` object、additive `local_project_path` 與 scope-qualified duplicate rows。

### Note search 與 filesystem durability 依文字及平台而異

Latin note query 使用 term-wise prefix FTS 與 SQLite ranking。Non-ASCII query 改用 literal term-wise substring matching，因為 SQLite 的 `unicode61` tokenizer 不會切分任意 CJK substrings；這些結果不使用相同的 FTS ranking。

所有支援平台的 note write 都會 sync file 並 atomic rename。Unix 也會在 rename/delete 後 sync containing directory。Windows implementation 無法提供 directory-fsync 步驟，因此 sudden power loss 時的 durability guarantee 較窄。Cooperating `dev` processes 的 concurrent mutations 會被 serialized，且每次 Markdown replacement 都是 atomic；任意 external writer 不會參與這個 lock。

### 已 merge 的 pull request 不會自動收掉它的 worktree

`dev work done --pr` push 並建立 pull/merge request，之後保留 task、runtime 與 worktree，因為 integration 由 review 負責。`dev work sweep` 不會 query forge 推斷 request 後來已 merge。`dev repo flow` 只有在 operator 明確按 `R` 並核准 Query Review 時，才保留目前 run 的 exact head/base observation；它不會 persistent cache、poll 或自動 transition。

Portable provider evidence 僅包含 review 是否存在、provider、`open`/`draft`/`merged`/`closed`、URL 與 observation time。它不涵蓋 CI check conclusions、approvals、mergeability、comments 或 deployment status；unsupported/unauthenticated/ambiguous/malformed/failed query 也不等於 absence。請 fetch/驗證 named ancestry，再用 `dev work done --merged --base-ref <ref>` 或 Flow 的 Verify Merged 記錄 DONE。

`dev pr list --scope local --state merged` 現在會報告 forge 認定已 merge 的 request，以及各自對應到哪一個本地 checkout。`dev work sweep` 仍然不會去查它，這是刻意的：squash merge 產生的 commit 並不是本地 branch 的 ancestor，所以 forge 說「merged」無法證明這份工作能從 remote 復原。`dev work sweep --merged-worktrees` 用 `git merge-base --is-ancestor` 在本地證明 containment，而 `dev work done --merged` 需要明確的 `--confirm-squash` attestation。把 pull request 清單當成「該去看一下」的提示，而不是「可以刪」的許可。Squash 後 tree 相同不是 ancestry 證明，也不會免除 retirement 的 containment 檢查。

### Claude Workflow ephemeral cleanup strict 且具版本敏感性

`dev work sweep --ephemeral-worktrees` 支援以 Claude Code 2.1.259 驗證的 private
layout：validated fixed-depth `wf_*.json`、matching worktree meta 與 journal path、
`runId`、`status`、`workflowProgress` agent state/isolation、`worktreePath`、
`spawnedWithWorktree`、journal `started`/`result`，以及 same-ID resume existence。
Upstream 沒有 metadata schema version，因此 unknown add-only JSON fields 可接受。
Missing/wrong required type、changed 或 unsafe source file、duplicate/path mismatch、
exhausted bound 或 uncertain timestamp 會讓對應 evidence 成為 unknown/unavailable；
dev 不會猜測另一種 layout，也不會 decode payload fields。

2.1.259 layout 不會記錄 provider-observed branch、HEAD、common-dir 或 opaque
non-replayable worktree-registration generation。這些是 mandatory current-ownership
facts，因此 adapter 會讓 `provider-git-identity` 維持 unknown，其 claims 只供 report。
Canonical path、naming convention 或 GitDir pathname 都可能被重用，所以刻意不接受；
stale metadata 絕不能綁到 replacement checkout。

V1 沒有 operator attestation。`killed` 但缺少 matching child result、progress，或任何
same-ID resumed transcript，無論 age 都維持 `unknown`。只有 provider inactivity 與每個
Git/task/artifact/caller/runtime fact 都 known 且 safe 時才能 apply。`--no-runtime` 可產生
report，但不能 apply。Missing、prunable、unregistered 與 orphan path 僅供 report。
Command 絕不關閉 runtime、prune worktree registration、刪除 Claude metadata，或
force-remove/rescue/stash/commit dirty/ignored work。

此 adapter 在 provider-neutral audit/service 後方維持 provider-specific；dev 不會根據
path 或 branch name 推測其他 agent harness。若 Claude 改變 private layout，安全行為是
回報 unavailable capability 與 unknown candidate，直到 adapter、fixtures、tested version
與兩種文件語言同步更新。

### Pull request inventory 受限於 provider surface

GitHub 的 `gh search prs` account surface 無法回報 head branch、review decision 或 check status，因此這些 rows 是 `detail: "summary"`，也無法 join 到 worktree。Summary row 的 absent field 表示 surface 無法回報，不是 value 為空。GitLab account list 帶有 branch/merge detail，因此回傳 full row；但 GitLab list surfaces 都不回報 pipeline checks 或 normalized review decision。

Personal per-repository inventory 對每個 repository 的每個 requested role（預設 author 與 reviewer）可能各發一個 paginated query。預設只涵蓋 `dev` 有 task 的 repository；`--all-repos` 擴大 scan。`--repo` 同時 filter account rows 與 local targets。Account search 無法區分 merged 與 closed，所以 merged/closed/all 會將 account/all request narrow 到 local collection；JSON 回報該 effective scope。

Schema-version-1 local join 回報 expected/live branch、checkout existence、worktree registration、status availability/error，以及 expected branch 是否確實 checked out。只有這些 live checks 成功時才出現 Git detail。Azure DevOps pull request 完全不列出；configured target 會被報告為 unsupported，而不是讓 command 失敗。

### Explicit PR/MR actions

既有 `pr list` account/local/all 行為與 schema-v1 fields 保留。Repository pagination
新增 `--scope repo`、explicit provider selection 與 additive `pagination` object。
Selected details 可補上 list 缺少的 checks；absent、failed、stale、unsupported 都不等於
checks passing 或 ready-to-merge。

GitHub 與 GitLab 支援 URL-based view/diff/checkout，以及 guarded immediate squash
merge。Queue／auto-merge、GitLab trains、unknown permissions 或不支援的 policy fields
會阻擋 dev merge action，需使用 provider UI。不提供 admin override，也不把 provider-side
bypass 權限說成 atomic no-bypass 保證。Azure repository inventory 不代表支援 PR actions。

Diffnav 與 native gh-dash 都是選用。Live provider diff 可能省略 binary 或 oversized
contents；partial terminal preview 會標示，incomplete noninteractive patch output 會失敗。
GitHub search 有 provider result ceiling；過大或 incomplete search 必須縮小範圍，不能
回報完整 inbox。Native gh-dash 保留使用者原本設定與 keybindings。

PR checkout 保留 exact local changes，使用 task-free worktree 或具 catalog identity 的
獨立 Try clone；project setup 與 submodules 需要 explicit `--provision`。Merge receipts
是 private durable state，不是 cache。Unknown write 不自動 retry。Base sync 另行 guarded，
即使成功 merge 後 sync 失敗，也保留 confirmed remote outcome。Merge／sync 都不授權
移除 worktree、Try、task 或 artifact。

### Prompt open 使用 current terminal，不負責 runtime placement

`dev agent prompt open <recipe>` 在呼叫它的 terminal/TTY foreground 執行一個
configured child。它不會建立、focus、reuse 或 inject Herdr、tmux 或 Zellij pane。
在 Herdr 裡自然會留在 current pane。若要用另一個 Herdr pane，請手動建立或 focus、
進入 exact checkout，再從那裡執行 `prompt open`。

這與 `dev work start --run` 刻意分開；後者唯一可 dispatch 的 target，是本次新建
first-class Herdr worktree 回傳的 exact root pane。`prompt open` 不會提供 fresh runtime
surface，也不會放寬 exact-pane proof。`run` 是 non-interactive alternative：沒有 user
stdin，default timeout 為 10 分鐘；`open` 保留 stdin 給 conversation，沒有 default timeout。

Configured child 保留自己的 permission policy。Recipe instruction 是 read-only
guidance，不是 sandbox；`dev` 不會加入 permission flag、代答 approval prompt，或把
response parse 成 action。

### Prompt closeout report 不授權 cleanup

`session-close` 只計算 runtime-closure evidence。Covering agent 為 `idle` 或 `done`
時可以通過這一項 activity gate，但不證明 work 已 commit、artifact 已 finalize、review
完成或 task intent done。Caller-contained、mixed-purpose、active、unknown 與
unrecognized session 仍依 evidence 維持 blocked/unknown。

`workspace-closeout` 執行較廣的 read-only audit：target kind、registration/path、
status availability、clean Git state、沒有 in-progress Git operation、known base 與
containment、task completion、artifact reachability/finalization、runtime eligibility。
Merged pull request 只是 evidence。即使 audit 為 `eligible` 也只是 advisory；
`dev work retire` 在 mutation 前會重新收集與驗證 fresh state。兩個 recipe 都不會關閉
runtime、改變 Git/task state、刪除 branch/worktree 或授予 permission。

### Zellij exited session 已關閉，但仍保留 name

Zellij 會保留可 resurrect 的 exited session。`dev` 只辨識 exact
`(EXITED - attach to resurrect)` marker、從 live coverage 省略這些 session，並拒絕用其
name 建立新 session；可用 `zellij delete-session <name>` 回收。Live session name 只是含
`EXITED` 並不是 exit marker。若 session 在 native listing 與 layout inspection 之間退出，
open 會 fail closed 並要求 retry，不會在 requested checkout resurrect 舊 layout。

### Forge CLI 登入狀態只會被報告，不會自動重試

`gh` 與 `glab` 是選用且彼此獨立的，`dev` 永遠不會代替你認證。當某個 provider 的憑證缺少或被拒絕時，`dev` 會報告是哪一個 provider 以及確切的登入指令 — 例如 ``glab is signed out — run `glab auth login --hostname gitlab.com` `` — 並繼續使用另一個 provider 傳回的結果。`dev repo remote` 與 TUI REMOTE view 會呈現部分結果並發出 warning；Account/local `dev pr list` 只有在完全沒有任何 provider 通過認證時才會失敗；URL action 需要其 selected provider。`dev self doctor` 會探測登入狀態，所以「已安裝但未登入」的 CLI 在某個指令需要它之前就看得到。

只有缺少或被拒絕的憑證會用這種方式報告。Rate limit、權限或 scope 失敗，以及網路錯誤，都會保留完整的診斷文字（含失敗的指令），因為重新登入並不能解決它們。無論哪一種情況，原始指令與 provider 輸出都保留在被包裝的 error 之中。

### Agent session capture 只有保留欄位，尚未接線

Task schema 有 `AgentSession`，Herdr inventory 也能顯示 live agent session ID；production start/park/resume path 尚未 capture 或 attach 該 ID。這個欄位與 live inventory 只能視為 observability/future integration，不能承諾 `dev work resume` 會恢復 coding-agent conversation。

### Built-in forge cache TTL 與 generated config 不同

`dev self config init` 會寫 `forge.cache_ttl = "15m"`。沒有 config file 時，目前 built-in `Forge.CacheTTL` 的 zero value 代表既有 valid cache 不會因 age 被拒絕；explicit `r` 仍會 refresh。Freshness 也要求 source fingerprint 符合 configured GH/GL hosts 與 Azure targets，因此 endpoint change 不會被 zero TTL 隱藏。Legacy source-less cache 只能透過 explicit `--cached` 使用，並會標為 stale。Freshness 重要時請執行 `config init` 或設定 TTL。

較舊的 generated config 可能包含 `forge.remote_limit = 100`。此欄位仍可解析，
但 forge inventory 現在會完整 pagination，因此不再限制 synchronization。
`dev self config init` 不再寫入它；`dev repo remote --limit` 只在完整 inventory 搜尋
完成後限制 rendered matches。

### Lazygit staged-message prefill 是 best effort

`repo --check-in=stage` 會在正確的 worktree Git directory 寫入 pending message。
[Lazygit v0.59.0 的小寫 `c` 會使用該
檔案](https://github.com/jesseduffield/lazygit/blob/v0.59.0/pkg/gui/controllers/helpers/working_tree_helper.go#L191-L216)，但這是 lazygit implementation detail，不是 Git
interface；大寫 `C` 與一般 `git commit` 不會讀取它。Dev 不會覆寫內容不同的既有
draft。Draft write failure 只會產生 warning；staging 仍視為成功且不會 rollback。若
upstream integration 日後改變，staged index 與已印出的 message 仍是 recovery path。

### Portable files 不是 project transfer 或 backup

`dev fleet files` 只會傳送 explicit selected、bounded，且兩端都證明為
untracked 與 ignored 的 files。它不會取得 missing clone、轉移 task ownership/
catalog/notes、執行 worktree provisioning、監看後續變更、傳播 deletion、移除
source bytes、建立 remote-backup receipt、驗證 restore，或授權 eviction。Private
transaction staging 不是 user-facing backup/restore promise。

Source 與 target 必須已依 fetch identity、attached branch 與 exact commit 相符；apply
另外需要 verified `machine_id` pin。Native Windows payload 在 ACL、reparse-point、
held-root 與 atomic replacement guarantees 完成並測試前保持 disabled；machine
identity diagnostics 仍是 content-free。

### Windows 有 native SSH support，但 runtime surface 較小

`dev` 可在 `windows/amd64` 與 `windows/arm64` 編譯並執行，每個 release 都會附各自的 `.zip`。核心 repository/task/worktree operation 與 SSH host domain 都是 native：static discovery、protected-DACL managed fragment、reparse-point rejection、native `ssh-keygen.exe`、Windows Job Object cancellation，以及 POSIX/Windows remote bootstrap 都有 coverage。Fleet 也可透過 encoded PowerShell launcher target Windows OpenSSH。仍有下列差異：

- Herdr 支援原生 Windows。Runtime `auto` 檢查 backend 是否可用，無可連線 server 時退回 `none`；`cd` 指令與 PowerShell wrapper 仍可運作。Fleet 主機連線與受保護 repository workspace 準備的支援範圍分別說明於下方。
- Shell integration 是 `dev self shell-init powershell`。POSIX shell 透過 file descriptor 3 回傳目錄；PowerShell 無法繼承它，wrapper 改用 `DEV_SHELL_CD_FILE` 傳入 temp-file path。
- `dev fleet open` 會啟動子 shell（`%COMSPEC%`），而非取代 process，因為 Windows 沒有 `exec(2)`。
- `dev fleet machine-id` 可執行 content-free `_capability` probe，但 native `fleet files` plan/apply payload helpers 會在 content 傳送前被拒絕。
- 完整 Go suite 是 native `windows-latest` 的 required gate。CI 會列出所有 package，將 CLI/taskflow 的測試、Example 與 fuzz seed 分配至八個 runner；coverage audit 會拒絕漏跑、失敗或 timeout 的結果。SSH/fleet、cleanup、handoff、privacy 的專項 gate 仍保留。明確未支援的 POSIX mutation transport 使用狹窄的平台界線，並驗證 Windows 拒絕操作；affected tests/packages 與 CLI 也會針對 `windows/arm64` compile。
- Git 路徑在 linked worktree 與 alias 之間採用一致的 native filesystem identity，`~/` config 路徑可正確 round-trip。Machine identity 目錄從建立時就具備私密保護，cache/trust 暫存檔在寫入內容前先套用 owner/DACL。
- Operation lease lock 會驗證持有檔案的 identity，並在使用前保護原本已私密的 inherited DACL；owner 不符、權限過寬或被替換的 lock 會拒絕使用。明確的 Git template URL 與 SCP reference 不再被當成本機檔名檢查。

### SSH host management 刻意保持狹窄

Static `dev ssh list` 是 provenance/candidate scanner，不是第二套 OpenSSH evaluator。Dynamic `Match`、unsupported Include expansion、cycle 與 scan bound 會產生 `complete: false`；即使 plain `ssh` 最終可能選出 value，這些情況仍可 block mutation。`dev ssh show` 與 setup route resolution 使用 plain `ssh -G`，因此 configured resolver 與 `Match exec` behavior 可能執行。Fresh probe 會保留 `KnownHostsCommand`、`UpdateHostKeys` 與 host-key policy，不會強迫產生方便的答案。

Public-key bootstrap 要求 explicit key 或 explicit Ed25519 generation，且只安裝 public material。Config-only 與 existing-auth setup 不會安裝 key。Bootstrap 支援 bounded ProxyJump forms 與固定 POSIX/Windows OpenSSH installer；`ProxyCommand`、custom `AuthorizedKeysFile`、forced-shell policy 與無法提供 ACL 的 filesystem 需要 manual remediation。Remote installer 一旦啟動，cancellation/failure 會是 `unknown`，因為 key 可能已 append。Dev 會保留 local config/generated keys，且絕不嘗試 key revocation、private-key deletion/copying、`known_hosts` cleanup 或 automatic credential rollback。密碼儲存是另外明確選用的 credential 流程。一般 setup 保留 foreign directives；source-aware onboarding 與 SSH dashboard 使用以下 reviewed workflows。

### Direct mode 的 lifecycle 較小

Direct task 使用 canonical checkout，不能進入 COLD，因為 cold cleanup 會移除 repository 必需的 directory。需要跨機器 reconstruction 時使用 branch-only 或 worktree mode。

### Mediated safety 不涵蓋 raw/configured commands

`dev repo flow` 與 taskflow 的 PlanID、conditions、locks、revalidation 和 partial ledger 只保護 dev-mediated action。Task-backed lifecycle 與 exact unmanaged linked-checkout actions 共用 `internal/taskflow`，包含 exact unmanaged path retirement 的 contained removal；`sweep` 的 record-only reap、orphan salvage 與其他 narrow reconciliation paths 也仍在 taskflow 之外。不能假設每條 historical cleanup path 都已 migrate 或使用同一 planner。

Raw `git worktree remove --force`、`git branch -D`、直接 forge CLI、script，以及 bare dashboard 的 configured `[[tui.tools]]` command 都能繞過這個 boundary。它們是刻意保留的 expert/operator escape hatches，不應被描述成自動繼承相同 safety guarantees。

## 已實作、不能再列為 limitation 的 behavior

以下是歷史缺口，現行版本已實作：

- `dev repo new|create`、`repo clone` 與 `repo setup` 共用 preset-driven bootstrap pipeline。Plain explicit `repo new NAME` 仍維持 minimal；清楚的 Git URL、local Git path 或 owner/name 會改走 clone acquisition，保留 source history/remote。無參數 new-repository wizard 的第一個欄位也會偵測同樣 reference；建立新 repository 時，預設為 no 的 customization gate 讓正常 `agent-ready` flow 保持精簡。Bare `repo clone` 從既有 forge cache 選 exact URL；checkout 外的 bare `start` 會選 fast-discovered local repository，而 repository 內保留 immediate current default。兩者都保留 manual entry。Configured line selector 是 optional，且有 built-in fallback。Text fields 使用 TTY inline editor，因此 cursor keys 會編輯內容，不會插入 raw escape bytes；non-TTY reader 維持 line-oriented behavior。
- `repo clone --fork` 與 `repo fork [repo-or-path]` 需要已登入的 `gh`，僅支援個人 GitHub fork。它們會驗證 fork/source identity，將 `origin` 設為 fork、`upstream` 設為 source，保留 branch pull target，並把預設與原本指向 source 的 push 設定導向 fork。Remote 衝突或指向無關目標的 explicit push 設定會阻擋套用。Fork acquisition 會 clone 目前 source，不受個人 fork 是否過時影響。Dry-run 只讀；非互動套用需要 `--yes`。不隱含執行 setup、push 或 PR，失敗時保留已完成 effects；普通 clone 行為不變。
- `repo new` 可從 local directory/repository 或 Git source 的 optional branch、tag、commit 與 confined subdirectory 建立 fresh-history snapshot。未 pin 的 local Git tree 包含 tracked 加 untracked non-ignored files；non-Git directory 包含完整 current tree。Source `.git` metadata 會排除、URL userinfo 會 redact，不安全的 file types/paths 會在 destination 建立前失敗，held root/file handles 會限制 mutable-path races。Human plan 會預覽 paths 並警告 live snapshot，preset 也可選擇 catalog-repository subfolder。
- Repository setup 支援 `--check-in=commit|stage|none`（`auto` 用於 preset compatibility）。Staged setup 會執行 before-commit setup 與 `git add -A`，但不執行 `after_commit` phase；它不能 publish 或 handoff 到 `start`，並可依前述方式預填 lazygit 小寫 `c`。
- `agent-ready` 的 built-in 與 native setup paths 共用精簡的延後初始化 `AGENTS.md` starter，等用途與實作可核實後才維護。Common top-level ignore 只排除 `.specstory/statistics.json`；history、project identity 與 config 仍保持可見。Source 與 agent targets 相同的 selected skills 會共用一次 installer invocation。Optional `agent-history-hygiene` initializer 會另外寫入 pre-commit/gitleaks policy，並將缺少的 machine-local `.project.json`／`statistics.json` 規則 merge 進 `.specstory/.gitignore`；custom content 與 transcript history 都保持可追蹤。
- Project `.dev-cli/config.toml` 與 `.dev-cli/scaffolds.toml` 僅能保存 portable setup policy。Executable project configuration 會綁定 canonical Git common directory 與 exact content hash；hash 改變後必須重新信任。
- `dev ssh init/list/show/setup/probe/remove` 提供 explicit OpenSSH host onboarding，不建立另一套 host database。Dev 只擁有 dedicated Include、canonical `dev.d` fragments 與 opt-in generated fleet registration；所有 public SSH JSON 都是一個 versioned object，TSV list 則是 documented six-field selector。
- Fleet merge user-authored primary `remotes.toml` 與 strict generated `remotes.d` fragments、追蹤 `remote_os`，並對 Windows target 使用只允許 hidden helper 的 encoded PowerShell launcher。Primary duplicate aliases 保持 compatible；任何 generated alias collision 都 fail closed。
- `dev repo context --json` 提供 additive schema-v1 local/remote evidence，包含 source、age、freshness、completeness、null/error preservation 與 scoped readiness；只有 `--refresh` 執行 external probes。`dev status` 重用 cheap local readiness projection，不進行 network access。
- `dev fleet machine-id` 回報 observed UUID，不修改設定。`dev fleet files` 預設 report-only，使用獨立 `[local_files]` allowlist，在 content 前協商只能調低的 limits，並要求 explicit apply/replacement controls 與 matching target pin。

- `dev git worktree open --no-focus` 開啟／重用既有 registered checkout 的 runtime，但不
  activate、attach 或產生 shell `cd` handoff（包含 runtime `none`）。它回報
  branch/path/backend/handle 與實際 runtime surface，不建立／adopt／provision 工作、
  不啟動 agent；open failure 仍回傳 error。預設 `wt open` navigation 不變。
- `dev work start --focus` 會在 non-JSON creation 後 activate runtime。
- `dev work start --run '<shell command>'` 只會 dispatch 到本次新建 first-class Herdr
  worktree 的 exact root pane。它不能與 `--json`、non-worktree modes 或 non-Herdr
  runtimes 併用，也不等待 command exit。
- TUI navigation 會拒絕開啟 checkout 不存在的 COLD task，並要求使用 `dev work resume`。
- `dev repo flow [repo]` 是與 dashboard 分離的 TTY-only preview。它依 canonical Git common directory 顯示所有 registered worktrees 加 task-only rows；Enter 只建立 plan，`r` 只做 local reload，`R` 才選 fetch/query/both。Flow choices 不含 generic force、dirty discard、`--close-unknown`、`--assume-no-runtime`、shared writer 或 ownership takeover。
- Flow Apply 會重新載入 task revision與 Git/worktree/runtime/agent/artifact/remote authority，並在 runtime closure 與 removal 邊界再次驗證。Result 保留 attempted/completed/failed ledger；partial success 不宣稱 rollback。
- `DEV_TUI_TRACE` 從 `cli.Execute` 起算，無法涵蓋 OS process loading。`tui.initial_view_returned` 量測 model construction，不是 renderer flush 或 physical terminal paint；它適合同 profile 比較，不是跨硬體／network 的 universal guarantee。
- Runtime handle 現在保存 backend provenance，cleanup 前會重新驗證。
- `auto` runtime selection 已在 tmux 與 none 之間加入 Zellij。

- `dev work done` 在省略 `--ff`/`--pr` 且為 TTY 時會開啟 interactive finish wizard，把 dirty checkout 拿去跟 base 比較（commit、discard 或 cancel），不再直接拒絕任何 uncommitted change；non-interactive caller 仍須明確傳入 `--dirty` policy，且 destructive discard 需要 `--yes`。
- Human-readable output 現在具備 semantic color（`--color auto|always|never`），在 `NO_COLOR` 已設定、`TERM=dumb`，或 stdout/stderr 不是 terminal 時會自動停用。
- Explicit 與 non-interactive `dev work done` 只記錄 MERGED，並保留 runtime/worktree/branch。Bare interactive completion 可接續獨立 cleanup wizard：先 preview runtime agents，再把 caller-owned Herdr cleanup 交給 freshly created external coordinator，但仍使用普通 `dev work retire` guards。Active agent 與 mixed-purpose workspace 仍會阻擋。`dev work done --delete-branch` 仍直接報錯並指向 `dev work retire --delete-branch`，`--keep-worktree` 則以 no-op 警告。
- Interactive FF 保留 parent/canonical agent 與其他 task workspace；parent 占用時可重新檢查、改 PR 或取消。只有 exact idle/done task-worktree pane 可在最後 Apply 關閉。一般前景程序須另行同意 FF 改檔；interactive done/retire 須輸入 `CLOSE <workspace-id>` 才可終止已知程序。背景 jobs 未檢查；支援的 probe 失敗時阻擋。程序/topology 改變須重新預覽，舊 coordinator handoff 須重建。既有 unknown-runtime flags 不授權終止已知程序。
- `dev work retire --base <ref>` 覆寫 task／path 的整合驗證目標，依序解析本機分支、remote-tracking 分支、commit。Apply 重解同一輸入；類型／ref／OID 一旦改變，plan 就會過期。記錄的 fork-point commit 絕不暗中換成預設分支，無法證明整合就保持阻擋並提示 `--base <branch>`。`done --merged --base-ref X` 將 X 帶入 cleanup 提示、wizard 與外部 coordinator。刪除分支仍採 Git 自己的 upstream／HEAD `branch -d` 檢查；非 HEAD base 可能導致部分完成，分支與 DONE task 保留。
- `dev work sweep --base` 會傳入 DONE retirement；`--merged-worktrees` 也將已驗證 base 傳入 managed task。Retire／remove 的 worktree-list authority 只涵蓋同分支或相同／巢狀／包含路徑，因此先移除無關 sibling 不再使已核准 `--apply --yes` 批次後續 plan 過期；目標 lock／HEAD 或同分支 checkout 改變仍使其失效。
- `dev work sweep --merged-worktrees` 直接從 Git 列舉 linked worktrees，而非從 task registry，因此 branch 已被 base 包含的 unmanaged worktree 也能被 retire。Containment 本身絕不等於許可；dirty state、未 finalize 的 artifact、進行中的 Git operation 與 runtime 拒絕條件都仍會阻擋，且未加 `--delete-branches` 時 branch 一律保留。
- `dev work sweep --ephemeral-worktrees` 加入獨立的 schema-v1 Claude Workflow report。Path/branch convention 只供 discovery；只有 exact bounded provider linkage 與 fresh Git/task/artifact/caller/runtime evidence 才能授權 TTY/per-item apply。Apply 會 lock 並重新計算 fingerprint，以 non-force 移除，預設保留 branch；只有 explicit-base、unchanged、contained、zero-unique proof 才能執行 `branch -d`。
- `dev work sweep` 會把 branch 已不存在於 Git 的 branch-backed task 視為 dead，並提供 reap 該 record 的建議。這種 task 無法 finish、resume 或 retire，因為這些路徑都必須先解析 branch；在 `--apply` 之前該建議仍只是報告。
- 未知 command 會被回報，而不是被丟棄。`dev` 關閉了 cobra 自己的 error 輸出，先前又額外略過所有訊息開頭為 `unknown command` 的 error，因此打錯 command 時兩個 stream 都沒有任何輸出。現在會把訊息、cobra 的「Did you mean this?」建議，以及指向 `--help` 的提示寫到 stderr，exit status 為 1。
- 對 command family 傳入多餘的 argument 現在是 error，而不是安靜地印出 help。`dev git worktree bogus` 過去會印出 `dev git worktree` help 並 exit 0，因為 family 本身沒有 `Run`；現在每個 family node 都會回報未知 subcommand 並 exit 1，而單獨執行 family 仍會印出 help 並 exit 0。
- Argument 數量與 flag 錯誤會印出該 command 的 usage block。該 block 是否上色仍由 `--color` 決定。
- 每個 command family 的 help 都附上 ASCII orientation diagram 與 `See also: dev help <topic>` 指引，且 `dev help <command>` 會把 command 名稱或 alias 解析成對應 topic，因此 `dev help wt` 會連到 worktrees 頁面。
- Semantic color 已覆蓋所有 human-readable 介面，包含 interactive dashboard：`dev --color never`、`NO_COLOR` 與 `TERM=dumb` 現在也會關閉 dashboard 的顏色，先前並不會。
- `dev work sweep` 會 reap repository 目錄已不存在的 task。這種 record 先前無法被 binary 中任何 command 觸及：`done`、`resume`、`park` 與 `retire` 都會先解析 repository，dead-branch 規則排除 direct mode，stale-worktree 規則又需要有記錄的 worktree path。若有 live runtime session 則不會提出此建議，且 reap 只移除 dev 的 intent record。
- `dev work sweep` 會回報 task 記錄中存在、但 Git 未註冊，且只包含 agent artifact 目錄的 checkout。只有在其中每個檔案都與 repository 既有檔案 byte-identical 時才提議移除；其餘一律回報為 salvage 工作，即使加上 `--apply` 也絕不移除。
- `dev work sweep` 會處理 worktree 仍在磁碟上的 cold task。Inventory 一直有為 `dev work list` 與 dashboard 計算這項 drift，但 sweep 從未讀取它，因此只能顯示、無法處理。
- `dev work retire <path>` 會 reap 對應的 task record。先前只有 by-task 形式會設定 task identity，因此以 path 退休同一個 checkout 會留下 record；DONE 狀態與 identity 檢查維持不變。
- `dev self version` 會回報目前執行的 build 是否為已發布的 release，`dev self doctor` 也帶有同一行資訊，並顯示 install owner、呼叫／解析後的 executable 路徑，以及 `PATH` 上不同 `dev` 副本的警告。先前工具中沒有任何地方能回答「我是不是最新的？」，而 `go install ...@latest` 只會解析到最新的 tag，因此未 tag 的 feature 對安裝者而言等同不存在。
- Release 會發布各平台 archive 與 `SHA256SUMS`，並以 `CHANGELOG.md` 對應段落作為 release notes。先前的 release 只產生 GitHub release 物件，因此那些版本本來就沒有附加檔案。
- Release 會發布 Unix `.tar.gz`、Windows `.zip`，並更新 Scoop manifest（設定 token 時也會 push 到 bucket）。`daviddwlee84/homebrew-tap` 使用自己的 token，每小時或手動同步 stable binary formulas；checksum 與 formula 安裝驗證通過才會 commit，單一工具失敗會保留原 formula。可用 `gh workflow run sync.yml --repo daviddwlee84/homebrew-tap -f tool=dev-cli` 重試，不必重發 application release。Stable Homebrew 安裝使用預編譯 binary，`--HEAD` 保留 source build；本 repo 不再寫入 tap，也不需要 tap-writing token。
- `dev self upgrade` 會先查指定 release 的實際 asset 清單。獨立安裝有對應平台 archive 時，下載並以 `SHA256SUMS` 驗證；缺少該平台 asset 時，則在確認後原生編譯同一個 tag。新版 release 提供以 `SHA256SUMS` 驗證的精簡 `dev-cli_<tag>_source.tar.gz`，排除開發對話紀錄；舊版則使用 Go 設定的 module verification，下載量可能大很多。此 source fallback 與精簡 archive 自 v0.2.35 起提供。網路錯誤、缺少 checksum entry 或 checksum 不符都會停止升級。原生編譯使用已安裝的 Go、兩個 build workers 與 20 分鐘編譯上限；編譯成功且版本正確後才替換。`--check` 不會編譯，缺少工具會在確認前提示。Homebrew、Scoop 與 `go install` 擁有的安裝仍委由對應管理器更新。替換採 atomic rename（Windows 先移開 live `.exe`，下次執行清除）；準備期間目標檔案被更動時會拒絕替換。
- Android／Termux 目前沒有發布 binary。原生編譯依賴透過 `pkg install golang clang git` 安裝。Source upgrade 設定 `GOOS=android`、使用 Termux Clang 啟用 CGO，並停用自動 Go toolchain 下載。Linux archive 可能因 Android syscall 限制而失敗，因此不會作為替代。Go 需符合所選 release 的 `go.mod` 要求。尚無 source fallback 的舊版 binary，需先以原生工具把指定 release、經 checksum 驗證的 source archive 編譯到暫存目錄，驗證版本後替換獨立執行檔；完整 Termux 修復範例見 repository README。
- 原生 Termux 的 SSH setup 與 discovery 使用經驗證的 `/data/data/com.termux/files/home` 或 `/data/user/<Android-user>/com.termux/files/home` 私有家目錄，重新確認系統／app owner 與目錄身分；下層 symlink 與不安全使用者路徑仍會拒絕。Android SELinux app-data 標籤只比對、不重新設定；加密檔案保留繼承的 metadata。因 app 禁止 hard link，新檔案採 `RENAME_NOREPLACE`。共享儲存空間與其他 app-data 配置不在支援範圍。原生測試涵蓋首次設定、更新、金鑰生成、cache 寫入與 metadata 不符拒絕；desktop 測試保留 hard-link 攻擊案例。參考 [Android app sandbox](https://source.android.com/docs/security/app-sandbox)。
- macOS 的 guarded configedit／SSH 暫存替換只辨識 kernel 管理的 `com.apple.provenance` 標記（11 bytes，首 byte 為 `0x01`）。Kernel 為新檔指定 writer 的 provenance；dev 不複製來源值，也不要求替換檔保留該值，但同一檔案上的標記仍用於過期偵測。其他 attributes 與無法辨識的 provenance 值維持嚴格檢查。適用 hygiene redact／repair-encoding／restore 與 SSH init／format；apply／恢復錯誤保留底層原因。此 macOS 例外不放寬 Android 繼承標籤必須相同的檢查。
- 自 v0.2.23 起，`dev self upgrade` 會透過新版執行檔刷新已安裝的預設 bundled skill。`dev self doctor` 與 `skill install --check` 會顯示差異；`skill uninstall` 只移除未修改的 manifest-owned 檔案與相符連結。舊版發起或直接透過套件管理器升級時，需明確執行一次 `skill install`；自訂目錄仍需明確指定。詳見 [skills management](../guides/skills-management.zh-TW.md#bundled-dev-cli-skill)。
- Interactive `dev` command 每天最多印一行 dim 的「有新版」提示，來源是一天內的 release cache，永不因網路而 block。TUI 的 stale-cache background refresh 只會在 initial view return 後啟動。`[update] check = false` 或 `DEV_NO_UPDATE_CHECK` 可停用。

## Claude Code status matrix

| Surface | 2026-08-28 status | Compatibility note |
|---|---|---|
| core agentic loop/tools | official | exact tools 依 surface/model/policy 而異 |
| worktree isolation | official、快速演進 | cleanup、baseRef、resume 與 safety details 都有 version sensitivity |
| subagents | official | fork/background defaults 與 naming 在 2.1.x 中曾變更 |
| Agent view | research preview | 保留 manual sessions/worktrees fallback |
| agent teams | experimental、預設關閉 | 無 automatic worktree isolation；有 resumption/task/shutdown limitations |
| Dynamic Workflows | versioned feature | 需要 v2.1.154+；availability/config/limits 依 release 而異 |
| Agent SDK | official SDK | 不同 language SDK 的 parity 與 event availability 可能不同 |

`TeamCreate` 與 `TeamDelete` 是 v2.1.178 移除的 historical tools。舊 `Task` worker tool 已由 `Agent` 取代；兩者都不能與 Task-list metadata tools 混淆。

## Documentation stack 限制

- `mkdocs-static-i18n` 回報 `zh-TW` 不是 Lunr language，因此 Chinese search 沒有專用 Lunr stemmer/segmenter；navigation 與 pages 仍正常 build。
- `mkdocs-llmstxt` 在 static-i18n 重映射 pages 後會跳過內容；本專案以 deterministic local generator 取代空輸出，並恢復 strict build。
- copy-to-LLM plugin 在 zh-TW 頁的 button label 仍是 English；只有 cosmetic impact。
- MkDocs 與 Material pin 在 next major 以下，因目前 plugin stack 以 MkDocs 1.x/Material 9.x 為目標。

## 回報 compatibility change

更新 owning guide、兩種語言、這份 matrix 與[來源與時效](sources-freshness.md)。附 tested binary/version 與 code/test 或 official-source link。不能為了 documentation backward compatibility 保留已知錯誤敘述。

## 來源

- [`internal/runtime/runtime.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/runtime/runtime.go)
- [`internal/cli/flow.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/cli/flow.go)
- [`internal/taskflow`](https://github.com/daviddwlee84/dev-cli/tree/main/internal/taskflow)
- [`internal/forge/review.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/forge/review.go)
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
- [集中管理 Homebrew formula 同步](https://github.com/daviddwlee84/homebrew-tap#one-writer-for-formulas)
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

### Agent transfer 使用明確的相容設定

[Agent 設定互通](../guides/agent-interop.zh-TW.md) 提供 skills、五種 MCP 格式及
AGENTS.md／CLAUDE.md 的 plan/apply/undo。初始 mutation backend 為 POSIX；
Windows 在 protected-DACL／recovery 驗證前拒絕寫入。未知 policy／authentication
extension、OpenCode v2 與不能安全修改的 TOML layout 仍需原生 client 處理。
Local env launcher 綁定本機並保留來源，HTTP client 需要自己的 environment。
只有明確 prepare 可以執行固定版本的 skills provider，只有 check 初始化 MCP。
Inventory 新增的 interop receipts 是歷史紀錄，不代表 live health。

## Dashboard 生命週期新增功能

Dashboard workflows 共用 CLI／taskflow 規則，terminal handoff 在退出後執行。Try removal 是明確 disposal，不是已驗證備份的 eviction。Trash 使用 macOS／Windows native facilities 或 Linux GIO；不支援回收時停止，絕不自動永久刪除。Local Try JSON 只增加 removal identity／method，不移除既有 fields。詳見 [Dashboard 操作](../guides/dashboard-actions.md)。

## 明確的 SSH 主機管理

`dev ssh manage` 比對 SSH alias、fleet profile 及選用的 Herdr 0.9.0 saved
machines。名稱各自保留；註冊、改名／移除及 Herdr 啟用／停用都先選擇再預覽。
`dev ssh format`、`organize`、`restore` 提供可選的本機設定交易與私有復原。
既有 `ssh list` JSON／TSV 與 fleet snapshot 契約保持相容。詳見
[SSH 主機管理](../guides/ssh-hosts.md)。

## Local triage compatibility

`dev triage` 是新增介面，使用獨立 schema-v1 JSON。Guarded 同步不改 task state，清理另加 clone-bound ignored-directory guard。既有 sweep、flow、expert CLI flags 與 `dev work list --json` 維持原有契約。參見[本地工作整理](../guides/local-triage.md)。

## Dashboard 導覽與整理入口

Dashboard Enter 開啟 repository／task 列或進入 FLEET 主機導覽；Space 展開／收合 REPOS／FLEET 樹，平面列表不使用 Space。REPOS／TRY 的 `Ctrl+O` 提供整理目前項目、篩選結果或全部本地工作，多選集中在獨立 triage。`1–7` 依序切換 TASKS、REPOS、FLEET、TRY、REMOTE、SKILLS、MCP。TASKS 狀態篩選移到 action menu，`a` 仍顯示 done。點資料欄標題循環升序 → 降序 → 預設，例如 FLEET 的 HOST 可按主機聚集。排序只操作當前快照、每頁獨立保留於 session，未知值置底。Footer 保留兩行主要操作與導覽，另有版本／更新資訊列，工具／狀態篩選／排序放進 `Ctrl+O`，`?` 開啟目前分頁的 Keys／Guide／Manual。既有 `4–7` 自訂工具需改綁；`x`／Ctrl+A 不再是 dashboard 選取保留鍵。

Triage 用 repo／Try 群組 checkbox，支援滑鼠與 Ctrl+A 全選／取消篩選結果。返回 dashboard 時保留失敗摘要。Git 同步診斷包含類別、exit code、截長且遮罩的輸出與下一步；舊 receipt 無法還原已丟棄的原因。重試必須重新 preview，不會暗中登入、fetch 或 rebase。詳見[本地整理](../guides/local-triage.md)。


Skills management wizard 使用直接安裝的 `skills`（支援相容的 1.x，最低 1.5.23），
缺少時不執行 npx。一般 inventory 與 Go 更新檢查不依賴 provider。
Experimental install 是上游依來源／ref 重裝，可能更新 lock，不保證舊 hash。
Experimental sync 讀取現有 node_modules，僅作用於所選 project agents。
此契約不同於 transfer preparation 的 pinned provider／verified payload。
REPOS cache 只提供顯示，Git／runtime／task authority 仍需新觀察與操作前驗證。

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

## 目前分頁的 Help 與精簡 skill 入口（v0.2.24）

Dashboard Help 預設顯示目前分頁的 Keys，另外提供 Guide 與 Manual。
View 範圍只影響 TUI 搜尋，Manual 搜尋全部內嵌 CLI 主題。
所選列說明固定在開啟 Help 時的快照，不會刷新資料，也不能授權操作。
Help 不另行載入外部內容或探測。Dashboard、flow 與 triage 維持獨立介面。

Help 與 Ctrl+O 共用浮窗，最大 104 欄 × 32 列；少於 80 欄或 22 列時
使用全畫面。可點擊控制、拖曳捲軸、Help 放大與文章橫向捲動支援觸控。
關閉或捲動浮窗不會啟動下方 dashboard。既有 actions、approval 條件、
顏色語意、CLI flags 與 JSON 維持不變。詳見
[目前分頁的 Help](../guides/tui-repos-bootstrap.zh-TW.md)。

已安裝的 `dev-cli` 入口維持精簡，完整 references 仍隨 bundle 安裝，
只有相符的進階操作才讀取。`dev --skill` 與 `dev agent skill print` 仍印出
與安裝版逐 byte 相同的 `SKILL.md`，保留 dotfiles installer 契約。
語法查 leaf `--help`，流程查 `dev help <topic>`，協作細節則讀條件式
reference。既有安裝、ownership 檢查與刷新規則不變。

`--skill=true`、`skill print` 與 `help` 印出內容時，跳過 application
config 載入、release 提示／檢查及 Windows 升級遺留 binary 清理。
Cobra `--help` 與 `--version` 同樣保持靜態。一般指令（包含
`--skill=false`）仍執行啟動維護；文件指令仍回報錯誤 arguments、flags
與 color 值。

## Dotfiles 與 fleet 主機觀察

Chezmoi 為選用依賴。唯讀 dotfile status 不執行它，原生操作才需要。缺失、
衝突或不支援的設定保持 unknown；source revision 不是部署紀錄。作者 preset
可自由選用，experimental 推薦不代表已有對應平台的 dev 發行檔。遠端 status
需要相容的 dev，POSIX／Windows 都使用固定且不傳設定內容的 helper；舊版明確
回報不相容。原有 fleet list／snapshot JSON 欄位保留；repository snapshot 新增選用的
`git_known`，缺少此欄位的舊 snapshot 在 TUI 保持 unknown。TUI 背景讀取不進行
password fallback，快取 repo 命中在更新前仍是歷史資訊。Herdr 主機登錄需要
相容的 machine CLI；原生連線不要求本機 Herdr server 已執行。詳見
[Dotfiles](../guides/dotfiles.zh-TW.md) 與[主機動作](../guides/remote-fleet.zh-TW.md#dashboard-host-tree)。

## FLEET Herdr catalog 狀態

FLEET 預設隱藏本機；a 或選單可在本次 session 將本機以收合狀態顯示於最後。
隱藏本機時，搜尋與 coverage 同樣排除本機。HERDR 由共享的本機 catalog 查詢
呈現未加入／啟用／停用／混合／unknown，與 repository STATE、runtime LIVE
分開。Herdr 內外皆可逐 profile 啟用／停用／移除，遠端 sessions 保留，完成後
只刷新 catalog metadata。連線資格與 catalog 清理分開；--no-runtime 跳過 Herdr，
background_refresh 只控制 repository 的自動 SSH 讀取。這份 UI metadata 不改動
fleet snapshot JSON。詳見[主機控制](../guides/remote-fleet.zh-TW.md#dashboard-host-tree)。

Fleet Enter 與 `dev fleet open` 偵測 `HERDR_ENV=1`，並明確指定遠端 session。
Repository 準備需要相容的新 remote helper，在 Add／Enable 前驗證 path／Git
identity。Herdr 內回報原生 sidebar 目標，Herdr 外 attach 所選 session。
Herdr 0.9.0 沒有只操作呼叫者 client 的公開 activation API，因此兩條路徑都不使用
session-wide focus。舊 helper 在 workspace 副作用前失敗；取消或部分失敗不會
自動改開 SSH，`--no-runtime` 直接選 SSH。主機 Enter 不要求遠端 dev，可透過
原生 attach 完成 bootstrap。Herdr 外的 repository 準備需要遠端 server 已就緒；
若尚未就緒，先用主機導覽，再重試 repository。

Windows x86_64 的主機 Add／Enable／Connect 及主機導覽可使用 Herdr 0.9.1
或相容新版。平台與 server 相容性由原生 Herdr 檢查，安裝／替換確認也由原生
程式處理。Windows 需含 ConPTY 的完整套件。Dev 的 `_herdr-repo` workspace
準備仍限 Linux/macOS；Windows repository 請使用原生 Herdr 或明確 SSH。
連線設定須放在精確 SSH alias；fleet 額外覆寫與 password source 不會轉交。

## SSH 診斷契約

`ssh_diagnosis` 是新的 schema-v1 本機報告；既有 probe／show／list JSON 不變。
macOS、Linux、Windows 均提供原生路由 collector。不支援的 QoS marking 或無法
比較的 proxy／bind 路徑保持明確的 unknown／unsupported 狀態。

## Feedback 與修復契約

Feedback 新增 schema-v1 draft、issue preview/result、repair plan/result JSON。
報告與 issue receipts 是 durable private state；SSH 證據另有公開投影。
寫入前檢查 issue target/content revision 與 repair plan；發布結果 unknown 必須
先查核。`feedback-fix` 要求已驗證的 HOT task/checkout，啟動時必須明確指定 agent
profile。既有 start 預設與 JSON 不變。

## Machine registry 與 optional discovery

SSH dashboard 及明確擴展的 `ssh list` 會合併 local connection profiles、canonical
machine bindings 與帶時間的 source observations。Tailscale executable 是 optional，
`doctor` 只檢查是否存在。CLI／daemon 資料缺失不會停用普通 SSH 或 LAN discovery。
沒有 discovery flags 的 `ssh list` 與 alias completion 保留 static 契約；
`--tailscale` 明確讀取 local daemon status，`--lan` 只讀 cache，不掃描。

LAN discovery 使用原生實作，沒有外部 scanner dependency，只接受 bounded on-link
IPv4 ranges／ports。尚未提供 mDNS、IPv6 range scan、自動掃描或根據 hostname 自動
合併 identity。Open port、SSH banner、Tailscale online state、reverse-DNS name 都
不能證明 authentication。`ready` LAN report 代表所有 probe 已完成；增補的 `probes`
計數與 `no_reachable_endpoints` warning 用來區分無法連線的掃描（例如 macOS 區域網路
隱私權限）與空網路，status 值不變。

`paths.state_dir/machines/registry.db` 是 private durable SQLite store，使用已有的
Go driver，不需要外部 sqlite executable。Registry UUID 是 controller-local grouping
ID，不能取代 remote `machine_id` pin。Explicit unlink／merge 只改 registry 關聯；
來源變更保留 stale／unresolved。Discovery cache 可清除，registry 則不是 cache。
Source-aware setup 保留 native host-key policy，Tailscale policy authentication
使用 `--auth existing`；不會 enable Tailscale SSH 或管理它的 ACL。詳見
[SSH onboarding](../guides/ssh-hosts.zh-TW.md)。

## SSH key inventory 與 permission preflight

`ssh key list` 預設不需要 alias／OpenSSH evaluation；agent enumeration 可用
`--no-agent` 略過。明確 `--alias` 才透過 `ssh -G` 執行 configured Match exec／resolver。
Public-only candidates、unavailable agent、unsafe path、incomplete scan 都保留限制
資訊；不列出 private-key contents，兩種 catalog mode 都不 repair 或 install。

Setup wizard 只對 canonical SSH setup paths 及選定 key／companions 提供 exact、
reviewed tightening。無關檔案、ownership change、不安全 link／metadata 仍需手動。
自動 mode tightening 限 macOS/Linux；Windows 驗證既有 ACL，repair 仍手動。
後續取消也保留 completed repairs；permission stage 在主要 onboarding plan 前另外
確認。Optional registration 可確認零個 checkbox，與取消不同；必要 host／source
多選維持原本 cancellation 行為。

## SSH key provider 與 hardware／vault 邊界

Named Bitwarden／1Password／Secretive 或 custom agent 使用已驗證的 Unix socket、
public-only selector 與 canonical v2 managed fragment。不需新 directive 時 v1 bytes
維持不變；dev v0.2.37 及更舊版本拒絕管理 v2。Native Windows 明確 agent 選取仍需 pipe
identity attestation 才能開放，既有原生 OpenSSH agent 流程不變。Provider 路徑只做 stat；
明確 key inventory 才查詢 agent。只有原生 no-identities 回應可代表完整空 inventory，
一般 agent error 不行。Desktop handoff 綁定完整 baseline 與同一 socket instance。

一般 Ed25519 與互動 FIDO generation 分開。FIDO capability observation 不列舉裝置，
也不下載 resident key。Unknown 自訂 toolchain 可明確嘗試，但不能標為 hardware-ready；
已知不相容或不安全的工具會被擋下。Native Windows-controller generation 與自動 Secure
Enclave provisioning 仍不可用；remote fleet-source import 也不提供 named-agent 選取或
新的 hardware generation。互動 setup 不能證明需要 PIN／touch／passphrase 的 key 可無人值守用於 fleet。

Vault creation 有獨立確認與保留的公開 receipt。Bitwarden experimental memory／native-context
模式要求兩項同意、安全綁定 native profile／tool、固定 child environment／cwd，以及
no-interaction。Session／base URL 不是 endpoint 身分；native context 一致不會變成
endpoint-verified。無法支援的 ACL／路徑／wrapper／平台會 fail closed，不修權限或改原生
設定。Agent 尚不可見或之後取消 SSH，不會移除已建立 item；不隱含 retry、私鑰 import／
來源刪除，或 hardware／vault revocation。交叉編譯與 fake runner 不等於真實硬體／解鎖
vault 驗證。詳見 [key backends](../guides/ssh-hosts.zh-TW.md)。

## 獨立 SSH key doctor

`ssh key doctor` 只做 bounded local metadata reads，不依賴 ssh、ssh-keygen、agent
或 alias。即使可以修復，預設 report 也不 mutation。`--key` 明確限制 scope；
`--fix` 是另外確認的 action，使用 setup 相同的窄範圍 permission core。Incomplete／
blocked scan 阻止整個 fix；post-repair verification 保留 partial／unknown outcomes。
不新增 ownership repair、ACL rewrite、key-file content repair、recursive chmod 或
remote credential management。


## Remote SSH profiles 與 credential providers

SSH remote v1 helpers 與 local-files protocol 分開。Capability 可初始化 remote user
的 dev UUID，但不更新 configured trust pin 或 controller canonical registry。
Static export 不需 agent／SSH evaluation；selected resolve／key operations 為明確操作。
Remote dev 缺少／過舊只影響該 source，passive listing 可保留 stale cache。

Imported local aliases 使用 controller keys 與 host-key policy；remote-native connect
在 source 使用並重驗自己的 key fingerprint。兩者都不轉移 private key、forward agent，
或重試已執行 session。Windows helper arguments 仍限制在 allowlist 並以資料編碼。
Public companion derivation 是 SSH operation lock 內的本機 no-replace write，passphrase
仍由 native ssh-keygen 處理。

Password saving 為 optional，需相符的 controller authentication evidence。預設
system backend 使用 macOS Security framework、Windows Credential Manager 或可用的
Linux Secret Service；Bitwarden 使用已安裝且解鎖的 CLI。Provider missing／locked
不妨礙 key-based SSH，也不允許 plaintext fallback。Credential TOML 只含 scoped
policy／references；unknown write 不允許盲目重試。Explicit fleet password sources
保有優先權。Credential／SSH-key vault migration、YubiKey provisioning、Apple Passwords
export 不包含在這次功能中。

一般 native session 保留其餘 user SSH behavior。Private temporary password／exact-key
configuration 保留 supported settings，並拒絕 LocalCommand、port forwarding、SetEnv 與
含 `%` expansion 的 RemoteCommand。

未選 key 的 native-only ProxyCommand session 可在 fresh static／effective source 檢查後
連線，不產生 reconstructed route／proof authority；opaque route import、cycles 與
不支援的 selected-key flows 仍拒絕。

## Repository hygiene

`dev git hygiene` 支援 staged/worktree/history、各 repo 的 block/warn/off 政策、本機私人
規則，以及 macOS／Linux／Windows 的預覽改寫與恢復。CI 只使用公開規則。
Schema 1 的覆蓋範圍及 hook 契約見 [hygiene 工作流程](../guides/hygiene.zh-TW.md)。

`hygiene repair-encoding --file PATH [--invalid replace|remove]` 預覽工作檔
UTF-8 修復；`--apply --plan ID --yes` 套用已審閱計畫，artifact 另需
`--writer-stopped`。Index bytes 保持不變。Schema 1 保留
`unsupported_text_encoding`，coverage gap 新增可選 `encoding` 診斷與歷史
`commit`；修復 plan 的檔案也附編碼診斷。修復不代表 secret scan 通過。

### Hygiene summary JSON contract

`dev git hygiene report --json` 輸出 `kind: "hygiene_summary"`、`schema_version: 1`；
應優先使用它，不要解析 scan 輸出或人工表格。既有 scan finding 欄位不變；新增的
可選 `value_id` 以私人 repo key 與 category／rule／value 計算，讓相同值可跨檔
彙總但不暴露原值。Finding 與 file-summary 的 `file_id` 以私人 key 識別確切
路徑，避免不同檔案的遮罩路徑相同而混淆。舊報告可能沒有這些 ID。

| 欄位 | 契約 |
|---|---|
| `report_id`、`report_kind`、`scope`、`status`、`created` | 身分、歷史掃描結果與時間；摘要保留原掃描狀態 |
| `policy_current`、`checkout_current` | 目前有效政策摘要相符、checkout 根目錄相符；兩者都不驗證目前來源 bytes |
| `audit`、`public_only`、`rescanned`、`sections`、`top` | 掃描模式、本次是否重新掃描、選定分組與列數限制 |
| `filters` | 可選的 `dispositions`、`rules`、`categories`、`paths` 清單，於彙總前套用 |
| `totals` | `findings`、`occurrences`、`blocked`、`warnings`、`accepted`、`gaps`、`files`、`rules`、`scanned_files`、`skipped`；finding 計數反映篩選，coverage 保留整次掃描範圍 |
| `severities[]` | `disposition`、`findings`、`occurrences` |
| `rules[]` | `rule`、`category`、`disposition`、`findings`、`occurrences`、`files`，以及可選 `distinct_values`、`values[]`、`omitted_values` |
| `rules[].values[]` | `value_id`、`rule`、`category`、`masked`、`length`、`occurrences`、`files`、`findings`；絕不含原始值 |
| `files[]` | `file`、可選 `file_id`、`disposition`、`findings`、`occurrences`、`rules[]` |
| `categories[]` | `category`、`disposition`、`findings`、`occurrences`、`rules`（數量） |
| `findings[]`、`gaps[]`、`skipped[]` | 只有 `--findings` 才列逐筆 finding；coverage gap 與文字排除項仍保留 |
| `omitted` | 可選的 `rules`、`files`、`categories`、`findings` 省略數 |
| `file_counts_complete` | 舊 finding 沒有 file ID 時為 false；檔案數只是遮罩路徑分組的下限 |
| `values_shown`、可選 `values_truncated` | 是否要求遮罩值，以及擷取是否已達上限 |
| `values_status` | `complete`、`truncated` 或 `failed`；未擷取或舊資料為空／省略 |

未選取或空的可選陣列可能省略。分組依 block、warn、accepted，再依 occurrences
由多到少、finding 數由多到少、名稱升冪排列。`--top` 預設 10（`0` 全部），限制
排序清單與各規則的遮罩值列數，不截斷 totals。某規則選定的 finding 只要有一筆
缺少 value ID，就不回報 `distinct_values`。擷取上限不代表值已完整涵蓋。回報的
filter 值會依政策遮罩；無效的 path glob 會被拒絕。

預設最新查詢以 checkout 為單位並排除 snapshot；明確 `--report ID` 可選其他
checkout 保存的報告。這些是歷史觀測，不是目前 clean 的證明。彙總已保存報告即使
有 blocking finding 或 gap 也以 0 結束；不完整的 `--rescan` 先輸出摘要再以非零
狀態退出。摘要指令不能取代會阻擋 commit 的 scan hook。

預設 Go credential 語法驗證與 generic privacy 噪音過濾只改變新掃描的命中，
不改 schema 1 或已保存報告；一般與 audit 掃描共用這些語意。明確設定的私人規則
及自訂 secret detector 維持原語意；詳見 [hygiene 規則](../guides/hygiene.zh-TW.md)。

除非 `--report` 指定已擷取值的掃描，`--values` 會隱含重新掃描。公開資料只有
遮罩：secret 留前後各兩字元與長度（少於 12 只顯示長度）、已知私人規則
`[private:N]`、email `a•••@d•••.tld`、IPv4 `a.b.•.•`、IPv6 `first:•••`、home path
`Users/x•••`。原始值與所在行內容只留在 Git 外權限為 0600 的私人
`<report-id>.values.review.txt`，不進入 stdout／JSON／scan 紀錄。
`dev git hygiene review-path <plan-or-report-id>` 只印出私人路徑；勿將其內容貼入聊天、
Git 或 CI。擷取有數量與 byte 上限；過大的值會省略並標記 `values_truncated`。
附屬檔寫入失敗仍保存 partial 報告，附 `values_capture_failed` gap 與
`values_status: "failed"`，不提供 review-path 提示。

Hygiene redact／repair-encoding／restore／manage 與 artifact finalize／archive／
migrate 共用 artifact writer guard。其他涵蓋此 checkout 的 live agent 一律阻擋。
自動豁免呼叫者需每個目標 artifact 實際由 SpecStory 產生的固定 preamble 都含
合法且不同的 UUID。否則（包含呼叫者身分未知），須以全域
`--allow-shared-checkout` 明確聲明歸屬互不重疊；已識別為呼叫者自己的 live
transcript 即使有 override 也拒絕。`restore --apply` 檢查 receipt 的確切路徑；見
[writer 規則](../guides/hygiene.zh-TW.md#artifact-writer-guard)。

## Hygiene rollout 與勾選 skill 移除

Repo hygiene 是普通 commit procedure，不需安裝 agent skill。批次遷移保留專用
legacy finalizer 和自訂設定，尚未完整取代 agent-history-hygiene lifecycle。
Setup／scan 要求相容 gitleaks 8.x、最低 8.30；機器快取匯入不查詢遠端或 vault。

Skill 移除要求已驗證 native ownership 或 bundled manifest、明確 agent scope
與依賴檢查。Windows npm shim 移除使用系統 PowerShell 與 process-tree 取消；
不支援的 shell syntax 或其他 shim mutation 會拒絕。獨立 native removal tests
與完整 Windows suite 都是必要 gate；測試通過不擴大明確未支援的 mutation 範圍。

## Native artifact closeout（v0.2.40）

預設仍是 product-first：先 commit products，index 留空。可選
`prepare --specstory-path` 綁定精確 provider／UUID／capture-path，包含 archive
handoff，不放寬歧義、路徑穿越或 symlink 拒絕。Finalizer 重新檢查 live writer／
source guards 與鎖內 native intent revisions；`--writer-stopped` 不覆蓋已辨識的
live writer。

明確 co-commit 目前需要 `claude:UUID`、checkout 內 SpecStory capture、feature-only
index 與另外安裝的 canonical v2 helper。真實 wrapper 啟動時不可加
`--allow-commit`；dev 不啟動／關閉 agent。Canonical v2 原始碼在 `agent-skills`
獨立維護；dev 不內附或自動安裝／升級 helper，且要求已安裝的 helper 具備相容
v2 capabilities。缺少 capability、helper／tool 身分改變或 v1 journal 都拒絕；
native Windows co-commit 尚不支援，等待經驗證的 native backend。
External archive 不是 co-commit 目的地。

Native adapter 只觀察 executable 身分，不修改安裝內容。Python／Bash 必須解析為
root 或目前使用者擁有的 regular executable，且 group／other 不可寫入。
可寫入的 toolcache／framework 即使出現在 `PATH` 仍會拒絕；dev 不會 chmod 它
或放寬 guard。請選擇已符合信任條件的 interpreter／tool 安裝。

Queue 成功（包含 `queued_but_not_bound`）後，agent 必須保留 recorder 實際收到的
`queue_ack` 證據、回報 finalization queued 並退出。`--run-id` 只修復精確既有
binding，不製造 queue 或 lifecycle proof。外部 finalize 委派 prepare-only、
重新檢查 native Guard／CAS 與 helper journal revision，再允許一次可 commit 的
呼叫。結果不確定時只 reconcile。Commit proof 包含精確 parent／tree／完整
normalized message 與唯一 request 身分。Status／readiness 不 reconcile native
紀錄；schema-1 `artifact_handoffs` 把已保存 Intent 欄位與
`co_commit_observation`／`observation_error` 分開。

V2 在 run／sync／export 全程使用 no-cloud，要求精確 export digest 及 request／
session 關聯，不只看 idle 或 mtime。持久 private beforeimages 與 receipts 綁定
所有 finding occurrences 及 source／index／tool／policy 身分。可掃描的 staged
product 只唯讀檢查，sanitation 只修改選定 artifacts。唯讀 review 不授權 apply。
`reviewed_noncredential` 只解除該次已 sanitation run 的 rotation gate，不還原
secrets、建立全面豁免或繞過 hooks。真實憑證仍需輪替，unknown findings 仍阻擋。
見 [AI 產物](../guides/ai-artifacts.zh-TW.md)。

## Agent history archives

History policy 需透過 `artifact setup` 或 `repo setup --artifacts` 主動選用。
Capture 來源為 SpecStory Markdown 與明確選取的檔案；archive copy 需要 writer
結束的證據。Off 保存未掃描原稿，check/redact 使用 source 已啟用的 hygiene
規則。Native session DB、cloud resume、自動知識提煉、加密／LFS archive
filters 與原 remote 歷史替換不在此次整合內。

目前每檔 snapshot 上限 128 MiB、盤點上限 10,000 檔、每 plan 最多 256 檔。
Split 需要 git-filter-repo（native CI 固定 2.47.0）與完整可回復的本機 refs。
備份範圍及 partial results 明確列出。舊 commit finalizers 維持原流程；舊版
binary 無法讀取新增的 external-archive intent 欄位。

Intent 未直接符合 checkout 路徑時，readiness 先核對 canonical Git common directory
身分，再要求 moved intent 的分支身分。已證明屬於其他 repository
的 pending／finalized 紀錄不再阻擋 detached checkout，包含正常的 pinned
submodule。相關 pending intent、repository／moved-intent 身分歧義與無法
讀取的 store 仍會阻擋；精確 finalized receipt 檢查不變。子 artifact 觀測
失敗會回報實際原因。空子項目則使用前述較嚴格的路徑 claim 檢查，不繼承
parent 的 Git 探索結果。

## SSH dashboard observations (v0.2.34)

SSH dashboard 提供原生 discovery／setup 與 profile 樹狀清單。缺少 registry 是空狀態，不安全的 registry 則提供問題引導，不可推定 bindings 不存在。Cache 失敗仍保留本次 discovery。`[tui.ssh].background_refresh` 控制 Tailscale 背景狀態，不會掃 LAN 或驗證 SSH。活動紀錄是與 cache 分離的 durable 資料；Ping 可略過且不阻止 SSH，proxy 的直連層級維持未觀測。新增 diagnostic flags／fields 為增補，既有 alias／list JSON 契約不變。

## Snippet 分享與可組合 scaffold

語言／工具 components 為既有 presets 加入 gitignore 與需明確選取的 skill
建議。`--component` 覆蓋 preset 的 component 清單，`none` 清空；既有
`--gitignore` 保留覆蓋語義。舊 v1 設定與 legacy skill／placeholder ID
仍有效。普通 wizard 隱藏未改動的舊 skill 建議，不預先建立空 Claude plans
目錄或 placeholder；既有檔案與設定會保留。

[Snippets](../guides/snippets.md) 使用獨立的 GitHub／GitLab 身分與 metadata
snapshot。REMOTE 預設 repository，明確切換才顯示 snippets。帳號列表不遍歷
projects；--project 選擇一個 GitLab project。全文搜尋 byte budget 限制實際
檢索的文字，不代表 HTTP 傳輸量上限。人類與 JSON 輸出都呈現不完整 coverage。
GitHub secret 是持連結可讀，GitLab private 則使用帳號／project 權限。
建立結果未知時不自動重試。

## Dashboard 的 optional 觀測

Dashboard 版本提示沿用既有更新設定與 release 快取，不執行升級。REMOTE 統計是
optional、帶時間的觀測。既有 remote JSON／cache v2 與 snippet JSON schema 1
新增 optional `metrics` 物件（Gist 另有 `node_id` 身份），既有欄位意義保持不變。
每個 count 包含 `state`、optional `value`、`observed_at` 與 optional 有界錯誤。
刷新失敗可保留舊數值／時間並標 `state: error`，此時 `attempted_at` 記錄較晚的
嘗試時間。缺欄位／null 不代表零，inventory `complete` 與統計分開。舊快取仍可讀；
GraphQL 權限不足或較舊 GitLab schema 只使統計不可用，repository 列表仍可操作。
請見 [dashboard 指南](../guides/dashboard-actions.zh-TW.md)。
