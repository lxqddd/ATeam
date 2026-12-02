package api

import "github.com/wailsapp/wails/v3/pkg/application"

// emitEvent forwards a backend event to the frontend. Unit tests run without
// a Wails application, where this is a no-op.
func emitEvent(name string, data any) {
	if app := application.Get(); app != nil {
		app.Event.Emit(name, data)
	}
}
