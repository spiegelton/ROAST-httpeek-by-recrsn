package ui

import (
	"github.com/recrsn/httpeek/proxy"
)

// getCapturedRequestFromStore retrieves a captured request from the request store
func getCapturedRequestFromStore(id string) *proxy.CapturedRequest {
	app := findAppInstance()
	if app == nil || id == "" {
		return nil
	}

	capturedReq, ok := app.requestStore.GetRequest(id)
	if !ok {
		return nil
	}

	return capturedReq
}

// findAppInstance retrieves the app instance from the current context
// This is a compatibility function that will be removed once DI is fully implemented
func findAppInstance() *Model {
	return globalAppInstance
}

// Global app instance for backward compatibility
// These globals will be removed once DI is fully implemented
var (
	globalAppInstance *Model
)

// SetGlobalAppInstance sets the global app instance
func SetGlobalAppInstance(app *Model) {
	globalAppInstance = app
}