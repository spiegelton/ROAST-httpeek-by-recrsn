package store

import (
	"sync"

	"github.com/recrsn/httpeek/proxy"
)

// RequestStore manages the storage and retrieval of captured HTTP requests
type RequestStore struct {
	capturedReqs  map[string]*proxy.CapturedRequest
	capturedMutex sync.RWMutex
}

// NewRequestStore creates a new instance of the RequestStore
func NewRequestStore() *RequestStore {
	return &RequestStore{
		capturedReqs: make(map[string]*proxy.CapturedRequest),
	}
}

// StoreRequest adds a captured request to the store
func (s *RequestStore) StoreRequest(captured *proxy.CapturedRequest) {
	s.capturedMutex.Lock()
	defer s.capturedMutex.Unlock()

	s.capturedReqs[captured.ID] = captured
}

// UpdateRequest updates an existing request in the store
func (s *RequestStore) UpdateRequest(id string, update func(*proxy.CapturedRequest)) bool {
	s.capturedMutex.Lock()
	defer s.capturedMutex.Unlock()

	captured, ok := s.capturedReqs[id]
	if !ok {
		return false
	}

	update(captured)
	return true
}

// GetRequest returns a captured request by ID
func (s *RequestStore) GetRequest(id string) (*proxy.CapturedRequest, bool) {
	s.capturedMutex.RLock()
	defer s.capturedMutex.RUnlock()

	req, ok := s.capturedReqs[id]
	return req, ok
}

// GetAllRequests returns all captured requests
func (s *RequestStore) GetAllRequests() []*proxy.CapturedRequest {
	s.capturedMutex.RLock()
	defer s.capturedMutex.RUnlock()

	requests := make([]*proxy.CapturedRequest, 0, len(s.capturedReqs))
	for _, req := range s.capturedReqs {
		requests = append(requests, req)
	}

	return requests
}

// ClearRequests clears all captured requests
func (s *RequestStore) ClearRequests() {
	s.capturedMutex.Lock()
	defer s.capturedMutex.Unlock()

	s.capturedReqs = make(map[string]*proxy.CapturedRequest)
}

// UpdateWebSocketStats updates WebSocket message statistics for a request
func (s *RequestStore) UpdateWebSocketStats(reqID string, isClient bool) bool {
	return s.UpdateRequest(reqID, func(cr *proxy.CapturedRequest) {
		if isClient {
			cr.UpdateWebSocketClientMessage()
		} else {
			cr.UpdateWebSocketServerMessage()
		}
	})
}