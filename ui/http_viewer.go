package ui

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// HTTPViewer displays HTTP requests and responses
type HTTPViewer struct {
	viewport viewport.Model
	width    int
	height   int
	formatter *Formatter
	requestID string
	appService AppService
}

// NewHTTPViewer creates a new HTTP viewer
func NewHTTPViewer(appService AppService) *HTTPViewer {
	v := viewport.New(0, 0)
	
	return &HTTPViewer{
		viewport:  v,
		formatter: NewFormatter(),
		appService: appService,
	}
}

// SetSize sets the size of the viewer
func (h *HTTPViewer) SetSize(width, height int) {
	h.width = width
	h.height = height
	h.viewport.Width = width
	h.viewport.Height = height
}

// Update handles UI events
func (h *HTTPViewer) Update(msg tea.Msg) (tea.Cmd, bool) {
	var cmd tea.Cmd
	h.viewport, cmd = h.viewport.Update(msg)
	return cmd, false
}

// View renders the HTTP viewer
func (h *HTTPViewer) View() string {
	return h.viewport.View()
}

// SetRequest sets the request to display
func (h *HTTPViewer) SetRequest(reqID string) {
	h.requestID = reqID
	content := h.renderCompleteRequest(reqID)
	h.viewport.SetContent(content)
	h.viewport.GotoTop()
}

// renderCompleteRequest renders a complete view of the request and response
func (h *HTTPViewer) renderCompleteRequest(reqID string) string {
	var sb strings.Builder

	// Request Headers
	sb.WriteString(requestStyle.Render("Request Headers:") + "\n\n")
	sb.WriteString(h.renderHeaders(reqID))

	sb.WriteString("\n\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("#666666")).Render(strings.Repeat("─", h.width)) + "\n\n")

	// Request Body (if any)
	requestBodyContent := h.renderRequestBody(reqID)
	if requestBodyContent != "(No request body)" {
		sb.WriteString(requestStyle.Render("Request Body:") + "\n\n")
		sb.WriteString(requestBodyContent)
		sb.WriteString("\n\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("#666666")).Render(strings.Repeat("─", h.width)) + "\n\n")
	}

	// Response Headers
	sb.WriteString(responseStyle.Render("Response Headers:") + "\n\n")
	sb.WriteString(h.renderResponseHeaders(reqID))

	sb.WriteString("\n\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("#666666")).Render(strings.Repeat("─", h.width)) + "\n\n")

	// Response Body (if any)
	responseBodyContent := h.renderResponseBody(reqID)
	if responseBodyContent != "(No response body)" {
		sb.WriteString(responseStyle.Render("Response Body:") + "\n\n")
		sb.WriteString(responseBodyContent)
	}

	return sb.String()
}

// renderHeaders renders only the request headers
func (h *HTTPViewer) renderHeaders(reqID string) string {
	var sb strings.Builder

	// Get the request from the store
	if reqID == "" {
		return fmt.Sprintf("ID: %s\n[No request data]", reqID)
	}
	
	req := getCapturedRequestFromStore(reqID)
	if req == nil || req.Request == nil {
		return fmt.Sprintf("ID: %s\n[No request data]", reqID)
	}

	// Display request method, path, and protocol
	sb.WriteString(fmt.Sprintf("ID: %s\n", reqID))
	sb.WriteString(fmt.Sprintf("Method: %s\n", req.Request.Method))
	sb.WriteString(fmt.Sprintf("Path: %s\n", req.Request.URL.Path))
	if req.Request.URL.RawQuery != "" {
		sb.WriteString(fmt.Sprintf("Query: %s\n", req.Request.URL.RawQuery))
	}
	sb.WriteString(fmt.Sprintf("Protocol: %s\n", req.Request.Proto))
	sb.WriteString(fmt.Sprintf("Host: %s\n", req.Request.Host))
	
	// Format the headers
	sb.WriteString("\n")
	for key, values := range req.Request.Header {
		if key != "Host" { // Host is already displayed above
			sb.WriteString(fmt.Sprintf("%s: %s\n", key, strings.Join(values, ", ")))
		}
	}

	return sb.String()
}

// renderResponseHeaders renders only the response headers
func (h *HTTPViewer) renderResponseHeaders(reqID string) string {
	var sb strings.Builder

	// Get the request/response from the store
	if reqID == "" {
		return "[No response data]"
	}
	
	req := getCapturedRequestFromStore(reqID)
	if req == nil {
		return "[No response data]"
	}

	// If there was an error, show it
	if req.Error != nil {
		return fmt.Sprintf("Error: %s", req.Error.Error())
	}

	// If there's no response, indicate that
	if req.Response == nil {
		return "[No response data]"
	}

	// Display response status and protocol
	sb.WriteString(fmt.Sprintf("Status: %d %s\n", req.Response.StatusCode, http.StatusText(req.Response.StatusCode)))
	sb.WriteString(fmt.Sprintf("Protocol: %s\n", req.Response.Proto))
	sb.WriteString(fmt.Sprintf("Time: %s\n", formatDuration(req.Duration)))
	
	// Format the headers
	sb.WriteString("\n")
	for key, values := range req.Response.Header {
		sb.WriteString(fmt.Sprintf("%s: %s\n", key, strings.Join(values, ", ")))
	}

	return sb.String()
}

// renderRequestBody renders only the request body
func (h *HTTPViewer) renderRequestBody(reqID string) string {
	// Get the request from the store
	if reqID == "" {
		return "(No request body)"
	}
	
	req := getCapturedRequestFromStore(reqID)
	if req == nil || req.Request == nil {
		return "(No request body)"
	}

	// If there's no body, indicate that
	if len(req.RequestBody) == 0 {
		return "(No request body)"
	}

	// Get content type for formatting
	contentType := GetContentType(req.Request.Header)
	
	// Format the body based on content type
	return h.formatter.FormatBody(req.RequestBody, contentType)
}

// renderResponseBody renders only the response body
func (h *HTTPViewer) renderResponseBody(reqID string) string {
	// Get the request/response from the store
	if reqID == "" {
		return "(No response body)"
	}
	
	req := getCapturedRequestFromStore(reqID)
	if req == nil {
		return "(No response body)"
	}

	// If there was an error, show it
	if req.Error != nil {
		return fmt.Sprintf("Error: %s", req.Error.Error())
	}

	// If there's no response, indicate that
	if req.Response == nil {
		return "(No response data)"
	}

	// If there's no body, indicate that
	if len(req.ResponseBody) == 0 {
		return "(No response body)"
	}

	// Get content type for formatting
	contentType := GetContentType(req.Response.Header)
	
	// Format the body based on content type
	return h.formatter.FormatBody(req.ResponseBody, contentType)
}