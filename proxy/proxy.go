package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

// RequestLogger defines an interface for logging HTTP requests and responses
type RequestLogger interface {
	LogRequest(captured *CapturedRequest)
	LogResponse(captured *CapturedRequest)
	LogWebSocketMessage(conn *websocket.Conn, message []byte, isClient bool, reqID string)
}

// RequestStore defines an interface for storing and retrieving captured requests
type RequestStore interface {
	StoreRequest(captured *CapturedRequest)
	GetRequest(id string) (*CapturedRequest, bool)
	UpdateWebSocketStats(reqID string, isClient bool) bool
}

// Proxy represents an HTTP/WebSocket proxy
type Proxy struct {
	listenAddr    string
	targetURL     *url.URL
	logger        RequestLogger
	store         RequestStore
	wsUpgrader    websocket.Upgrader
	reverseProxy  *httputil.ReverseProxy
}

// NewProxy creates a new proxy instance
func NewProxy(listenAddr, targetHost string, logger RequestLogger, store RequestStore) *Proxy {
	targetURL, _ := url.Parse(targetHost)

	return &Proxy{
		listenAddr: listenAddr,
		targetURL:  targetURL,
		logger:     logger,
		store:      store,
		wsUpgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
		reverseProxy: httputil.NewSingleHostReverseProxy(targetURL),
	}
}

// Start starts the proxy server
func (p *Proxy) Start() error {
	// Configure standard reverse proxy
	director := p.reverseProxy.Director
	p.reverseProxy.Director = func(req *http.Request) {
		// Capture the request
		captured, err := CaptureRequest(req)
		if err == nil {
			// Store the request
			p.store.StoreRequest(captured)

			// Log the request
			p.logger.LogRequest(captured)
		}

		// Do the default director function
		director(req)
		req.Host = p.targetURL.Host
	}

	// Capture response
	p.reverseProxy.ModifyResponse = func(resp *http.Response) error {
		// Get the captured request
		reqID := resp.Request.Header.Get("X-Request-ID")

		captured, ok := p.store.GetRequest(reqID)
		if ok {
			// Capture the response
			err := captured.CaptureResponse(resp)
			if err != nil {
				captured.CaptureError(err)
			}

			// Log the response
			p.logger.LogResponse(captured)
		}

		return nil
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Check if it's a WebSocket upgrade request
		if isWebSocketRequest(r) {
			p.handleWebSocket(w, r)
			return
		}

		// Forward the request
		p.reverseProxy.ServeHTTP(w, r)
	})

	return http.ListenAndServe(p.listenAddr, nil)
}

// handleWebSocket handles WebSocket connections
func (p *Proxy) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	// Capture the WebSocket request
	captured, _ := CaptureRequest(r)

	// Store the request
	p.store.StoreRequest(captured)

	// Log the WebSocket request
	p.logger.LogRequest(captured)

	// Upgrade the client connection
	clientConn, err := p.wsUpgrader.Upgrade(w, r, nil)
	if err != nil {
		captured.CaptureError(err)
		p.logger.LogResponse(captured)
		return
	}
	defer clientConn.Close()

	// Connect to the target WebSocket server
	targetURL := *p.targetURL
	if targetURL.Scheme == "http" {
		targetURL.Scheme = "ws"
	} else if targetURL.Scheme == "https" {
		targetURL.Scheme = "wss"
	}
	targetURL.Path = r.URL.Path
	targetURL.RawQuery = r.URL.RawQuery

	targetConn, resp, err := websocket.DefaultDialer.Dial(targetURL.String(), nil)
	if err != nil {
		captured.CaptureError(err)
		p.logger.LogResponse(captured)
		return
	}
	defer targetConn.Close()

	// Capture successful WebSocket connection
	if resp != nil {
		captured.CaptureResponse(resp)
		p.logger.LogResponse(captured)
	}

	// Bidirectional message relay with logging
	errc := make(chan error, 2)

	// Client to target
	go p.relayWebSocket(clientConn, targetConn, true, captured.ID, errc)

	// Target to client
	go p.relayWebSocket(targetConn, clientConn, false, captured.ID, errc)

	// Wait for error from either goroutine
	<-errc
}

// relayWebSocket relays WebSocket messages between connections
func (p *Proxy) relayWebSocket(src, dst *websocket.Conn, isClient bool, reqID string, errc chan error) {
	for {
		messageType, message, err := src.ReadMessage()
		if err != nil {
			errc <- err
			return
		}

		// Update WebSocket stats in the store
		p.store.UpdateWebSocketStats(reqID, isClient)

		// Log the message
		p.logger.LogWebSocketMessage(src, message, isClient, reqID)

		// Forward the message
		if err := dst.WriteMessage(messageType, message); err != nil {
			errc <- err
			return
		}
	}
}

// Helper functions
func isWebSocketRequest(r *http.Request) bool {
	return strings.ToLower(r.Header.Get("Upgrade")) == "websocket"
}

func generateRequestID() string {
	return time.Now().Format("20060102-150405.000000")
}