package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"strings"
)

const mouseWheelRows = 3

// mouseFrameFits fails closed when Bubble Tea would drop top lines from an
// over-height frame. Screen-relative mouse coordinates cannot safely target
// logical header/list rows once that clipping occurs.
func (m Model) mouseFrameFits() bool {
	if m.height <= 0 {
		return false
	}
	if m.sharedPopup() {
		r := m.popupBounds()
		return r.width >= 8 && r.height >= 6 && r.x >= 0 && r.y >= 0 && r.x+r.width <= m.width && r.y+r.height <= m.height
	}

	total := 2 + lineCount(m.renderCurrentList()) + 1 + lineCount(m.renderDetail()) + 1 + lineCount(m.renderFooter())
	return total <= m.height
}

func (m Model) updateMouse(message tea.MouseMsg) (tea.Model, tea.Cmd) {
	event := tea.MouseEvent(message)
	if event.Shift || event.Alt || event.Ctrl {
		return m, nil
	}
	verticalWheel := event.Button == tea.MouseButtonWheelUp || event.Button == tea.MouseButtonWheelDown
	if m.sharedPopup() {
		if !m.mouseFrameFits() {
			return m, nil
		}
		return m.updatePopupMouse(event)
	}
	if m.mode == modeStats && verticalWheel {
		delta := mouseWheelRows
		if event.Button == tea.MouseButtonWheelUp {
			delta = -delta
		}
		m.statsScroll = max(0, m.statsScroll+delta)
		return m, nil
	}
	if m.noteMode() || m.overlay.kind != overlayNone || m.mode != modeList {
		return m, nil
	}
	rowPress := event.Action == tea.MouseActionPress &&
		(event.Button == tea.MouseButtonLeft || event.Button == tea.MouseButtonRight)
	if (!verticalWheel && !rowPress) || !m.mouseFrameFits() {
		return m, nil
	}

	if verticalWheel {
		if !m.mouseOverList(event.X, event.Y) {
			return m, nil
		}
		m.stopStartupFocus()
		delta := mouseWheelRows
		if event.Button == tea.MouseButtonWheelUp {
			delta = -delta
		}
		m.setAt(m.at() + delta)
		return m, nil
	}
	if event.Action != tea.MouseActionPress {
		return m, nil
	}
	if event.Button == tea.MouseButtonLeft && !m.remoteClone.active() && m.footerHelpAt(event.X, event.Y) {
		m.stopStartupFocus()
		return m.openHelpOverlay(), nil
	}

	if event.Button == tea.MouseButtonLeft && event.Y == 0 {
		for _, hit := range m.buildHeaderLayout().tabs {
			if event.X < hit.from || event.X >= hit.to {
				continue
			}
			if m.view == hit.view {
				return m, nil
			}
			m.view = hit.view
			return m.afterViewSwitch()
		}
		return m, nil
	}
	if event.Button == tea.MouseButtonLeft {
		for _, button := range m.discoveryBanner().buttons {
			if event.Y == 2+button.line && event.X >= button.from && event.X < button.to {
				return m.runListAction(button.action)
			}
		}
		h := m.tableHeader()
		if event.Y == 2+h.line {
			for _, column := range h.columns {
				if event.X >= column.from && event.X < column.to {
					return m.cycleTableSort(column.key)
				}
			}
			return m, nil
		}
	}

	row, ok := m.mouseRow(event.X, event.Y)
	if !ok {
		return m, nil
	}
	m.stopStartupFocus()
	switch event.Button {
	case tea.MouseButtonLeft:
		selected := row == m.at()
		m.setAt(row)
		if selected && !m.remoteClone.active() {
			return m.openActionMenuCommand()
		}
	case tea.MouseButtonRight:
		m.setAt(row)
		if !m.remoteClone.active() {
			return m.openActionMenuCommand()
		}
	}
	return m, nil
}

func (m Model) mouseRow(x, y int) (int, bool) {
	if x < 0 || x >= m.width {
		return 0, false
	}
	count := m.count()
	from, to := m.window(count)
	first := 2 + m.listPreambleLines()
	if y < first || y >= first+(to-from) {
		return 0, false
	}
	return from + y - first, true
}

func (m Model) mouseOverList(x, y int) bool {
	if x < 0 || x >= m.width || m.count() == 0 {
		return false
	}
	from, to := m.window(m.count())
	first := 2 + m.listPreambleLines()
	return y >= 2 && y < first+(to-from)
}

func (m Model) updateActionMenuMouse(event tea.MouseEvent) (tea.Model, tea.Cmd) {
	width, height := m.popupContentSize()
	if event.X < 0 || event.X >= width || event.Y < 0 || event.Y >= height-1 {
		return m, nil
	}
	if m.overlay.kind == overlaySubmodules {
		switch event.Button {
		case tea.MouseButtonWheelUp:
			m.scrollActionBody(-mouseWheelRows)
		case tea.MouseButtonWheelDown:
			m.scrollActionBody(mouseWheelRows)
		}
		return m, nil
	}
	if event.Button == tea.MouseButtonWheelUp || event.Button == tea.MouseButtonWheelDown {
		if m.overlay.body != "" && event.Y < m.buildActionMenuLayout().firstOptionY {
			delta := mouseWheelRows
			if event.Button == tea.MouseButtonWheelUp {
				delta = -delta
			}
			m.scrollActionBody(delta)
			return m, nil
		}
		if m.overlay.optionCount == 0 {
			return m, nil
		}
		delta := 1
		if event.Button == tea.MouseButtonWheelUp {
			delta = -1
		}
		m.moveActionMenu(delta)
		return m, nil
	}
	if event.Action != tea.MouseActionPress || event.Button != tea.MouseButtonLeft {
		return m, nil
	}
	if event.Y == m.buildActionMenuLayout().searchY {
		return m.focusActionSearch()
	}
	index, ok := m.actionMenuOptionAt(event.X, event.Y)
	if !ok {
		return m, nil
	}
	m.overlay.optionIndex = index
	return m.runOverlayAction()
}

func (m Model) footerHelpAt(x, y int) bool {
	lines := strings.Split(m.renderDashboard(), "\n")
	if len(lines) == 0 || y != len(lines)-1 {
		return false
	}
	line := ansi.Strip(lines[len(lines)-1])
	i := strings.Index(line, "? help")
	if i < 0 {
		return false
	}
	from := lipgloss.Width(line[:i])
	return x >= from && x < from+6
}
