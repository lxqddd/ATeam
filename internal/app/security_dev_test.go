//go:build !production

package app

import (
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"testing"
)

// TestRendererMiddlewareAppliesPolicyWithoutDevServer pins the production
// behavior: with no dev server in play, the renderer middleware must serve the
// strict policy on every asset response.
func TestRendererMiddlewareAppliesPolicyWithoutDevServer(t *testing.T) {
	t.Setenv("FRONTEND_DEVSERVER_URL", "")
	middleware := RendererMiddleware()
	if middleware == nil {
		t.Fatal("RendererMiddleware returned nil without a dev server")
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

// TestRendererMiddlewareLeavesPolicyToDevServer replays the wiring Wails uses
// in development: the asset server proxies to the Vite dev server and wraps
// that proxy with the renderer middleware. The reverse proxy copies the dev
// server's headers with Add, so a middleware that also sets the production
// policy leaves the document with two policies for the browser to intersect -
// stripping the 'unsafe-inline' and HMR websocket allowances and breaking the
// dev renderer.
func TestRendererMiddlewareLeavesPolicyToDevServer(t *testing.T) {
	const devPolicy = "default-src 'self'; script-src 'self' 'unsafe-inline'; connect-src 'self' ws://127.0.0.1:9245"
	devServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Security-Policy", devPolicy)
		_, _ = w.Write([]byte("<html></html>"))
	}))
	t.Cleanup(devServer.Close)
	t.Setenv("FRONTEND_DEVSERVER_URL", devServer.URL)

	target, err := url.Parse(devServer.URL)
	if err != nil {
		t.Fatal(err)
	}
	var handler http.Handler = httputil.NewSingleHostReverseProxy(target)
	if middleware := RendererMiddleware(); middleware != nil {
		handler = middleware(handler)
	}

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))

	policies := response.Header().Values("Content-Security-Policy")
	if len(policies) != 1 || policies[0] != devPolicy {
		t.Fatalf("policies = %q, want only the dev server policy", policies)
	}
	if body := response.Body.String(); body != "<html></html>" {
		t.Fatalf("body = %q, want the proxied document", body)
	}
}
