package ui

import (
	"github.com/gorilla/websocket"
	"github.com/recrsn/httpeek/proxy"
	"time"
)

// UILogger implements the proxy.RequestLogger interface
type UILogger struct {
	app *Model
}

// LogRequest logs an HTTP request
func (l *UILogger) LogRequest(captured *proxy.CapturedRequest) {
	go func() {
		l.app.mu.Lock()
		defer l.app.mu.Unlock()

		// Add request to the list
		l.app.requestList.AddRequest(captured)
	}()
}

// LogResponse logs an HTTP response
func (l *UILogger) LogResponse(captured *proxy.CapturedRequest) {
	go func() {
		l.app.mu.Lock()
		defer l.app.mu.Unlock()

		// Update request with response data
		l.app.requestList.UpdateRequest(captured)

		// Update details view if this is the selected request
		selectedItem := l.app.requestList.GetSelectedItem()
		if selectedItem != nil && selectedItem.ID == captured.ID {
			if l.app.showWebsocket && captured.IsWebSocket {
				l.app.updateWebSocketView(captured.ID)
			} else {
				l.app.httpViewer.SetRequest(captured.ID)
			}
		}
	}()
}

// LogWebSocketMessage logs a WebSocket message
func (l *UILogger) LogWebSocketMessage(conn *websocket.Conn, message []byte, isClient bool, reqID string) {
	go func() {
		l.app.mu.Lock()
		defer l.app.mu.Unlock()

		// Create WebSocket message
		wsMsg := WebSocketMessage{
			Time:      time.Now(),
			IsClient:  isClient,
			Message:   message,
			RequestID: reqID,
		}

		// Add message to WebSocket viewer if this is the selected request
		selectedItem := l.app.requestList.GetSelectedItem()
		if selectedItem != nil && selectedItem.ID == reqID && l.app.showWebsocket {
			l.app.wsViewer.AddMessage(wsMsg)
		}
	}()
}
