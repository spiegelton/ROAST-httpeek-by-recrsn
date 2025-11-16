package ui

import (
	"fmt"
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/recrsn/httpeek/proxy"
	"sync"
)

// Model represents the UI state
type Model struct {
	width         int
	height        int
	requestList   *RequestListViewer
	httpViewer    *HTTPViewer
	wsViewer      *WebSocketViewer
	mu            sync.RWMutex
	help          help.Model
	keys          KeyMap
	Logger        *UILogger
	filterModel   FilterModel
	formatter     *Formatter
	listenAddr    string
	targetHost    string
	showWebsocket bool // Whether to show websocket exchange instead of HTTP details
	requestStore  RequestStoreService
}

// NewApp creates a new UI application
func NewApp(requestStore RequestStoreService) *Model {
	m := &Model{
		help:          help.New(),
		keys:          keys,
		filterModel:   NewFilterModel(),
		formatter:     NewFormatter(),
		showWebsocket: false,
		requestStore:  requestStore,
	}

	m.Logger = &UILogger{app: m}

	// Now that we have the request store, initialize the UI components
	m.requestList = NewRequestListViewer(requestStore)
	m.httpViewer = NewHTTPViewer(m)
	m.wsViewer = NewWebSocketViewer(requestStore)

	// Set the selection handler for the request list
	m.requestList.SetOnSelect(func(id string) {
		m.handleRequestSelection(id)
	})

	return m
}

// Run starts the UI application
func (m *Model) Run() error {
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}

// Init initializes the model
func (m *Model) Init() tea.Cmd {
	return nil
}

// Update handles UI events
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	// Handle filter model first if it's visible
	if m.filterModel.visible {
		newFilterModel, cmd := m.filterModel.Update(msg)
		m.filterModel = newFilterModel

		if cmd != nil {
			cmds = append(cmds, cmd)
		}

		// If filter is no longer visible, update the list with filtered items
		if !m.filterModel.visible && m.filterModel.state.Active {
			m.applyFilters()
		}

		return m, tea.Batch(cmds...)
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		// Adjust heights
		headerHeight := 3 // Title + Gap
		footerHeight := 1 // Help
		contentHeight := m.height - headerHeight - footerHeight

		// Split the width for the list and details view
		listWidth := m.width / 3
		detailsWidth := m.width - listWidth - 1 // 1 for the divider

		// Set list size (left panel)
		m.requestList.SetSize(listWidth, contentHeight)

		// Set details view sizes (right panel)
		m.httpViewer.SetSize(detailsWidth, contentHeight)
		m.wsViewer.SetSize(detailsWidth, contentHeight)

		// Adjust filter model
		m.filterModel.SetSize(m.width, m.height)

		// Help
		m.help.Width = m.width

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keys.Quit):
			return m, tea.Quit

		case key.Matches(msg, m.keys.Help):
			m.help.ShowAll = !m.help.ShowAll

		case key.Matches(msg, m.keys.ToggleView):
			// Toggle between HTTP details and WebSocket view
			if m.requestList.GetSelectedItem() != nil && m.requestList.IsWebSocketSelected() {
				m.showWebsocket = !m.showWebsocket
				m.handleRequestSelection(m.requestList.GetSelectedItem().ID)
			}

		case key.Matches(msg, m.keys.Filter):
			m.filterModel.ToggleVisibility()

		case key.Matches(msg, m.keys.Clear):
			m.clearRequests()
		}
	}

	// Update request list
	listCmd, _ := m.requestList.Update(msg)
	if listCmd != nil {
		cmds = append(cmds, listCmd)
	}

	// Update either HTTP viewer or websocket viewer depending on current mode
	if m.showWebsocket {
		wsCmd, _ := m.wsViewer.Update(msg)
		if wsCmd != nil {
			cmds = append(cmds, wsCmd)
		}
	} else {
		httpCmd, _ := m.httpViewer.Update(msg)
		if httpCmd != nil {
			cmds = append(cmds, httpCmd)
		}
	}

	return m, tea.Batch(cmds...)
}

// View renders the UI
func (m *Model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	// If filter is visible, show it on top of everything
	if m.filterModel.visible {
		return m.filterModel.View()
	}

	// Render title with proxy info
	titleText := "HTTPeek - HTTP/WebSocket Debugging Proxy"
	if m.listenAddr != "" && m.targetHost != "" {
		titleText = fmt.Sprintf("HTTPeek - Proxy %s → %s", m.listenAddr, m.targetHost)
	}
	title := titleStyle.Render(titleText)

	// Calculate widths for the split view
	listWidth := m.width / 3
	detailsWidth := m.width - listWidth - 1 // 1 for the divider

	// Render request list (left panel)
	requestListView := m.requestList.View()

	// Render details view (right panel)
	var detailsContent string
	if m.showWebsocket {
		detailsContent = m.wsViewer.View()
	} else {
		detailsContent = m.httpViewer.View()
	}

	// Create a vertical line divider
	divider := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#666666")).
		SetString("│").
		Height(m.height - 4). // Adjust for title and help
		String()

	// Combine the panels horizontally with the divider
	mainContent := lipgloss.JoinHorizontal(
		lipgloss.Left,
		lipgloss.NewStyle().Width(listWidth).Render(requestListView),
		divider,
		lipgloss.NewStyle().Width(detailsWidth).Render(detailsContent),
	)

	// Render help
	helpView := m.help.View(m.keys)

	// Combine all elements
	return fmt.Sprintf("%s\n\n%s\n%s", title, mainContent, helpView)
}

// handleRequestSelection handles when a request is selected in the list
func (m *Model) handleRequestSelection(reqID string) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if reqID == "" {
		return
	}

	// Get the selected item to check if it's a WebSocket
	selectedItem := m.requestList.GetSelectedItem()
	if selectedItem == nil {
		return
	}

	// If it's a WebSocket request and showWebsocket is true, update WebSocket view
	if selectedItem.IsWebSocket && m.showWebsocket {
		m.updateWebSocketView(reqID)
	} else {
		// Otherwise update HTTP view (even for WebSocket connections, to show their initial HTTP upgrade)
		m.httpViewer.SetRequest(reqID)
		m.showWebsocket = false
	}
}

// updateWebSocketView updates the WebSocket view
func (m *Model) updateWebSocketView(reqID string) {
	// Set headers first and show connection info
	m.wsViewer.SetConnectionInfo(reqID)

	// Set messages for this request if it's a WebSocket connection
	m.wsViewer.SetFilter("")

	// Reset WebSocket view to top to show headers first
	m.wsViewer.ResetToTop()
}

// applyFilters applies the current filters to the request list
func (m *Model) applyFilters() {
	// Apply filters from the filter model to the request list
	m.requestList.ApplyFilter(m.filterModel.GetFilter())
}

// clearRequests clears all requests from the UI
func (m *Model) clearRequests() {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Clear the request list
	m.requestList.Clear()

	// Clear the request store
	if m.requestStore != nil {
		m.requestStore.ClearRequests()
	}

	// Reset details views
	m.httpViewer.SetRequest("")
	m.wsViewer.SetMessages(nil)
	m.showWebsocket = false
}

// SetProxyInfo sets the proxy address information
func (m *Model) SetProxyInfo(listenAddr, targetHost string) {
	m.listenAddr = listenAddr
	m.targetHost = targetHost
}

// GetCapturedRequest retrieves a captured request by ID
func (m *Model) GetCapturedRequest(id string) (*proxy.CapturedRequest, bool) {
	if id == "" {
		return nil, false
	}

	// Find the captured request from the request store
	return m.requestStore.GetRequest(id)
}