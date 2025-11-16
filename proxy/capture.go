package proxy

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"time"
)

// CapturedRequest represents a captured HTTP request
type CapturedRequest struct {
	ID            string
	Request       *http.Request
	RequestDump   []byte
	RequestBody   []byte
	Response      *http.Response
	ResponseDump  []byte
	ResponseBody  []byte
	RequestTime   time.Time
	ResponseTime  time.Time
	Duration      time.Duration
	IsWebSocket   bool
	WebSocketInfo WebSocketInfo
	Error         error
}

// WebSocketInfo contains information about a WebSocket connection
type WebSocketInfo struct {
	ClientMessages int
	ServerMessages int
	LastMessageAt  time.Time
	Protocol       string
}

// CaptureRequest captures a request and its body
func CaptureRequest(req *http.Request) (*CapturedRequest, error) {
	id := generateRequestID()
	
	// Set request ID
	if req.Header == nil {
		req.Header = make(http.Header)
	}
	req.Header.Set("X-Request-ID", id)
	
	// Check if WebSocket
	isWebSocket := isWebSocketRequest(req)
	
	// Capture request dump
	var requestDump []byte
	var err error
	if isWebSocket {
		// For WebSocket requests, we don't want to include the body in the dump
		requestDump, err = httputil.DumpRequest(req, false)
	} else {
		// For normal requests, include the body
		requestDump, err = httputil.DumpRequest(req, true)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to dump request: %w", err)
	}
	
	// Capture request body if not WebSocket
	var body []byte
	if !isWebSocket && req.Body != nil {
		body, err = io.ReadAll(req.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read request body: %w", err)
		}
		
		// Restore body for future processing
		req.Body = io.NopCloser(bytes.NewBuffer(body))
	}
	
	capturedReq := &CapturedRequest{
		ID:          id,
		Request:     req,
		RequestDump: requestDump,
		RequestBody: body,
		RequestTime: time.Now(),
		IsWebSocket: isWebSocket,
	}
	
	if isWebSocket {
		capturedReq.WebSocketInfo = WebSocketInfo{
			Protocol: req.Header.Get("Sec-WebSocket-Protocol"),
		}
	}
	
	return capturedReq, nil
}

// CaptureResponse captures a response and its body
func (c *CapturedRequest) CaptureResponse(resp *http.Response) error {
	c.Response = resp
	c.ResponseTime = time.Now()
	c.Duration = c.ResponseTime.Sub(c.RequestTime)
	
	if resp == nil {
		return fmt.Errorf("response is nil")
	}
	
	// Capture response dump
	responseDump, err := httputil.DumpResponse(resp, false)
	if err != nil {
		return fmt.Errorf("failed to dump response: %w", err)
	}
	c.ResponseDump = responseDump
	
	// Capture response body
	if resp.Body != nil {
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("failed to read response body: %w", err)
		}
		
		// Restore body for future processing
		resp.Body = io.NopCloser(bytes.NewBuffer(body))
		c.ResponseBody = body
	}
	
	return nil
}

// UpdateWebSocketClientMessage records a client WebSocket message
func (c *CapturedRequest) UpdateWebSocketClientMessage() {
	c.WebSocketInfo.ClientMessages++
	c.WebSocketInfo.LastMessageAt = time.Now()
}

// UpdateWebSocketServerMessage records a server WebSocket message
func (c *CapturedRequest) UpdateWebSocketServerMessage() {
	c.WebSocketInfo.ServerMessages++
	c.WebSocketInfo.LastMessageAt = time.Now()
}

// CaptureError records an error that occurred during request/response handling
func (c *CapturedRequest) CaptureError(err error) {
	c.Error = err
	c.ResponseTime = time.Now()
	c.Duration = c.ResponseTime.Sub(c.RequestTime)
}

// GetFormattedRequest returns the formatted request as a string
func (c *CapturedRequest) GetFormattedRequest() string {
	if c.Request == nil {
		return "[No request data]"
	}
	
	return string(c.RequestDump)
}

// GetFormattedResponse returns the formatted response as a string
func (c *CapturedRequest) GetFormattedResponse() string {
	if c.Response == nil {
		if c.Error != nil {
			return fmt.Sprintf("[Error: %s]", c.Error.Error())
		}
		return "[No response data]"
	}
	
	return string(c.ResponseDump)
}

// GetStatus returns the response status code or error string
func (c *CapturedRequest) GetStatus() string {
	if c.Response != nil {
		return fmt.Sprintf("%d %s", c.Response.StatusCode, http.StatusText(c.Response.StatusCode))
	}
	
	if c.Error != nil {
		return fmt.Sprintf("Error: %s", c.Error.Error())
	}
	
	if c.IsWebSocket {
		return "WebSocket"
	}
	
	return "Pending..."
}

// GetTiming returns timing information about the request
func (c *CapturedRequest) GetTiming() string {
	if c.Duration > 0 {
		return formatDuration(c.Duration)
	}
	
	if !c.ResponseTime.IsZero() {
		return "0ms"
	}
	
	return "Pending..."
}

// Helper function to format duration
func formatDuration(d time.Duration) string {
	if d < time.Millisecond {
		return fmt.Sprintf("%dµs", d.Microseconds())
	} else if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	} else if d < time.Minute {
		return fmt.Sprintf("%.2fs", d.Seconds())
	} else {
		return fmt.Sprintf("%dm%ds", int(d.Minutes()), int(d.Seconds())%60)
	}
}