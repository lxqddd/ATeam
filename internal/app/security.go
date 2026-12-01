package app

import "net/http"

// ContentSecurityPolicy keeps the renderer on local resources only. Inline
// styles stay allowed because React sets style attributes; scripts do not.
const ContentSecurityPolicy = "default-src 'self'; " +
	"script-src 'self'; " +
	"style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data:; " +
	"font-src 'self' data:; " +
	"connect-src 'self'; " +
	"object-src 'none'; " +
	"base-uri 'self'; " +
	"form-action 'none'; " +
	"frame-ancestors 'none'"

func ContentSecurityPolicyMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", ContentSecurityPolicy)
		next.ServeHTTP(w, r)
	})
}

// RendererMiddleware selects the asset middleware for renderer responses.
// Production serves the embedded assets itself, so it keeps the strict policy.
// A frontend dev server (wails3 dev) sends its own policy granting the React
// refresh preamble and HMR websockets; the reverse proxy forwards it, and
// adding the production policy on top would leave the document with two
// policies whose intersection strips those allowances and breaks the renderer.
func RendererMiddleware() func(http.Handler) http.Handler {
	if devServerURL() != "" {
		return nil
	}
	return ContentSecurityPolicyMiddleware
}
