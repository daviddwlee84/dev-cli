---
description: 在 dashboard 瀏覽 tasks、repositories、fleet hosts、experiments、remotes、agent skills 與靜態 MCP declarations、記錄 quick notes、inventory/adopt 現有工作，並以獨立 dev repo flow 檢查 guarded lifecycle。
authority: project
status: evolving
verified_on: 2026-09-24
tested_with: skills 1.5.23; Claude Code 2.1.252; Codex/Cursor/Gemini CLI/OpenCode docs 2026-09-01
lang: zh-TW
---

# TUI、Repository、Quick Notes 與 Bootstrap

!!! note "術語規則"
    有公認中文譯名且本文使用中文時，首次以「中文 (English original)」呈現。產品名稱與 Git／CLI／agent domain terms 可直接保留英文；沒有公認譯名不得自創。程式碼、API／tool 名稱、CLI flag、套件名與路徑一律不翻譯。

Standard input/output 都是 terminal 時，直接執行 `dev` 會開啟 interactive dashboard；透過 pipe 執行時會輸出 plain task listing，讓 shell composition 保持可預期。

`dev repo flow [repo]` 是另一個獨立、僅限 TTY 且標示為 preview 的全螢幕介面，不是 dashboard 的 tab 或 view。它聚焦單一 canonical repository 的所有 registered worktrees 與 task-only rows，並把 lifecycle intent、live evidence 與 plan-first actions 並列；完整說明見 [Repository Flow 預覽](repository-flow.zh-TW.md)。

## REPOS 的 submodule 明細

主列與 linked worktree 只顯示一行統計。選 `Ctrl+O → Submodules` 查看完整路徑、狀態、阻擋原因和不完整的觀測。用方向鍵、PgUp/PgDn 或滾輪捲動，Esc 返回原本的選取與篩選。只使用已載入的資料，不需要 catalog。

## 八個 view

REPOS／REMOTE 支援 `y u`，row action menu 也有 **copy clone URL**。REPOS 只在
本機讀取選中 checkout 的 fetch URL，優先 origin，多個候選時要求選擇。REMOTE
複製 CloneURL，其次 SSHURL，不拿瀏覽器 URL 代替。缺少／不安全的 URL、stale
selection 與 clipboard 錯誤不會觸發 clone／fetch 或複製空字串。要加入 dependency，
請用 CLI 的 [submodule 新增 wizard](submodule-workspaces.zh-TW.md)；dashboard
本身不新增 submodule。

| View | 回答問題 | 來源 |
|---|---|---|
| TASKS | 我正在處理什麼？ | task registry 加即時 Git/runtime facts |
| REPOS | 本機有哪些持久 repositories？ | 設定的 scan roots 與 local catalog |
| FLEET | 設定的機器上有哪些 repository 與 active work？ | 已接受的 local REPOS snapshot 加上透過 SSH 取得的 remote `dev` snapshots |
| TRY | 哪些 experiments 能 resume、archive 或 graduate？ | experiment catalog 加 live facts |
| REMOTE | 有哪些 repository 能 open 或 clone？ | authenticated `gh`/`glab` inventories 與 cache |
| SKILLS | 從目前 context 啟動 agent 時會讀到哪些 skills？ | context-first targets 加 `A` all-repositories toggle |
| MCP | 該 context 會暴露哪些 MCP declarations？ | 使用相同 shared scope 的 sanitized static config |
| SSH | 如何連到某台機器？ | local aliases、canonical registry、cached discovery 與 provider membership |

初始 TASKS frame 會先建立，不等待 runtime auto-detection、project-root lookup、
cache decode、shell tool probe 或 optional release refresh 完成。TASKS、REPOS 與
TRY 接著由同一個 shared local cycle 獨立發布；REMOTE、SKILLS、MCP 與 SSH 維持
lazy，FLEET 則延後逐台預熱。每個被請求的 view 都有自己的 generation：`r` 會 supersede 舊讀取，晚到
結果會被忽略，refresh 失敗時保留可用 rows，而成功的空結果會移除過時 rows。
Cache acceptance 與目前 live load completion 是不同階段；可能從未開啟的 optional
view 不存在虛構的 all-tabs-ready 狀態。

單次診斷 trace 必須指定一個尚不存在的 absolute path：

```bash
DEV_TUI_TRACE=/tmp/dev-tui-trace.json dev
```

Private、bounded JSON 會在 alternate screen 還原後才寫入。內容只有 relative timing、
aggregate row counts 與 categorical view/generation/outcome fields，不包含 repository/task/host/tool
名稱、paths、commands、key values、URLs、handles 或 raw errors。它不是
`stats.db`，也不會送出本機。`tui.initial_view_returned` 只代表 Bubble Tea view
string 已建立，不代表 terminal 已 rasterize。

用 `tab`、`h`/`l`、左右鍵，或 left-click visible tab 切換。Left-button
press 選取 visible row；點目前反白列就開啟 actions，包含鍵盤或啟動時預選的列，
不限兩次點擊間隔。Wheel 每次移動三列；right-button press 先選取 row，再開啟
該 row 的 actions。Modified row click、motion 與 release 不會啟動列；開啟選單的點擊
只開選單，另行點選項目才執行。Enter/`o` 開啟目標。Mouse tracking
啟用時，部分 terminal 的原生文字選取需要按住 Shift/Option。

## 即時篩選清單

八個 dashboard views 都可按 `/` 邊輸入邊篩選。輸入時用上下鍵選取可見結果，
輸入框仍保持焦點，查詢文字與文字游標不變，也不執行操作或觸發網路請求。
`j/k` 與其他字母仍是搜尋文字。左右鍵、Home/End 只移動文字游標；只移動游標
或未刪除任何字元時，保留目前結果選取。只有查詢文字真的改變才選取第一筆。

Enter 保留查詢與選取並離開輸入，不會開啟該列；回到清單後再按 Enter，才執行
所選列原本的開啟操作。輸入時也可直接按 Ctrl+O：保留關鍵字與目前選取、離開
輸入並開啟原本的動作選單，不必先按 Enter。關閉選單後回到已篩選的清單，
不會回到搜尋輸入狀態。原本的 action readiness 與 active-clone 限制仍有效；
選單內的搜尋與清單關鍵字各自獨立。
篩選時按 Esc 會清除查詢。即使所選 repository 尚有
pending observations，輸入框與按鍵提示仍會顯示。Notes 搜尋仍需 Enter 才送出
查詢；forms、SSH dialogs 與 Ctrl+O action search 保留各自的行為。

## 目前分頁的 Help（v0.2.24）

按 `?` 或點 footer 的 **Help**，預設開啟目前 dashboard 分頁的 **Keys**，
頂部保留該頁的 TL;DR。Help 分成三個頁籤：

| 頁籤 | 內容 |
|---|---|
| Keys | 本頁操作、通用導覽與已設定的工具，包含可用狀態及必要條件 |
| Guide | 使用流程、欄位、顏色與符號；開啟 Help 時擷取的所選列唯讀快照 |
| Manual | 全部內嵌 `dev help` 主題，相關主題優先，另有共用 workflow TL;DR |

Keys 與 Guide 共用搜尋，先列快捷鍵、再列說明。預設只搜尋選定的 Help
分頁；選 **All views** 才搜尋七頁。切換說明範圍不改變實際 dashboard
分頁、選取、filter 或排序。所選列的解讀只出現在開啟 Help 時的那一頁，
保留 unknown、loading 與 cached 狀態；它說明擷取時的畫面，不能當成
執行操作的新證據。

REPOS 的 Guide 解釋：青／藍色選取會覆蓋原列色，橘色表示 dirty paths，
不能只憑灰色判定 Git clean。另包含 `⇡N`／`⇣N`／`⇕`、`=N`、`+N`、`!N`、
`?N`、`clean`／`local`、未知 `?`、舊快照 `~`、載入或截短 `…`，以及各欄
`—` 的不同含義。LIVE、WT、task 數量、logical owned SIZE 與 LATEST
各有說明。其他分頁有自己的圖例，例如 MCP 綠色表示設定啟用，不能推斷
server 正在執行或健康。實際顏色受 terminal palette 與 `--color` 影響。

Manual 搜尋主題名稱、標題、小節與全文，並顯示摘錄；開啟結果會定位到
命中段落。一般段落換行，程式碼、ASCII 圖與表格保留結構並支援橫向捲動。
文章內 `/` 查找、`n`／`N` 切換命中；Back 保留上一層搜尋與閱讀位置。
每篇文章都標示對應的 CLI 指令。

用 `1–3` 或點頁籤切換，`v` 或點 **View** 選範圍，`/` 或點搜尋欄輸入，
`j/k` 選取或捲動，Enter 閱讀。PgUp/PgDn、滾輪與可點擊／拖曳的捲軸
瀏覽長內容；文章的橫向捲動按鈕或左右鍵可查看過寬的程式碼與圖。
Esc 依序停止輸入、清除查詢、返回上一層、關閉 Help。非輸入狀態下 `q`
直接關閉；輸入中的 `q`、`v`、`f` 等字元仍是文字。
在即時 Help 索引／結果搜尋中，上下鍵選取項目，不離開輸入或移動文字游標；
`j/k` 仍是文字。只移動文字游標會保留選取，只有文字改變才重設結果。Enter
保留查詢與選取，不會開啟項目；離開輸入後再按 Enter 才閱讀。文章內查找／捲動
保留既有 Enter 送出與 `n`／`N` 切換命中的行為。

Help 與 Ctrl+O 共用有 **Expand**、**Close** 的浮窗，通常最大為
104 欄 × 32 列、四周至少留兩格；少於 80 欄或 22 列時使用全畫面。
Help 可按 `f` 放大。點外部只關閉，不會啟動背景列；浮窗支援拖曳捲軸，
dashboard 列啟動仍忽略 mouse motion。

開啟與搜尋 Help 只讀內嵌文章、既有工具可用狀態及畫面快照，不另行探測
Git、forge、runtime、provider 或 MCP。Flow 與 triage 維持各自的 Help。

## 啟動 repo 與掃描設定（v0.2.24）

啟動時仍顯示 TASKS。首次切到 REPOS 時，預選啟動目錄所屬的 repository，
保留原排序並讓該列出現在可視範圍。子目錄、alias 與 linked worktree 透過
Git common directory 對應；linked worktree 選取 repo 主列。使用者手動選取、
篩選或排序後，晚到的資料不會再把游標拉回啟動 repo。

啟動所在 Git repo 未被掃描設定涵蓋時，REPOS 顯示可點擊的 **Add this repo…**
與 **Scan parent directory…**，Ctrl+O 也提供相同入口。前者把主 repo 根目錄加入
`paths.repo_paths`，後者把該根目錄的父目錄加入 `paths.scan_roots`，依原有最大
深度 3 的規則掃描同層專案，不使用目前子目錄當候選根目錄。零散位置優先用
repo_paths；專門集中存放專案的目錄適合用 scan_roots。

兩種操作都先預覽實際設定檔（尊重 `--config`）、路徑、範圍與欄位變更，並提供
可點擊的確認／取消。較長的預覽可在文字上使用滾輪或 PgUp/PgDn 捲動。
只追加所選欄位，保留註解、項目順序與省略欄位繼承的預設值；避免重複加入，
不自動合併或刪除既有項目。儲存後重新載入本機清單並選取新加入的 repo。
掃描失敗或不完整維持未知，不會直接當成未納管提示加入。

自動寫入使用 macOS/Linux 的 guarded file backend，保留 metadata，並在
`$XDG_DATA_HOME/dev/config-recovery` 保存私有復原紀錄。設定檔被同時編輯或
repo 身分改變時拒絕套用舊預覽。Symlink 設定檔、不支援的 TOML 格式或平台
會提供手動修改內容與設定編輯器入口。若儲存成功但重載失敗，會分別回報。

## 常用 actions

### TASKS

```text
enter/o   開啟選取的 task
p         park warm 並輸入 next action
c         編輯 next action
n/N       quick-add／瀏覽 repository notes
ctrl+o    task state filters
```

COLD worktree task 必須透過 `dev work resume` 重建；TUI 不會用 generic open action 靜默重建。若 worktree 已遺失或不再由 Git 註冊，必須先執行 `dev work sweep`，讓它在 resume 或 reap 前回報需要 salvage 的 agent artifacts。Enter 不會開啟只剩 artifacts 的 abandoned directory。Terminal 寬度至少 97 cells 時，TASKS table 會顯示 display-width-aware `REPO` column；更窄時保留原 columns，並在 detail 顯示 repo/path。

### REPOS

```text
enter/o   ad-hoc open，不建立 task
n         透過 clone-aware `repo new` wizard 建立 repository
a/N       quick-add／瀏覽 repository notes
space     展開 linked worktrees
f         切換 repository 主列的 favorite
m         編輯 repository tags/summary
d         追蹤目前 branch 的 direct work
s         啟動 isolated work：branch + worktree + provisioning + runtime
H         開啟 repository activity heatmap
y         開啟 copy/context actions
```

展開後會顯示每個 linked worktree，包括 harness-owned `(ephemeral)` 與未受管理的 `(external)` checkout。LIVE column 將 runtime activity 與 task state 分開。

在 repository 主列按 `f`，或從 action menu 選 **Add favorite / Remove favorite**，
可切換持久保存在 catalog 的收藏 (favorite)，以 `★` 顯示，不觸發完整重掃。
一般排序、欄位排序或反向排序後，favorites 仍穩定分組置頂；各組內的順序不變，
worktree 子列仍跟隨所屬 repository。篩選仍排除不符合查詢的項目。這不新增
FLEET、TRY 或個別 worktree 的收藏、自動記錄最近使用，或新的 CLI 指令。

目前主機且位於目前 discovery scope 內的 favorites，即使沒有 presentation cache，
也會先顯示 provisional rows，並優先於一般 enrichment 派送處理；正常 discovery
仍在背景繼續。目標遺失時維持 unavailable，不清除 favorite。

REPOS 的 cached、loading、refreshing 或 runtime-pending rows 也可按 Enter/`o`
開啟；操作當下會驗證所選的確切目錄、Git common-directory 身分與子 worktree
註冊狀態，不必等待全域 inventory 或 runtime listing。Runtime resolution 與
原生 Herdr handoff 仍可能耗時，非 Git 目錄的開啟仍受支援。導覽不建立 task、
不啟動 agent，也不 fetch；pending 狀態不會被清除，dirty-state、lifecycle、
cleanup 與 batch observation guards 均維持原有條件。搜尋時第一次 Enter
仍只離開輸入，回到清單後再按 Enter 或 `o` 才開啟。

REPOS 為空、篩選後無結果，或所選列尚有 pending observations 時，仍可按 `n`
或 Ctrl+O → new repository。這個入口不依賴所選列，選單開啟期間該列消失也不會
阻擋；但進行中的 clone 仍會阻擋建立。Dashboard 會 suspend 到
`dev repo new --handoff stay`，保留 config/scaffold overrides，成功後重新載入
local TASKS/REPOS/TRY state。原生 wizard 仍要求確認，並在 mutation 前重新檢查
目的地、nested-repository 限制與 exclusive creation。其他依賴所選列的操作及
REMOTE clone 的 freshness checks 維持不變；TUI 不會另外維護縮減版 creator。

共用 wizard 的 `agent-ready` 只保留簡短指引，等使用者交代專案用途後才維護專案規則。
Claude plans 只寫設定，不預建空目錄或 `.gitkeep`。進階設定前可組合多個語言／工具
components，自動合併 gitignore。Python 的 `python-project-best-practice` skill 另行
明確勾選，沿用既有 skills provider 與原生 lock 安裝，不執行初始化。
舊 hygiene／knowledge 建議預設隱藏；明確選取、自訂設定與既有 flags 仍然相容。

`dev repo context [repo]` 會輸出 TUI copy menu 相同的 agent-ready Markdown context，包含 paths、Git/worktree/runtime facts 與 tasks。`--json` 加入 schema-v1 evidence/readiness contract；只有 `--refresh` 會 live-probe optional forge 與 configured fleet sources。

### 獨立 Repository Flow

```text
dev repo flow [repo]         依 cwd 或明確 repo 開啟 canonical repository
j/k 或 Up/Down          選 surface row
h/l 或 Left/Right       選 action
Enter                   只建立 plan
r                       只更新 local facts
R                       明確選 fetch refs、query review 或 both
```

Flow 的 `CANONICAL`、`MANAGED`、`UNMANAGED`、`HARNESS`、`TASK-ONLY` 與 `CONFLICT` rows 各有不同 action set。只有 READY plan 經 `y` 或 exact typed token 的第二次 confirmation 後才 Apply；沒有 generic force、dirty discard、`--close-unknown`、`--assume-no-runtime` 或 shared-writer override。Runtime `none` 顯示為 unobserved，不會被解讀成已證明沒有 session。Result 會保留 partial step ledger，Apply 後再 fresh local reload。

### TRY 與 REMOTE

TRY 管理低成本 experiment、可逆 archive/restore、mark 與 graduation。Archive 是整理，不是 deletion 或 disk reclamation。

REMOTE 延遲載入，因此 startup 不等待 network。Private XDG cache 會在 first
view 後 decode，並保存完整 paginated inventory；fresh rows 不需要 network，
stale rows 仍可搜尋並在背景 refresh。Oversized／malformed payload，以及
fingerprint 屬於其他 configured GH/GL host 或 Azure target 的 cache 都會被忽略。
GitLab 使用 explicit `GITLAB_HOST`／`GLAB_HOST`（預設 `gitlab.com`），不從 cwd
推測 host；成功但為空的 inventory 會清除舊 rows。Enter 開啟既有 local clone。
對尚未 clone 的 repository，`c` 會確認受限於 `project_root` 的 destination；
`enter` 執行 clone 並留在 dashboard，`o` 則在 clone 後開啟。`e` 可把 destination
編輯為相對於 `project_root` 的 `Category/name`（例如 `Personal/api` 或改用其他
目錄名稱）；`tab`／`shift+tab` 會在本機 repository 已使用的 category 間循環，
同一個 session 內下一次 clone 會預設沿用上次選的 category。若 `project_root`
超出 configured REPOS discovery roots/depth，會在 mutation 前拒絕。Git clone 與
local-only、generation-guarded REPOS refresh 期間，row 與 status 會持續顯示 animated
marker；`q`／Ctrl-C 會要求取消，但不會拋棄 in-flight result。Snapshot 接受後，REMOTE
會標成 `repo`，REPOS 也能立即搜尋。若 Git 失敗後留下 destination，REMOTE 會把
exact path 標成 `inspect`，不會自動刪除或提供誤導性的 retry。`r` 才會
強制更新 forge inventories。使用 `/vis:private` 可精確過濾 visibility。只有 REMOTE row
能解析到 local clone 時才能使用 notes。TRY 保留 lowercase `n` 建立新 Try，不會改成
repository note。

### CLI repository pickers

Bare `dev repo clone` 會對既有 private forge cache 開啟 picker。它使用各 provider
的 exact clone URL，絕不 implicit refresh network，並保留 manual URL/path/`owner/name`
選項。Stale 或 incomplete cache 仍可選，但會顯示 warning；cache 必須明確 populate
或 replace：

```bash
dev repo remote --refresh
dev repo clone
```

在 checkout 外，bare `dev work start` 使用相同 picker UI 選 fast live local discovery
的結果，之後才 full resolve 選定 repository 並規劃 task。在 repository 內則保留
immediate current-repository default，不掃描所有 configured roots。Default external selector 是 `fzf`；
executable 缺少時 fallback 到 built-in Bubble Tea list，`[picker] command = []` 會
強制使用 built-in。相容 external command 從 stdin 讀 candidates，並須在 stdout
原樣回傳一行。Non-TTY caller 保留 line prompt，絕不收到 picker UI。

Repository 的 `contrib/television/dev-remote-repos.toml` 與
`contrib/fzf/dev-repo-clone.bash` 會組合相同 public source，不建立另一份 inventory：

```bash
dev repo remote --refresh                 # 只在明確要求時 populate／refresh
ref="$(tv dev-remote-repos)" && [ -n "$ref" ] && dev repo clone "$ref"
source contrib/fzf/dev-repo-clone.bash
dev-repo-clone-fzf
```

兩個 external recipe 都需要 `jq`、只讀 `dev repo remote --cached --json`，並將
一個 quoted clone URL 傳給 `dev repo clone`。它們是供 copy 或 symlink 的範例；
dev 不會修改 Television、shell 或 chezmoi config。

### FLEET

FLEET 採遠端主機樹。本機預設隱藏；按 `a` 或使用選單，才在最後以收合狀態
顯示並重用 REPOS。隱藏時搜尋與 coverage 都排除本機。Repos 尚在載入時，
主機列與動作仍可用。Space 展開／收合主機，Enter／`o` 導覽至主機或 repo；
Ctrl+O／右鍵開啟選單。
HERDR 欄由共享的本機 catalog 查詢呈現登錄／啟用狀態，與 SSH snapshot 分開。
Enable／disable／remove 操作精確 profile，遠端 sessions 保留；多筆先用 picker
選取。r 更新選取主機及 catalog metadata。有效快取持續可搜尋並標示時間與範圍。

初始畫面後五秒或提早進入 FLEET 時，開始一次性的缺少／過期快取預熱，不跳出
密碼提示。設定 [tui.fleet] background_refresh = false 可保留純手動更新。
搜尋包含收合主機的已知 repos，暫時展開匹配項，不額外觸發 SSH。詳見
[主機樹與 Herdr 動作](remote-fleet.zh-TW.md#dashboard-host-tree)。

## Repository quick notes

在 TASKS，lowercase `n` 開啟單行 quick-add prompt。REPOS 將 `n` 保留給 new
repository，並以 `a` quick-add note；兩個 view 都用 uppercase `N` 開啟選取
repository 的 notes overlay。Child worktree 會透過 catalog identity 解析到同一個 canonical repository。

```text
j/k       移動
/         搜尋 body、tags 與 repository；Enter 才送出查詢
Enter     展開或收合 Markdown body
a or n    新增另一則 note
e         用 VISUAL/EDITOR 編輯 body
d         進入確認；y 才刪除
Esc       不改資料並返回
```

可選的 REPOS column `notes` 顯示數量。Table 寬度有限，因此預設不啟用。Notes 存在時，repository detail 顯示數量與最新 preview；task 能解析到已載入 repository row 時，task detail 才會顯示。

不使用 TUI 也能操作同一份 source of truth：

```bash
dev repo note add "try event subscription" --repo api --tag idea
dev repo note list api
dev repo note search "event subscription" --repo api
dev repo note show <id-or-prefix>
dev repo note edit <id-or-prefix>
dev repo note delete <id-or-prefix>       # 會確認
dev repo note path api
dev repo note reindex
```

Note ID prefix 必須唯一，且至少八個字元。

Configured `paths.state_dir/notes` 下的 Markdown 是 durable data；`$XDG_CACHE_HOME/dev/notes.db` 只是可重建的 search index。精確 flags 請見[命令與設定 reference](../reference/commands-config.md)中的完整 generated command reference。

SKILLS 與 MCP 都會等目前 REPOS generation 被接受後才延遲載入。在 Git 內，兩者只掃描
exact startup checkout 加 global/user sources，符合從該處啟動 agent 實際會讀到的內容，
不再混入無關 projects。在 Git 外，startup context 保留 cross-repository inventory，掃描
所有 accepted REPOS targets 加 ordinary startup directory。Uppercase `A` 會在本次 TUI
session 讓兩個 view 共用 context/all-repositories scope；切換時先清掉舊 scope rows，再以
generation guard reload，而未顯示的另一個 capability view 仍維持 lazy。Refresh 時會保留
可用 rows；warning-only partial inventory 仍維持 fresh，且 visible capability view 會在
REPOS recovery 後自動繼續載入。

SKILLS 直接讀取 versioned `skills@1.5.23` 77-agent path registry 與 lock files；
不會執行 Node、`skills`、npm、`npx`、agent detector 或 project code。同名
project/global/repository rows 保持分開。Presence 與 embedded `dev-cli` integrity
是 local facts；update state 則是獨立的 lock-recorded upstream comparison。`c`
是明確且 grouped 的 Git source check；`a` 開啟 upstream interactive installer；
`u` 先確認，再於該 row 的 checkout 更新選取且受 lock 管理的 skill。Check 直接
hash Git object bytes，不建立 checkout；依 locale 排序的 non-ASCII folder hash
維持 unverifiable。Mutation 需要直接安裝的 `skills` executable，會跳過
repository-local npm shim、拒絕 source-less lock，並在 cooperating `dev` processes
之間 serialized。Filters 包含 `repo:`、`scope:`、`agent:`、`update:`、
`presence:` 與 `integrity:`。按 `e` 會開啟 row 的 primary installed `SKILL.md`（missing row
則開 lock file）；`y` menu 可複製 file path (`p`)、safe summary (`s`)、sanitized
source URL (`u`) 或整份 raw file (`f`)。

MCP 會讀取 Claude Code、Codex、Cursor、Gemini CLI 與 OpenCode 的 static
declarations。它保留 file/scope rows 與 exact Claude local project key，不猜測
一般化的 effective config；只有 Claude documented user/project/local/managed
project approvals 會被解析。Absolute `CLAUDE_CONFIG_DIR` 會搬移 Claude user
sources。Configured/enabled/disabled 不代表 connected 或 healthy。Provider-specific
environment reference names 與有限 OAuth facts 會保留；其 values、raw arguments、
URL credentials/path/query/fragment 與 indirect file content 都會在 row 進入 model
前被丟棄。Scanner 不會執行 server、helper、URL 或 agent MCP command。Filters 包含 `repo:`、`agent:`、`scope:`、`transport:`、
`managed:` 與 `state:`；`r` 只重讀 static files。按 `e` 會開啟 selected declaration
的 `ConfigPath`；`y` menu 可複製 path (`p`)、sanitized declaration (`s`) 或整份 raw
file (`f`)。Raw copy 只讀 local regular file、上限 1 MiB 且不使用 network，但可能把
同檔的 credentials 與其他 declarations 放進 system clipboard；rows 與 structured
output 仍維持 sanitized。`e` 會編輯 private working copy，在 atomic replacement
前立即 revalidate observed source，並在偵測到 conflict 時保留 working copy。

## External tools

```bash
dev tui tools
```

設定的 tool 會在暫停 alternate screen 後，透過 `$SHELL` 於選取 checkout 執行。`interactive = true` 使用 `$SHELL -lic`，讓 local aliases/functions 能解析；跨機器需要 portability 時應使用 `PATH` 中的真實 executable。Availability probe 會在 first view 後以 bounded background load 執行；rendering 不會啟動 login shell，尚未解析的 binding 會 fail closed。

```toml
[[tui.tools]]
key = "L"
name = "lazygit"
run = "lazygit"
```

Key 區分大小寫，且不能覆蓋 globally owned dashboard binding。為相容既有設定，`A` 仍可配置，但在 SKILLS/MCP view 會優先執行 scope toggle。離開 editor 後可 reload 多數 config；更換 runtime backend 需要重啟 TUI。

Configured tool 是刻意保留的 escape hatch：它在選取 checkout 執行任意 configured command，不會自動繼承 `dev repo flow` 的 PlanID、conditions、agent occupancy 或 revalidation guards。Raw Git／forge command 也是同樣邊界；operator 必須自行確認其 safety。

## Inventory 現有機器

先產生 report：

```bash
dev repo bootstrap ~/code /mnt/work
dev repo bootstrap ~/code --json
```

Scanner 會辨識 canonical checkout、linked worktree、bare repository 與 symlink alias，再依 Git identity 去重。

建議的 organization layer 是 non-destructive symlink index：

```bash
dev repo bootstrap ~/code --index ~/Projects --layout flat
dev repo bootstrap ~/code --index ~/Projects --layout flat --apply
```

Physical move 是另一個更嚴格的 mode。Move plan 會阻擋 dirty repository、linked worktree、live session/current working directory、會損壞的 alias、occupied destination 與 cross-filesystem rename；任一 row blocked 時，apply 不會移動任何 repository。

## Adopt 進行中的工作

Bootstrap 回答 **repository 在哪裡**；adoption 回答 **哪些既有 branch、worktree 與 session 正在工作**：

```bash
dev work adopt
dev work adopt --apply
```

Adopt 預設只回報；只有 `--apply` 加確認後才寫 task entry。它不會移動、改名或刪除 checkout，也會排除已辨識的 harness-ephemeral worktree。

## 來源

- [`skills@1.5.23` agent path registry](https://github.com/vercel-labs/skills/blob/v1.5.23/src/agents.ts)
- [Claude Code MCP configuration](https://code.claude.com/docs/en/mcp)
- [Codex MCP configuration](https://learn.chatgpt.com/docs/extend/mcp?surface=cli)
- [Cursor MCP configuration](https://cursor.com/docs/mcp)
- [Gemini CLI MCP configuration](https://google-gemini.github.io/gemini-cli/docs/tools/mcp-server.html)
- [OpenCode MCP configuration](https://opencode.ai/docs/mcp-servers/)
- [`internal/help/topics/tui.md`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/help/topics/tui.md)
- [`internal/cli/flow.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/cli/flow.go)
- [`internal/flowtui`](https://github.com/daviddwlee84/dev-cli/tree/main/internal/flowtui)
- [`internal/help/topics/notes.md`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/help/topics/notes.md)
- [`internal/cli/note.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/cli/note.go)
- [`internal/help/topics/bootstrap.md`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/help/topics/bootstrap.md)
- [`internal/cli/adopt.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/cli/adopt.go)
- [`internal/cli/bootstrap.go`](https://github.com/daviddwlee84/dev-cli/blob/main/internal/cli/bootstrap.go)

## Dashboard 生命週期新增功能

[Dashboard 生命週期操作](dashboard-actions.md) 說明 task 完成／恢復／retire／recovery、完整 start wizard、Trash 與 repository browser actions。`Ctrl+O` 開啟所選 row 的選單；TASKS 的 `a` 只顯示已完成 tasks。

## Dashboard 導覽與整理入口

Dashboard Enter 開啟 repository／task 列或進入 FLEET 主機導覽；Space 展開／收合 REPOS／FLEET 樹，平面列表不使用 Space。REPOS／TRY 的 `Ctrl+O` 提供整理目前項目、篩選結果或全部本地工作，多選集中在獨立 triage。`1–7` 依序切換 TASKS、REPOS、FLEET、TRY、REMOTE、SKILLS、MCP。TASKS 狀態篩選移到 action menu，`a` 仍顯示 done。點資料欄標題循環升序 → 降序 → 預設，例如 FLEET 的 HOST 可按主機聚集。排序只操作當前快照、每頁獨立保留於 session，未知值置底。Footer 保留兩行主要操作與導覽，另有版本／更新資訊列，工具／狀態篩選／排序放進 `Ctrl+O`，`?` 開啟目前分頁的 Keys／Guide／Manual。既有 `4–7` 自訂工具需改綁；`x`／Ctrl+A 不再是 dashboard 選取保留鍵。
小寫 `f` 現在保留給 REPOS favorites；原本使用它的自訂工具必須改綁其他可用按鍵，例如大寫 `F`。

Triage 用 repo／Try 群組 checkbox，支援滑鼠與 Ctrl+A 全選／取消篩選結果。返回 dashboard 時保留失敗摘要。Git 同步診斷包含類別、exit code、截長且遮罩的輸出與下一步；舊 receipt 無法還原已丟棄的原因。重試必須重新 preview，不會暗中登入、fetch 或 rebase。詳見[本地整理](local-triage.md)。


## 載入、選單搜尋與多年活動

REPOS 讀取附時間的顯示 cache 並先加入 scope 內的 favorites，再逐批發布
discovery 與 Git observations。Runtime 較慢時，其他 repo 資料仍會出現。
Enter/`o` 會驗證所選目標，不必等待完整 inventory；pending／cached observations
仍不能授權 lifecycle、cleanup 或 batch actions。New-repo wizard 是獨立入口，
仍保留最終 mutation checks。完整 discovery 才移除消失的一般項目；unavailable
favorites 保留 catalog 偏好。失敗保留 stale／unknown。`r` 保持本地 refresh；
`dev self cache clear repos` 只清除快照，不移除 favorites；SIZE 沿用其獨立 cache。

載入串流期間順序保持穩定：cache 或 favorites 畫面決定順序（cached 列已加入
已記錄的 tasks，並帶上次的 worktree 數與 live runtime 排序提示），之後才
discover 的 repo 接在後面，完整快照只重排一次，選取跟著原本的 repo。`O`、
`R`、欄位排序與設定重載會立即重排。提示只用於排序：LIVE 只顯示實際觀察到的
session，cached／pending 列仍保留 action guards。進度與 size 結果以短批次套用，
一波 observations 只重繪一次。SIZE 在列有 target 時就顯示上次量測值；超過
size cache TTL 的舊值標示 `~`，直到載入後的正常量測取代，掃描量與並行度不變。

Ctrl+O 選單與子選單支援 `/` 篩選、方向鍵及 Enter；Esc 先清除搜尋，再關閉。
`H` 先顯示 stats，再自動補齊所選 repo 的完整本地 Git 歷史，refs 未變時使用
checkpoint。每年一張圖，由最早年份往下排列，支援滾輪、上下鍵、PgUp/PgDn、
Home/End；窄畫面按週分段。`r` 更新，`b` 強制 backfill，不 fetch。
Git 活動仍是每個非 merge commit 估算 20 分鐘。

REPOS／SKILLS 的 action menu 可開啟獨立
[Skills 管理 wizard](skills-management.zh-TW.md)，提供 scopes、多選、檢查與預覽，
不增加大頁籤。


### 本地載入測量

macOS、Go 1.26.4、60-repository 隔離 fixture，各情境跑三次的中位數如下。
時間取自 trace 接受資料的時刻，不是 terminal 完成繪製的時刻；Git 仍在背景更新。

| 情境 | 首批 repository 資料 | 完整本地 snapshot |
|---|---:|---:|
| 原 dashboard | 3,896 ms | 3,896 ms |
| 新版，無顯示 cache | 14 ms | 3,911 ms |
| 新版，有顯示 cache | 15 ms | 2,819 ms |

首批顯示不再等待完整掃描；完整掃描仍受檔案系統與程序負載影響，不把 cached Git
事實視為即時狀態。Recovery 詳情在選到 repo 時讀取；已完成觀察的 rows 可先操作，
其他 repo 繼續載入。

## SSH connection view

第八個頁籤以每台機器為父列，Space 展開各 SSH profile。已配置連線優先，
組內依最近透過本機 `dev ssh connect` 或 dashboard 發起連線的時間排序；
沒有紀錄者依 alias 字母排列。CONNECTION、ENDPOINT、SOURCES、CHECK、USED
使用一致欄寬；窄畫面隱藏補充欄位，詳情保留完整來源、身分狀態及時間。
排序、篩選與 discovery 重新分組時保留選取的 profile。

`c` 全程留在 dashboard：選 Tailscale，或 LAN 介面、明確 IPv4 範圍及 ports。
LAN 預設 port 22，維持最多 256 個位址、16 ports、30 秒的限制；畫面顯示
已完成端點與發現數。取消保留已取得的觀測。結束後清單切到「本次發現」，
避免舊篩選藏住結果；回到全部連線時恢復先前篩選。Cache 寫入失敗仍保留
本次資料並提供處理入口。缺少 SSH config、registry、fzf 或選用 provider
不妨礙 LAN discovery。

在尚未配置的候選按 Enter，開啟帶入確切 endpoint 的原生設定表單。確認 alias、
remote user、port 及認證方式；預設只存 SSH config，Fleet 與 Herdr 分別勾選。
預覽包含首次初始化及明確 machine bindings，確認後才交還終端處理 SSH/key
或 Herdr 的原生互動。返回時顯示各階段完成、失敗或 unknown，並選取新增的
profile；後續認證／provider 失敗保留已完成設定。LAN scope 改變須重新探索／審閱。

選項欄位會列出所有選項並以括號標出目前值，例如 `config · existing · [key]`；
←／→ 或 Space 切換。在 **Key** 欄位按 Enter 或 Space 會開啟 picker，列出有檔案的
本機 keys、**+ Generate a new key** 與手動輸入路徑；Esc 回到表單，選取 key 會把
認證方式設為 key。**+ Generate a new key** 會先開啟小表單填寫新 key 路徑與可選
comment，再回到原表單。可用的 Bitwarden、1Password、Secretive agent 與已驗證的
`SSH_AUTH_SOCK` 內的 key 也會列出。Agent-only 選項保留確切 fingerprint 與 socket；
不可用的 provider 則顯示操作指引。Security-key generation 另可設定 type、provider、
resident handle、verify-required 與 application；審閱會說明原生 touch／PIN 流程與
可能保留的硬體作用。自動 Secure Enclave 建立仍不可用。
Vault 選項會先做獨立的 creation 審閱，再回到 SSH setup；之後取消 SSH 表單，
仍會保留 item receipt。Bitwarden desktop handoff 只顯示新可見的 agent key，
不宣稱已觀測到 vault item 建立。

在有 LAN 或 Tailscale 候選的列按 `Ctrl+O`，可選 **set up this discovered target…**，
表單會帶入該觀測及相符 profile 的 user。在已配置的 profile 按 `Ctrl+O`，可選
**set up / install an SSH key…**：有多個 profile 時先選確切 profile，再選 key、
設定 Remote OS 與選用的 Fleet／Herdr，然後審閱。連線設定不可修改；foreign alias
只安裝 public key，managed alias 另會在審閱中顯示記錄為 IdentityFile。

`p` 提供 profile、整台機器或篩選結果的快速網路測試／完整 SSH 驗證；開始前
先確認確切目標。DNS／route、Ping、TCP、SSH banner、handshake、host-key、
authentication、session 分層呈現。Ping 不通仍測 SSH，proxy 不改成繞路直連。
最多同時測四個 profiles，每筆 30 秒，Ping 2 秒，SSH 階段 15 秒；取消保留
已完成結果。Network-only 成功不代表登入成功。

最近使用與測試結果分別保存在 `paths.state_dir/ssh/activity/` 的私有 durable
紀錄；測試不更新 USED。使用時間記錄程序真正啟動，包含失敗嘗試，只涵蓋本機
透過 dev 的連線，不匯入 shell history。測試保留 profile revision、觀测時間及
可取得的 route context；舊結果是歷史觀測，不是即時連通或刪除設定的依據。
清除 discovery cache 不刪活動紀錄。

首畫面先讀本機資料與 cache。此頁啟用時，預設 `[tui.ssh].background_refresh = true`
每五分鐘最多更新一次缺少／過期的 Tailscale 觀測，查詢最多五秒；失敗保留原時間。
可關閉以只讀 cache。`r` 重讀本機狀態，LAN 掃描與 SSH 測試仍須使用者觸發。
即使清單空白，`Ctrl+O` 也可開啟問題與建議動作。

## 批次 hygiene 與 skill 移除

REPOS → Ctrl+O → hygiene 可查看設定狀態、最新既存掃描報告、明確選擇
worktree／staged／本機 history 掃描，以及設定目前 checkout 或篩選後的 repo。
worktree 子項使用精確 checkout；報告不會改讀其他 checkout，也不會自動重掃。
掃描沿用目前政策與 20 分鐘上限，不 fetch refs 或擷取原始值。操作暫停 dashboard
並進入共用 CLI 流程，按 Enter 返回；setup 先預覽，再確認套用。

SKILLS → Ctrl+O → remove skills in this scope 進入共用精靈，勾選 skills 與 agents。
Ownership、共享使用者及 finalizer references 仍可阻擋移除，來源 repo 保留。

## 情境動作的可用性

八個 dashboard 頁面的選單、動作快捷鍵與 Help 共用內建動作登記。
不適用於項目的動作會隱藏；適用但缺少整合或等待觀察的動作保留並標示不可用。
選取不可用動作只顯示原因，不執行操作。開啟或搜尋選單不掃描 repo 或連線遠端；
Fleet 保留非同步本機 catalog adapter 與精確的 host／profile 身分驗證。

## Dashboard 版本與更新提示

Dashboard footer 固定顯示目前執行版本；已知有較新的穩定版本時，另顯示版本號與
`dev self upgrade`，更新仍由使用者明確執行。先讀取現有 24 小時 release 快取，首個畫面
完成後才背景檢查。`[update] check = false` 或 `DEV_NO_UPDATE_CHECK=1` 會關閉
檢查與新版提示，但保留目前版本。舊觀測標示 cached，檢查失敗不打斷其他操作。
開發版／dirty 版本字串會保留；無法比較的版本不會被宣稱為最新版。適用於裸 `dev`
與 `dev tui`。

## REMOTE 統計與排序

Repository 列顯示 GitHub／GitLab stars、forks、open issues 與 open PR／MR。
Issues 不包含 pull requests；`PRS` 欄包含開啟中的 draft PR 與 GitLab MR。
先顯示 inventory，再以每批最多 25 筆的背景 GraphQL 請求補上統計。進入 REMOTE
時，fresh inventory 可直接沿用，缺少或過期的統計另外補查；`r` 同時更新兩者。
遭限流時停止該 provider 的統計請求，待之後刷新再試。排序與 `/` 篩選只使用
已載入資料，不聯絡 provider。

點欄位標題循環升序、降序與預設排序；**Ctrl+O → sort columns** 也能選擇窄螢幕
隱藏的欄位。數值按數字排序，未知值在兩個方向都置底，保留既有預設排序與目前
選取的資源。詳細資訊顯示統計與觀測時間：`0` 是實際量到零，`?` 是未知／失敗，
`—` 是未提供，`~` 是保留的過期數值。統計失敗不會使成功刷新的 inventory 失效。
本版未提供 Azure repository 統計。

GitHub Gist 增加 stars、forks、comments；GitLab snippet 保留既有 metadata，
本版不查詢其 comment connections。Snippet 也可按檔案數排序；`+` 表示檔案清單
不完整，不會當成精確總數排序。Repository 統計使用既有私有快取與
`forge.cache_ttl`；snippet 統計只保留在 dashboard session。兩種模式各自保留排序。

## Wizard 缺少 skill installer 時

選取 skill 後，wizard 立即以路徑與檔案 metadata 檢查可信的全域 `skills`
執行檔。若不可用，說明原因並要求明確選擇 `skip` 或 `cancel`；檢查不會自動安裝
依賴或執行 `npx`。略過只移除該 skill 與附帶 setup；語言 components、Python
gitignore、其他選項和獨立 hooks 都保留。自訂 preset 預選 skills 與額外 skills
browser 也使用此流程。最終 preflight 仍重新檢查；非互動請求直接報錯，不默默
略過明確選取的項目。

`repo new` 與 `repo setup` 會區分真正的 validation／provider 錯誤和取消，以非零
狀態回傳原始錯誤。本地 repository 的 `stage` 搭配 `open` 是合法選項；缺少
installer 時可拒絕或明確略過 optional skill，保留其餘建立設定。

## 讓 Try 畢業

TRY → Ctrl+O → graduate 開啟與 `dev tries graduate` 相同的 wizard：選擇
名稱／category，以及本機（預設）、加入 URL 或建立 remote，審閱後確認。
既有 remotes 保留。取消不套用 graduation 或 publication；遠端失敗時分別
回報保留的本機成功結果與錯誤，不自動重試或回滾。Flags、預設值與記住的名稱
見 [Try 畢業](try-graduation.zh-TW.md)。

## 將已畢業的 repository 退回 Try

在 REPOS → Ctrl+O → demote，可把曾 graduate 的 Try 退回實驗區。
此 action 先顯示與 `dev tries demote` 相同的受保護搬移計畫，確認來源與目的地
後才套用。沒有 graduation history 的一般 repository 不適用。

```bash
dev tries demote <repo-or-path-or-catalog-id> --dry-run
dev tries demote <repo-or-path-or-catalog-id>
dev tries demote <catalog-id> --to ~/src/tries/2026-09-24-parser
```

預設回到記錄中的原 Try 路徑。若目的地被占用或已不在目前 `tries_root` 內，
必須用 `--to` 明確指定安全位置。Demote 保留目前所有 bytes，包括 dirty／
untracked／ignored 檔案、Git history／remotes、catalog ID、tags、notes 與
畢業紀錄；Try 變為 active、present。不撤銷 commit 或 publication，也不建立
symlink。Task、runtime／agent、artifact claims，帶有 linked worktrees 的
canonical repository，不完整觀察或過期計畫，都會阻擋搬移。原有同檔案系統、
identity、rollback 與 reconciliation 保護仍適用。見
[命令遷移與 Try 轉換](../reference/cli-v0.3.zh-TW.md)。
