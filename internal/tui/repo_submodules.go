package tui

import (
	"fmt"
	"strings"

	"github.com/daviddwlee84/dev-cli/internal/inventory"
)

func (i repoItem) submoduleCheckout() (inventory.RepoCheckout, bool) {
	checkout, ok := i.checkout()
	if !i.child() {
		checkout, ok = i.Repo.Context.Main()
	}
	return checkout, ok && (len(checkout.Submodules) > 0 || checkout.SubmoduleErr != nil)
}

func submoduleSummary(checkout inventory.RepoCheckout) string {
	if len(checkout.Submodules) == 0 && checkout.SubmoduleErr == nil {
		return ""
	}
	var initialized, uninitialized, unknown, blocked int
	for _, n := range checkout.Submodules {
		switch n.State {
		case "available":
			initialized++
		case "uninitialized":
			uninitialized++
		default:
			unknown++
		}
		if len(n.Blockers) > 0 {
			blocked++
		}
	}
	label := "submodules"
	if checkout.SubmoduleErr != nil {
		label = styleErr.Render("submodules incomplete")
	}
	return fmt.Sprintf("  %s %d · %d blocked · %d unknown · %d init · %d uninit · Ctrl+O", label, len(checkout.Submodules), blocked, unknown, initialized, uninitialized)
}

// Reserve the table, up to three selectable rows, and its overflow indicator
// before allocating detail. Keep the same line order when space is tight.
func (m Model) repoDetail(lines []string, checkout inventory.RepoCheckout, priority ...int) string {
	rows := m.count()
	budget := m.height - 4 - m.listPreambleLines() - lineCount(m.renderFooter()) - min(3, rows)
	if rows > 3 {
		budget--
	}
	if summary := submoduleSummary(checkout); summary != "" {
		priority = append([]int{len(lines)}, priority...)
		lines = append(lines, summary)
	}
	if budget <= 0 {
		return ""
	}
	if budget < len(lines) {
		keep := make([]bool, len(lines))
		for _, index := range priority {
			if index < len(lines) && !keep[index] && budget > 0 {
				keep[index] = true
				budget--
			}
		}
		out := lines[:0]
		for i, line := range lines {
			if keep[i] {
				out = append(out, line)
			} else if budget > 0 {
				out = append(out, line)
				budget--
			}
		}
		lines = out
	}
	for i, line := range lines {
		lines[i] = strings.ReplaceAll(line, "\n", " ")
	}
	return strings.Join(lines, "\n") + "\n"
}

func (m Model) openSubmodules() Model {
	item, ok := m.currentRepoItem()
	if !ok {
		return m
	}
	checkout, ok := item.submoduleCheckout()
	if !ok {
		return m
	}
	lines := []string{snippetDisplayText(contract(checkout.Worktree.Path))}
	if err := checkout.SubmoduleErr; err != nil {
		lines = append(lines, "Incomplete scan: "+snippetDisplayText(err.Error()))
	}
	for _, n := range checkout.Submodules {
		line := n.Path + " · " + n.State
		if len(n.Blockers) > 0 {
			line += " · " + strings.Join(n.Blockers, "; ")
		}
		lines = append(lines, snippetDisplayText(line))
	}
	m.overlay = overlayState{kind: overlaySubmodules, title: fmt.Sprintf("Submodules (%d)", len(checkout.Submodules)), body: strings.Join(lines, "\n")}
	return m
}

func (m Model) renderSubmodules() string {
	lines, start, end := m.actionBodyWindow()
	footer := fmt.Sprintf("%d–%d/%d · ↑/↓ · PgUp/PgDn · Esc close", start+1, end, len(lines))
	return m.renderPopup(m.overlay.title, strings.Join(lines[start:end], "\n")+"\n"+footer, start, len(lines), end-start, 0)
}
