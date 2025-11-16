package ui

import (
	"github.com/recrsn/httpeek/proxy"
)

// RequestStoreService defines the interface for accessing the request store
type RequestStoreService interface {
	GetRequest(id string) (*proxy.CapturedRequest, bool)
	GetAllRequests() []*proxy.CapturedRequest
	ClearRequests()
}

// AppService defines the interface for accessing app functionality
type AppService interface {
	GetCapturedRequest(id string) (*proxy.CapturedRequest, bool)
}

// ProxyService defines the interface for accessing proxy functionality
type ProxyService interface {
	// This interface is maintained for backward compatibility
	// It will be removed once the refactoring is complete
}