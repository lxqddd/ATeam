//go:build production

package app

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestRendererMiddlewareEnforcesPolicyInProductionBuild pins the production
// build behavior: Wails ignores FRONTEND_DEVSERVER_URL outside dev builds, so
// the strict renderer policy must stay on even when the variable is set.
func TestRendererMiddlewareEnforcesPolicyInProductionBuild(t *testing.T) {
	t.Setenv("FRONTEND_DEVSERVER_URL", "http://localhost:9245")
	middleware := RendererMiddleware()
	if middleware == nil {
		t.Fatal("RendererMiddleware returned nil in a production build")
	}

	response := httptest.NewRecorder()
	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))

	policies := response.Header().Values("Content-Security-Policy")
	if len(policies) != 1 || policies[0] != ContentSecurityPolicy {
		t.Fatalf("policies = %q, want only the production policy", policies)
	}
}
