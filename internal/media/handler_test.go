package media

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestHandlerServesFileWithPrefix(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.png"), []byte("png-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler("/media/avatars", root)

	request := httptest.NewRequest("GET", "/media/avatars/a.png", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != 200 || response.Body.String() != "png-bytes" {
		t.Fatalf("unexpected response: %d %q", response.Code, response.Body.String())
	}
}

func TestHandlerAcceptsStrippedPath(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.png"), []byte("png-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler("/media/avatars", root)

	request := httptest.NewRequest("GET", "/a.png", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != 200 {
		t.Fatalf("unexpected status: %d", response.Code)
	}
}

func TestHandlerRejectsTraversal(t *testing.T) {
	root := t.TempDir()
	handler := NewHandler("/media/avatars", root)

	for _, path := range []string{
		"/media/avatars/../ateam.db",
		"/media/avatars/%2e%2e/ateam.db",
		"/../ateam.db",
	} {
		request := httptest.NewRequest("GET", path, nil)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code == 200 {
			t.Fatalf("path %s was served", path)
		}
	}
}

func TestHandlerHidesDirectories(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler("/media/avatars", root)

	request := httptest.NewRequest("GET", "/media/avatars/sub", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != 404 {
		t.Fatalf("unexpected status: %d", response.Code)
	}
}
