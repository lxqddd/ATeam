package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestContentSecurityPolicyMiddleware(t *testing.T) {
	called := false
	handler := ContentSecurityPolicyMiddleware(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			called = true
			w.WriteHeader(http.StatusNoContent)
		},
	))

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))

	if !called {
		t.Fatal("next handler was not called")
	}
	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
	}
	if got := response.Header().Get("Content-Security-Policy"); got != ContentSecurityPolicy {
		t.Fatalf("Content-Security-Policy = %q, want %q", got, ContentSecurityPolicy)
	}
}

func TestContentSecurityPolicyIsStrict(t *testing.T) {
	for _, want := range []string{
		"default-src 'self'",
		"script-src 'self'",
		"style-src 'self' 'unsafe-inline'",
		"img-src 'self' data:",
		"font-src 'self' data:",
		"connect-src 'self'",
		"object-src 'none'",
		"base-uri 'self'",
		"form-action 'none'",
		"frame-ancestors 'none'",
	} {
		if !strings.Contains(ContentSecurityPolicy, want) {
			t.Fatalf("policy %q is missing %q", ContentSecurityPolicy, want)
		}
	}

	script := cspDirective(ContentSecurityPolicy, "script-src")
	if script != "script-src 'self'" {
		t.Fatalf("script-src = %q, want only self", script)
	}
	for _, forbidden := range []string{"unsafe-eval", "http://", "https://", "ws://", "wss://", "*"} {
		if strings.Contains(ContentSecurityPolicy, forbidden) {
			t.Fatalf("policy must not contain %q: %s", forbidden, ContentSecurityPolicy)
		}
	}
}

func cspDirective(policy, name string) string {
	for _, directive := range strings.Split(policy, ";") {
		directive = strings.TrimSpace(directive)
		if strings.HasPrefix(directive, name+" ") {
			return directive
		}
	}
	return ""
}
