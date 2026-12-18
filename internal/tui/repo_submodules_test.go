package tui

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/daviddwlee84/dev-cli/internal/gitx"
	"github.com/daviddwlee84/dev-cli/internal/inventory"
	"github.com/daviddwlee84/dev-cli/internal/repo"
	"github.com/daviddwlee84/dev-cli/internal/runtime"
)

func submoduleModel(count, selected int) Model {
	r := RepoRow{Repo: repo.Repo{Name: "hub", Path: "/hub", HasGit: true}, Worktrees: 1}
	r.Context.Checkouts = []inventory.RepoCheckout{
		{Worktree: gitx.Worktree{Path: "/hub", Main: true}, Exists: true},
		{Worktree: gitx.Worktree{Path: "/linked"}, Exists: true},
	}
	c := &r.Context.Checkouts[selected]
	for i := range count {
		c.Submodules = append(c.Submodules, gitx.SubmoduleNode{Path: fmt.Sprintf("nested/component-%03d", i), State: "uninitialized"})
	}
	if count > 1 {
		c.Submodules[0] = gitx.SubmoduleNode{Path: "nested/start", State: "unknown", Blockers: []string{"unknown content", "another blocker"}}
		c.Submodules[1] = gitx.SubmoduleNode{Path: strings.Repeat("路徑/", 36), State: "available", Initialized: true}
		c.SubmoduleErr = errors.New("partial graph")
	}
	for i := range 12 {
		c.Sessions = append(c.Sessions, runtime.Session{Handle: fmt.Sprintf("live-%d", i)})
	}
	rows := []RepoRow{r}
	for i := range 40 {
		name := fmt.Sprintf("hub-extra-%d", i)
		rows = append(rows, RepoRow{Repo: repo.Repo{Name: name, Path: "/" + name, HasGit: true}})
	}
	m := New(Actions{RepoSort: "name"}, nil, rows)
	m.view, m.filter = ViewRepos, "hub"
	m.toggleRepo(r)
	m.setAt(selected)
	return m
}

func TestRepoSubmoduleSummaryFits(t *testing.T) {
	for _, count := range []int{0, 1, 35, 100} {
		for _, selected := range []int{0, 1} {
			m := submoduleModel(count, selected)
			for _, size := range [][2]int{{80, 24}, {120, 40}, {50, 16}} {
				m.width, m.height = size[0], size[1]
				frame := ansi.Strip(m.View())
				if lipgloss.Height(frame) > m.height || lipgloss.Width(frame) > m.width || !m.mouseFrameFits() || !strings.Contains(frame, "Actions") || !strings.HasPrefix(frame, ansi.Strip(m.renderHeader())) || !strings.Contains(frame, "ready") {
					t.Fatalf("count %d, row %d, size %v, dashboard does not fit:\n%s", count, selected, size, frame)
				}
				if strings.Contains(frame, "submodules") != (count > 0) || strings.Contains(frame, "nested/") {
					t.Fatalf("wrong summary for %d, row %d:\n%s", count, selected, frame)
				}
				if count > 1 && !strings.Contains(frame, fmt.Sprintf("incomplete %d · 1 blocked", count)) {
					t.Fatalf("lost partial or blocker count:\n%s", frame)
				}
				if count > 1 && m.width >= 80 && !strings.Contains(frame, fmt.Sprintf("1 unknown · 1 init · %d uninit", count-2)) {
					t.Fatalf("missing state counts:\n%s", frame)
				}
				if row, ok := m.mouseRow(4, 2+m.listPreambleLines()+selected); !ok || row != selected {
					t.Fatalf("selected checkout hit-test got %d, %t", row, ok)
				}
			}
		}
	}
}

func TestRepoSubmodulePopup(t *testing.T) {
	for _, selected := range []int{0, 1} {
		m := submoduleModel(100, selected)
		m.width, m.height = 80, 24
		key := func(k tea.KeyType) {
			t.Helper()
			next, cmd := m.Update(tea.KeyMsg{Type: k})
			if cmd != nil {
				t.Fatalf("unexpected command for %v", k)
			}
			m = next.(Model)
		}
		key(tea.KeyCtrlO)
		m = selectMenuAction(t, m, listActionRepoSubmodules)
		key(tea.KeyEnter)
		out := m.View()
		if m.overlay.kind != overlaySubmodules || !strings.Contains(out, "Incomplete scan: partial graph") || !strings.Contains(out, "unknown content; another blocker") {
			t.Fatalf("missing submodule details:\n%s", out)
		}
		key(tea.KeyDown)
		m, _ = applyMouse(m, popupMouse(m, 3, 3, tea.MouseButtonWheelDown, tea.MouseActionPress))
		if m.overlay.scroll != 1+mouseWheelRows {
			t.Fatalf("scroll = %d", m.overlay.scroll)
		}
		key(tea.KeyPgDown)
		key(tea.KeyPgUp)
		if m.overlay.scroll != 1+mouseWheelRows {
			t.Fatal("page roundtrip failed")
		}
		for range 10 {
			key(tea.KeyPgDown)
		}
		next, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
		m = next.(Model)
		if out = m.View(); !strings.Contains(out, "nested/component-099") || lipgloss.Height(out) > m.height || lipgloss.Width(out) > m.width {
			t.Fatalf("cannot reach last item after resize:\n%s", out)
		}
		key(tea.KeyEsc)
		if m.at() != selected || m.overlay.kind != overlayNone || m.filter != "hub" {
			t.Fatal("Esc lost the dashboard selection or filter")
		}
	}
}

func TestRepoSubmoduleErrorOnly(t *testing.T) {
	m := submoduleModel(0, 1)
	m.repos[0].Context.Checkouts[1].SubmoduleErr = errors.New("could not inspect child")
	if !strings.Contains(ansi.Strip(m.View()), "submodules incomplete") {
		t.Fatal("a failed scan with no observed nodes looked empty")
	}
	m = selectMenuAction(t, m.openActionMenu(), listActionRepoSubmodules)
	next, _ := m.runOverlayAction()
	if !strings.Contains(next.View(), "could not inspect child") {
		t.Fatal("missing scan error in popup")
	}
}
