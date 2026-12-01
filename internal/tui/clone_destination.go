package tui

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// The REMOTE clone destination is a project_root-relative Category/.../Name
// string. The TUI only performs advisory validation; the CLI callback remains
// the authority that joins and checks the final filesystem path.

func (m Model) defaultCloneDestination(row RemoteRow) string {
	if m.lastCloneCategory == "" {
		return row.Repo.Name
	}
	return m.lastCloneCategory + "/" + row.Repo.Name
}

// normalizeCloneDestination returns the slash-separated relative destination
// or explains why the typed value cannot name a child of project_root.
func normalizeCloneDestination(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", fmt.Errorf("clone destination is empty")
	}
	if filepath.IsAbs(value) || strings.HasPrefix(value, "/") || strings.HasPrefix(value, "\\") || strings.HasPrefix(value, "~") || filepath.VolumeName(value) != "" {
		return "", fmt.Errorf("clone destination %q must be relative to project_root", value)
	}
	var parts []string
	for _, part := range strings.FieldsFunc(value, func(r rune) bool { return r == '/' || r == '\\' }) {
		part = strings.TrimSpace(part)
		if part == "." || part == ".." {
			return "", fmt.Errorf("clone destination %q must not contain . or .. components", value)
		}
		if part != "" {
			parts = append(parts, part)
		}
	}
	if len(parts) == 0 {
		return "", fmt.Errorf("clone destination is empty")
	}
	return strings.Join(parts, "/"), nil
}

// splitCloneDestination separates the category prefix from the final
// repository directory name.
func splitCloneDestination(value string) (category, name string) {
	value = strings.ReplaceAll(strings.TrimSpace(value), "\\", "/")
	if i := strings.LastIndexByte(value, '/'); i >= 0 {
		return strings.Trim(value[:i], "/"), value[i+1:]
	}
	return "", value
}

// cloneCategories lists the distinct categories already present among local
// repositories; the empty category (project_root itself) is always first.
func (m Model) cloneCategories() []string {
	seen := map[string]bool{"": true}
	categories := []string{}
	for _, row := range m.repos {
		category := row.Repo.Category
		if !seen[category] {
			seen[category] = true
			categories = append(categories, category)
		}
	}
	slices.SortFunc(categories, func(a, b string) int {
		if c := strings.Compare(strings.ToLower(a), strings.ToLower(b)); c != 0 {
			return c
		}
		return strings.Compare(a, b)
	})
	return append([]string{""}, categories...)
}

// cycleCloneCategory replaces the category of value with the next known one.
func (m Model) cycleCloneCategory(value string, delta int) string {
	category, name := splitCloneDestination(value)
	categories := m.cloneCategories()
	index := -1
	for i, candidate := range categories {
		if strings.EqualFold(candidate, category) {
			index = i
			break
		}
	}
	if index < 0 {
		index = 0
		if delta < 0 {
			index = 1
		}
	}
	index = ((index+delta)%len(categories) + len(categories)) % len(categories)
	if categories[index] == "" {
		return name
	}
	return categories[index] + "/" + name
}

func (m Model) editCloneDestination() (tea.Model, tea.Cmd) {
	m.err = nil
	return m.prompt(modeEditCloneDest, m.remoteCloneDest, "Category/name relative to project_root")
}

func (m Model) updateCloneDestination(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode, m.err = modeConfirmClone, nil
		m.input.Blur()
		return m, nil
	case "enter":
		destination, err := normalizeCloneDestination(m.input.Value())
		if err != nil {
			m.err = err
			return m, nil
		}
		m.remoteCloneDest, m.err = destination, nil
		m.mode = modeConfirmClone
		m.input.Blur()
		return m, nil
	case "tab", "shift+tab":
		delta := 1
		if msg.String() == "shift+tab" {
			delta = -1
		}
		m.input.SetValue(m.cycleCloneCategory(m.input.Value(), delta))
		m.input.CursorEnd()
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}
