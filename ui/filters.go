package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// FilterState represents the state of filters
type FilterState struct {
	Method     string
	StatusCode string
	Path       string
	Host       string
	SearchTerm string
	FromTime   time.Time
	ToTime     time.Time
	Active     bool
}

// FilterModel represents the filter UI
type FilterModel struct {
	state       FilterState
	inputs      []textinput.Model
	activeInput int
	width       int
	height      int
	visible     bool
}

// NewFilterModel creates a new filter model
func NewFilterModel() FilterModel {
	var inputs []textinput.Model

	// Method filter
	methodInput := textinput.New()
	methodInput.Placeholder = "Method (GET, POST, ...)"
	methodInput.Width = 20
	inputs = append(inputs, methodInput)

	// Status code filter
	statusInput := textinput.New()
	statusInput.Placeholder = "Status code (200, 404, ...)"
	statusInput.Width = 20
	inputs = append(inputs, statusInput)

	// Path filter
	pathInput := textinput.New()
	pathInput.Placeholder = "Path filter (/api, ...)"
	pathInput.Width = 30
	inputs = append(inputs, pathInput)

	// Host filter
	hostInput := textinput.New()
	hostInput.Placeholder = "Host filter (example.com, ...)"
	hostInput.Width = 30
	inputs = append(inputs, hostInput)

	// Search term
	searchInput := textinput.New()
	searchInput.Placeholder = "Search in headers & body"
	searchInput.Width = 40
	inputs = append(inputs, searchInput)

	// Focus first input
	inputs[0].Focus()

	return FilterModel{
		inputs:      inputs,
		activeInput: 0,
		state:       FilterState{},
		visible:     false,
	}
}

// Update handles filter model updates
func (m FilterModel) Update(msg tea.Msg) (FilterModel, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			m.visible = false
			return m, nil

		case "tab", "shift+tab":
			// Cycle through inputs
			if msg.String() == "tab" {
				m.activeInput = (m.activeInput + 1) % len(m.inputs)
			} else {
				m.activeInput = (m.activeInput - 1 + len(m.inputs)) % len(m.inputs)
			}

			// Focus active input
			for i := range m.inputs {
				if i == m.activeInput {
					m.inputs[i].Focus()
				} else {
					m.inputs[i].Blur()
				}
			}

			return m, nil

		case "enter":
			// Apply filters
			m.state.Method = strings.TrimSpace(m.inputs[0].Value())
			m.state.StatusCode = strings.TrimSpace(m.inputs[1].Value())
			m.state.Path = strings.TrimSpace(m.inputs[2].Value())
			m.state.Host = strings.TrimSpace(m.inputs[3].Value())
			m.state.SearchTerm = strings.TrimSpace(m.inputs[4].Value())
			m.state.Active = true
			m.visible = false
			return m, nil
		}
	}

	// Handle input updates
	for i := range m.inputs {
		newInput, cmd := m.inputs[i].Update(msg)
		m.inputs[i] = newInput
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

// View renders the filter UI
func (m FilterModel) View() string {
	if !m.visible {
		return ""
	}

	filterStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FF75B7")).
		Padding(1, 2).
		Width(m.width - 4)

	var sb strings.Builder
	sb.WriteString(titleStyle.Render("Filter Requests") + "\n\n")

	for i, input := range m.inputs {
		sb.WriteString(input.View() + "\n")
		if i < len(m.inputs)-1 {
			sb.WriteString("\n")
		}
	}

	sb.WriteString("\n" + subtitleStyle.Render("Press ENTER to apply, ESC to cancel"))

	return filterStyle.Render(sb.String())
}

// ApplyFilters filters request items based on the current filter state
func (m FilterModel) ApplyFilters(items []RequestItem) []RequestItem {
	if !m.state.Active {
		return items
	}

	var filtered []RequestItem

	for _, item := range items {
		// Method filter
		if m.state.Method != "" && !strings.EqualFold(item.Method, m.state.Method) {
			continue
		}

		// Status code filter
		if m.state.StatusCode != "" {
			statusStr := fmt.Sprintf("%d", item.Status)
			if !strings.Contains(statusStr, m.state.StatusCode) {
				continue
			}
		}

		// Path filter
		if m.state.Path != "" && !strings.Contains(item.URL, m.state.Path) {
			continue
		}

		// Host filter
		if m.state.Host != "" && !strings.Contains(item.URL, m.state.Host) {
			continue
		}

		// Add item to filtered results
		filtered = append(filtered, item)
	}

	return filtered
}

// SetSize sets the size of the filter UI
func (m *FilterModel) SetSize(width, height int) {
	m.width = width
	m.height = height

	// Adjust input widths
	maxWidth := width - 10
	for i := range m.inputs {
		newWidth := maxWidth
		if i <= 1 { // Method and status inputs are narrower
			newWidth = maxWidth / 2
		}
		m.inputs[i].Width = newWidth
	}
}

// ToggleVisibility toggles the visibility of the filter UI
func (m *FilterModel) ToggleVisibility() {
	m.visible = !m.visible
}

// ResetFilters resets all filters
func (m *FilterModel) ResetFilters() {
	for i := range m.inputs {
		m.inputs[i].SetValue("")
	}
	m.state.Active = false
}

// GetFilter returns the current filter state
func (m *FilterModel) GetFilter() string {
	if !m.state.Active {
		return ""
	}
	return m.state.SearchTerm
}