package ui

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/recrsn/httpeek/proxy"
)

// RequestItem is a list item representing a request
type RequestItem struct {
	ID          string
	DisplayText string
	Desc        string
	Method      string
	URL         string
	Status      int
	Duration    time.Duration
	IsWebSocket bool
}

// Implement the list.Item interface for RequestItem
func (i RequestItem) Title() string       { return i.DisplayText }
func (i RequestItem) Description() string { return i.Desc }
func (i RequestItem) FilterValue() string { return i.DisplayText + " " + i.Desc }

// RequestListViewer manages the list of HTTP and WebSocket requests
type RequestListViewer struct {
	requestList  list.Model
	width        int
	height       int
	selectedID   string
	onSelect     func(id string)
	requestStore RequestStoreService
}

// NewRequestListViewer creates a new request list viewer
func NewRequestListViewer(requestStore RequestStoreService) *RequestListViewer {
	requestList := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	requestList.Title = "Requests"
	requestList.SetShowHelp(false)

	return &RequestListViewer{
		requestList:  requestList,
		selectedID:   "",
		requestStore: requestStore,
	}
}

// SetSize sets the size of the viewer
func (r *RequestListViewer) SetSize(width, height int) {
	r.width = width
	r.height = height
	r.requestList.SetSize(width, height)
}

// SetOnSelect sets the callback for when an item is selected
func (r *RequestListViewer) SetOnSelect(callback func(id string)) {
	r.onSelect = callback
}

// Update handles UI events
func (r *RequestListViewer) Update(msg tea.Msg) (tea.Cmd, bool) {
	var cmd tea.Cmd
	r.requestList, cmd = r.requestList.Update(msg)

	// Check if selection changed
	if item, ok := r.requestList.SelectedItem().(RequestItem); ok && item.ID != r.selectedID {
		r.selectedID = item.ID
		if r.onSelect != nil {
			r.onSelect(item.ID)
		}
	}

	return cmd, false
}

// View renders the request list
func (r *RequestListViewer) View() string {
	return r.requestList.View()
}

// AddRequest adds a new request to the list
func (r *RequestListViewer) AddRequest(captured *proxy.CapturedRequest) {
	// Create list item
	item := RequestItem{
		ID:          captured.ID,
		Method:      captured.Request.Method,
		URL:         captured.Request.URL.String(),
		IsWebSocket: captured.IsWebSocket,
	}

	var methodStr string
	switch captured.Request.Method {
	case http.MethodGet:
		methodStr = methodGetStyle.Render("GET")
	case http.MethodPost:
		methodStr = methodPostStyle.Render("POST")
	case http.MethodPut:
		methodStr = methodPutStyle.Render("PUT")
	case http.MethodDelete:
		methodStr = methodDeleteStyle.Render("DELETE")
	default:
		methodStr = captured.Request.Method
	}

	// Format title and description
	if captured.IsWebSocket {
		item.DisplayText = fmt.Sprintf("%s %s [WebSocket]", methodStr, captured.Request.URL.Path)
	} else {
		item.DisplayText = fmt.Sprintf("%s %s", methodStr, captured.Request.URL.Path)
	}
	item.Desc = fmt.Sprintf("%s - %s", captured.RequestTime.Format("15:04:05"), captured.Request.URL.Host)

	// Add item to list
	r.requestList.InsertItem(0, item)
}

// UpdateRequest updates an existing request with response information
func (r *RequestListViewer) UpdateRequest(captured *proxy.CapturedRequest) {
	// Update list item
	for i, item := range r.requestList.Items() {
		if requestItem, ok := item.(RequestItem); ok && requestItem.ID == captured.ID {
			if captured.Response != nil {
				requestItem.Status = captured.Response.StatusCode
			}
			requestItem.Duration = captured.Duration

			// Format title with status code
			statusStr := ""
			if captured.Response != nil {
				if captured.Response.StatusCode >= 200 && captured.Response.StatusCode < 300 {
					statusStr = statusSuccessStyle.Render(fmt.Sprintf(" [%d]", captured.Response.StatusCode))
				} else {
					statusStr = statusErrorStyle.Render(fmt.Sprintf(" [%d]", captured.Response.StatusCode))
				}
			} else if captured.Error != nil {
				statusStr = errorStyle.Render(fmt.Sprintf(" [Error]"))
			}

			titleStr := requestItem.DisplayText
			if idx := strings.Index(titleStr, " [WebSocket]"); idx > 0 {
				titleStr = titleStr[:idx]
			}
			if idx := strings.Index(titleStr, " ["); idx > 0 {
				titleStr = titleStr[:idx]
			}

			requestItem.DisplayText = fmt.Sprintf("%s%s", titleStr, statusStr)
			requestItem.Desc = fmt.Sprintf("%s - %s - %s",
				captured.RequestTime.Format("15:04:05"),
				captured.Request.URL.Host,
				formatDuration(captured.Duration))

			r.requestList.SetItem(i, requestItem)
			break
		}
	}
}

// Clear clears all requests from the list
func (r *RequestListViewer) Clear() {
	r.requestList.SetItems([]list.Item{})
	r.selectedID = ""
}

// GetSelectedItem returns the currently selected item
func (r *RequestListViewer) GetSelectedItem() *RequestItem {
	if r.selectedID == "" {
		return nil
	}

	for _, item := range r.requestList.Items() {
		if reqItem, ok := item.(RequestItem); ok && reqItem.ID == r.selectedID {
			return &reqItem
		}
	}

	return nil
}

// IsWebSocketSelected returns whether the selected item is a WebSocket
func (r *RequestListViewer) IsWebSocketSelected() bool {
	item := r.GetSelectedItem()
	if item == nil {
		return false
	}
	return item.IsWebSocket
}

// ApplyFilter applies a filter to the request list
func (r *RequestListViewer) ApplyFilter(filter string) {
	if filter == "" {
		// If no filter, show all items
		return
	}

	// Convert filter to lowercase for case-insensitive matching
	lowerFilter := strings.ToLower(filter)

	if r.requestStore == nil {
		return
	}

	// Get all requests from the store
	allRequests := r.requestStore.GetAllRequests()

	// Create a filtered items slice
	var filteredItems []list.Item

	for _, req := range allRequests {
		// Create filter text from various request attributes
		filterText := strings.ToLower(fmt.Sprintf("%s %s %s %s",
			req.Request.Method,
			req.Request.URL.String(),
			req.Request.Host,
			req.GetStatus(),
		))

		// Add response status code if available
		if req.Response != nil {
			filterText += fmt.Sprintf(" %d", req.Response.StatusCode)
		}

		// If error present, add that too
		if req.Error != nil {
			filterText += strings.ToLower(req.Error.Error())
		}

		// If filter matches, add to filtered items
		if strings.Contains(filterText, lowerFilter) {
			// Create a RequestItem from the CapturedRequest
			item := createRequestItemFromCaptured(req)
			filteredItems = append(filteredItems, item)
		}
	}

	// Update the list with filtered items
	r.requestList.SetItems(filteredItems)
}

// Helper function to create a RequestItem from a CapturedRequest
func createRequestItemFromCaptured(req *proxy.CapturedRequest) RequestItem {
	// Basic item info
	item := RequestItem{
		ID:          req.ID,
		Method:      req.Request.Method,
		URL:         req.Request.URL.String(),
		IsWebSocket: req.IsWebSocket,
		Duration:    req.Duration,
	}

	// Set status if available
	if req.Response != nil {
		item.Status = req.Response.StatusCode
	}

	// Format the display text
	var methodStr string
	switch req.Request.Method {
	case http.MethodGet:
		methodStr = methodGetStyle.Render("GET")
	case http.MethodPost:
		methodStr = methodPostStyle.Render("POST")
	case http.MethodPut:
		methodStr = methodPutStyle.Render("PUT")
	case http.MethodDelete:
		methodStr = methodDeleteStyle.Render("DELETE")
	default:
		methodStr = req.Request.Method
	}

	// Format title
	if req.IsWebSocket {
		item.DisplayText = fmt.Sprintf("%s %s [WebSocket]", methodStr, req.Request.URL.Path)
	} else {
		item.DisplayText = fmt.Sprintf("%s %s", methodStr, req.Request.URL.Path)
	}

	// Add status code if available
	if req.Response != nil {
		var statusStr string
		if req.Response.StatusCode >= 200 && req.Response.StatusCode < 300 {
			statusStr = statusSuccessStyle.Render(fmt.Sprintf(" [%d]", req.Response.StatusCode))
		} else {
			statusStr = statusErrorStyle.Render(fmt.Sprintf(" [%d]", req.Response.StatusCode))
		}
		item.DisplayText += statusStr
	} else if req.Error != nil {
		item.DisplayText += errorStyle.Render(" [Error]")
	}

	// Format description
	item.Desc = fmt.Sprintf("%s - %s",
		req.RequestTime.Format("15:04:05"),
		req.Request.URL.Host)

	if req.Duration > 0 {
		item.Desc += fmt.Sprintf(" - %s", formatDuration(req.Duration))
	}

	return item
}