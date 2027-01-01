package maintenance

import (
	_ "embed"
	"io"
	"net/http"
	"os"
	"strconv"
)

//go:embed default503.html
var defaultPage []byte

func Middleware(enabled bool, root string, next http.Handler) http.Handler {
	if !enabled {
		return next
	}
	var rootFS *os.Root
	if root != "" {
		if fs, err := os.OpenRoot(root); err == nil {
			rootFS = fs
		}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Retry-After", "3600")
		if rootFS != nil {
			if page, err := rootFS.Open("503.html"); err == nil {
				defer page.Close()
				if info, err := page.Stat(); err == nil && info.Mode().IsRegular() {
					w.Header().Set("Content-Length", strconv.FormatInt(info.Size(), 10))
					w.WriteHeader(http.StatusServiceUnavailable)
					if r.Method != http.MethodHead {
						io.Copy(w, page)
					}
					return
				}
			}
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(defaultPage)))
		w.WriteHeader(http.StatusServiceUnavailable)
		if r.Method != http.MethodHead {
			w.Write(defaultPage)
		}
	})
}
