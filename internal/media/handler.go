package media

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

type Handler struct {
	prefix string
	root   string
}

func NewHandler(prefix, root string) *Handler {
	return &Handler{
		prefix: strings.TrimSuffix(prefix, "/"),
		root:   root,
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	requestPath := r.URL.Path
	if h.prefix != "" && strings.HasPrefix(requestPath, h.prefix+"/") {
		requestPath = strings.TrimPrefix(requestPath, h.prefix)
	}
	if strings.Contains(requestPath, "..") {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}

	cleaned := path.Clean("/" + requestPath)
	relative := strings.TrimPrefix(cleaned, "/")
	if relative == "" {
		http.NotFound(w, r)
		return
	}

	rootAbs, err := filepath.Abs(h.root)
	if err != nil {
		http.Error(w, "media root unavailable", http.StatusInternalServerError)
		return
	}
	fullAbs, err := filepath.Abs(filepath.Join(h.root, filepath.FromSlash(relative)))
	if err != nil {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}
	if fullAbs != rootAbs && !strings.HasPrefix(fullAbs, rootAbs+string(os.PathSeparator)) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	info, err := os.Stat(fullAbs)
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}
	file, err := os.Open(fullAbs)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()

	http.ServeContent(w, r, info.Name(), info.ModTime(), file)
}
