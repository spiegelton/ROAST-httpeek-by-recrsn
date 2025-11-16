package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
)

// WebSocketMessage represents a WebSocket message
type WebSocketMessage struct {
	Time      time.Time
	IsClient  bool
	Message   []byte
	RequestID string
}

// WebSocketViewer displays WebSocket messages
type WebSocketViewer struct {
	messages           []WebSocketMessage
	viewport           viewport.Model
	width              int
	height             int
	followOutput       bool
	formatter          *Formatter
	filter             string
	showBinary         bool
	connectionInfo     WebSocketConnectionInfo
	showConnectionInfo bool
	requestStore       RequestStoreService
}

// NewWebSocketViewer creates a new WebSocket viewer
func NewWebSocketViewer(requestStore RequestStoreService) *WebSocketViewer {
	v := viewport.New(0, 0)
	
	return &WebSocketViewer{
		messages:           make([]WebSocketMessage, 0),
		viewport:           v,
		followOutput:       true,
		formatter:          NewFormatter(),
		showBinary:         true,
		showConnectionInfo: true,
		requestStore:       requestStore,
	}
}

// SetMessages sets the messages to display
func (w *WebSocketViewer) SetMessages(messages []WebSocketMessage) {
	w.messages = messages
	w.RenderMessages()
}

// AddMessage adds a single message
func (w *WebSocketViewer) AddMessage(msg WebSocketMessage) {
	w.messages = append(w.messages, msg)
	w.RenderMessages()
}

// SetSize sets the size of the viewer
func (w *WebSocketViewer) SetSize(width, height int) {
	w.width = width
	w.height = height
	w.viewport.Width = width
	w.viewport.Height = height
	w.RenderMessages()
}

// RenderMessages renders the WebSocket messages
func (w *WebSocketViewer) RenderMessages() {
	var sb strings.Builder
	
	// Show connection info at the top if enabled
	if w.showConnectionInfo {
		info := FormatConnectionInfo(w.connectionInfo)
		sb.WriteString(info)
		sb.WriteString("\n" + strings.Repeat("─", w.width) + "\n\n")
	}
	
	messageCount := 0
	
	for i, msg := range w.messages {
		// Apply filter if set
		if w.filter != "" && !strings.Contains(string(msg.Message), w.filter) {
			continue
		}
		
		// Skip binary messages if disabled
		if !w.showBinary && !isTextMessage(msg.Message) {
			continue
		}
		
		// Format message based on direction
		directionChanged := i == 0 || (msg.IsClient != w.messages[i-1].IsClient)
		
		if directionChanged {
			if i > 0 {
				sb.WriteString("\n")
			}
			
			direction := "↑ Client to Server"
			style := wsClientStyle
			if !msg.IsClient {
				direction = "↓ Server to Client"
				style = wsServerStyle
			}
			
			sb.WriteString(style.Render(direction) + "\n")
			sb.WriteString(strings.Repeat("─", w.width) + "\n")
		}
		
		// Format timestamp
		timestamp := msg.Time.Format("15:04:05.000")
		
		// Format message
		formattedMsg := w.formatter.FormatWebSocketMessage(msg.Message)
		
		// Combine timestamp and message
		sb.WriteString(fmt.Sprintf("[%s] ", timestamp))
		
		// Show a preview for long messages
		if strings.Count(formattedMsg, "\n") > 5 {
			lines := strings.Split(formattedMsg, "\n")
			preview := strings.Join(lines[:5], "\n")
			sb.WriteString(preview + "\n")
			sb.WriteString(headerStyle.Render(fmt.Sprintf("... (%d more lines) ...", len(lines)-5)) + "\n")
		} else {
			sb.WriteString(formattedMsg + "\n")
		}
		
		messageCount++
	}
	
	if messageCount == 0 && !w.showConnectionInfo {
		if w.filter != "" {
			sb.WriteString(fmt.Sprintf("No messages matching filter: %s", w.filter))
		} else {
			sb.WriteString("No WebSocket messages yet")
		}
	}
	
	w.viewport.SetContent(sb.String())
	
	// Auto-scroll to bottom when following output
	if w.followOutput {
		w.viewport.GotoBottom()
	}
}

// Update handles UI events
func (w *WebSocketViewer) Update(msg tea.Msg) (tea.Cmd, bool) {
	var cmds []tea.Cmd
	
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "f":
			// Toggle follow mode
			w.followOutput = !w.followOutput
			if w.followOutput {
				w.viewport.GotoBottom()
			}
			return nil, true
			
		case "b":
			// Toggle binary messages
			w.showBinary = !w.showBinary
			w.RenderMessages()
			return nil, true
			
		case "home":
			// Go to start
			w.viewport.GotoTop()
			return nil, true
			
		case "end":
			// Go to end
			w.viewport.GotoBottom()
			return nil, true
			
		case "ctrl+f":
			// TODO: Implement search
			return nil, true
		}
	}
	
	// Update viewport
	var cmd tea.Cmd
	w.viewport, cmd = w.viewport.Update(msg)
	cmds = append(cmds, cmd)
	
	return tea.Batch(cmds...), false
}

// View renders the WebSocket viewer
func (w *WebSocketViewer) View() string {
	return w.viewport.View()
}

// SetFilter sets a filter for messages
func (w *WebSocketViewer) SetFilter(filter string) {
	w.filter = filter
	w.RenderMessages()
}

// ClearFilter clears the message filter
func (w *WebSocketViewer) ClearFilter() {
	w.filter = ""
	w.RenderMessages()
}

// SetConnectionInfo sets the connection info for the current request
func (w *WebSocketViewer) SetConnectionInfo(requestID string) {
	// Get the actual WebSocket connection info from the store
	capturedReq, ok := w.requestStore.GetRequest(requestID)
	if !ok || capturedReq == nil || !capturedReq.IsWebSocket {
		// If not found or not a WebSocket, show minimal info
		w.connectionInfo = WebSocketConnectionInfo{
			RequestID: requestID,
			Protocol:  "unknown",
		}
	} else {
		// Extract connection info from the captured request
		var lastMessageTime time.Time
		if !capturedReq.WebSocketInfo.LastMessageAt.IsZero() {
			lastMessageTime = capturedReq.WebSocketInfo.LastMessageAt
		}
		
		totalMessages := capturedReq.WebSocketInfo.ClientMessages + capturedReq.WebSocketInfo.ServerMessages
		
		w.connectionInfo = WebSocketConnectionInfo{
			RequestID:    requestID,
			Protocol:     capturedReq.WebSocketInfo.Protocol,
			URL:          capturedReq.Request.URL.String(),
			ConnectedAt:  capturedReq.RequestTime,
			MessageCount: totalMessages,
			LastMessage:  lastMessageTime,
		}
	}
	
	w.showConnectionInfo = true
	w.RenderMessages()
}

// ResetToTop resets the viewport to show the top (connection headers first)
func (w *WebSocketViewer) ResetToTop() {
	w.viewport.GotoTop()
	w.followOutput = false
}

// WebSocketConnectionInfo represents info about a WebSocket connection
type WebSocketConnectionInfo struct {
	RequestID    string
	Protocol     string
	URL          string
	ConnectedAt  time.Time
	MessageCount int
	LastMessage  time.Time
}

// FormatConnectionInfo formats WebSocket connection info
func FormatConnectionInfo(info WebSocketConnectionInfo) string {
	var sb strings.Builder
	
	sb.WriteString(titleStyle.Render("WebSocket Connection"))
	sb.WriteString("\n\n")
	
	sb.WriteString(headerStyle.Render("URL: "))
	sb.WriteString(info.URL)
	sb.WriteString("\n")
	
	if info.Protocol != "" {
		sb.WriteString(headerStyle.Render("Protocol: "))
		sb.WriteString(info.Protocol)
		sb.WriteString("\n")
	}
	
	sb.WriteString(headerStyle.Render("Connected At: "))
	sb.WriteString(info.ConnectedAt.Format("2006-01-02 15:04:05"))
	sb.WriteString("\n")
	
	sb.WriteString(headerStyle.Render("Message Count: "))
	sb.WriteString(fmt.Sprintf("%d", info.MessageCount))
	sb.WriteString("\n")
	
	if !info.LastMessage.IsZero() {
		sb.WriteString(headerStyle.Render("Last Message: "))
		sb.WriteString(info.LastMessage.Format("15:04:05"))
		sb.WriteString(" (")
		sb.WriteString(formatDuration(time.Since(info.LastMessage)))
		sb.WriteString(" ago)")
		sb.WriteString("\n")
	}
	
	return sb.String()
}

// isTextMessage checks if a WebSocket message is text
func isTextMessage(data []byte) bool {
	// Use the isTextContent function from app.go
	return isTextContent(data)
}