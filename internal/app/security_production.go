//go:build production

package app

// devServerURL is always empty in production builds: Wails ignores the dev
// server variable there too, so the strict renderer policy must stay on.
func devServerURL() string {
	return ""
}
