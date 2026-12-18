package staticweb

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// SPA 路由：返回 index.html，不会进入短链解析。
var SPARoutes = map[string]struct{}{
	"/":          {},
	"/login":     {},
	"/register":  {},
	"/dashboard": {},
	"/admin":     {},
}

// Handler serves a Vite production build from distDir. distDir must be absolute or relative to CWD.
type Handler struct {
	distDir   string
	indexPath string
}

func New(distDir string) (*Handler, error) {
	if distDir == "" {
		return nil, nil
	}
	abs, err := filepath.Abs(distDir)
	if err != nil {
		return nil, err
	}
	idx := filepath.Join(abs, "index.html")
	if st, err := os.Stat(idx); err != nil || st.IsDir() {
		return nil, err
	}
	return &Handler{distDir: abs, indexPath: idx}, nil
}

func (h *Handler) ServeIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, h.indexPath)
}

func (h *Handler) AssetsHandler() http.Handler {
	return http.StripPrefix("/assets/", http.FileServer(http.Dir(filepath.Join(h.distDir, "assets"))))
}

// TryServeRootFile serves a file that lives directly under dist (e.g. favicon.svg) when urlPath is "/"+name.
func (h *Handler) TryServeRootFile(w http.ResponseWriter, r *http.Request, name string) bool {
	if name == "" || strings.Contains(name, "/") || strings.Contains(name, "\\") {
		return false
	}
	clean := path.Clean("/" + name)
	if clean == "/." || strings.HasPrefix(clean, "/..") {
		return false
	}
	fp := filepath.Join(h.distDir, filepath.FromSlash(strings.TrimPrefix(clean, "/")))
	rel, err := filepath.Rel(h.distDir, fp)
	if err != nil || strings.HasPrefix(rel, "..") {
		return false
	}
	st, err := os.Stat(fp)
	if err != nil || st.IsDir() {
		return false
	}
	if name == "index.html" {
		return false
	}
	http.ServeFile(w, r, fp)
	return true
}

func (h *Handler) NotFound(w http.ResponseWriter, r *http.Request) {
	http.NotFound(w, r)
}