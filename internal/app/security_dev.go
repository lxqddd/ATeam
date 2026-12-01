//go:build !production

package app

import "os"

// devServerURL reports the frontend dev server Wails proxies asset requests
// to in development builds. It matches the variable Wails' own asset server
// reads (FRONTEND_DEVSERVER_URL).
func devServerURL() string {
	return os.Getenv("FRONTEND_DEVSERVER_URL")
}
