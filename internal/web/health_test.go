package web

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHealthzDisabledByDefault(t *testing.T) {
	handler := NewHandler(testConfig(t))

	got := request(t, handler, "/healthz")
	if got.Code != http.StatusNotFound {
		t.Errorf("GET /healthz = %d; want 404 when disabled", got.Code)
	}
}

func TestHealthzEnabled(t *testing.T) {
	cfg := testConfig(t)
	cfg.Healthz = true
	handler := NewHandler(cfg)

	got := request(t, handler, "/healthz")
	if got.Code != http.StatusOK {
		t.Errorf("GET /healthz = %d; want 200", got.Code)
	}
	if body := got.Body.String(); body != "OK\n" {
		t.Errorf("GET /healthz body = %q; want %q", body, "OK\n")
	}
	if ct := got.Header().Get("Content-Type"); ct != "text/plain; charset=utf-8" {
		t.Errorf("GET /healthz Content-Type = %q; want text/plain; charset=utf-8", ct)
	}
	if cc := got.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("GET /healthz Cache-Control = %q; want no-store", cc)
	}

	head := requestMethod(t, handler, http.MethodHead, "/healthz")
	if head.Code != http.StatusOK || head.Body.Len() != 0 {
		t.Errorf("HEAD /healthz = %d with %d body bytes; want 200 without body", head.Code, head.Body.Len())
	}
	if cl := head.Header().Get("Content-Length"); cl != "3" {
		t.Errorf("HEAD /healthz Content-Length = %q; want 3", cl)
	}

	post := requestMethod(t, handler, http.MethodPost, "/healthz")
	if post.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /healthz = %d; want 405", post.Code)
	}

	other := request(t, handler, "/healthz/")
	if other.Code != http.StatusNotFound {
		t.Errorf("GET /healthz/ = %d; want 404", other.Code)
	}
}

func TestHealthzShadowsStaticFile(t *testing.T) {
	cfg := testConfig(t)
	cfg.Healthz = true
	if err := os.WriteFile(filepath.Join(cfg.Root, "healthz.html"), []byte("static health page"), 0o644); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(cfg)

	for _, target := range []string{"/healthz", "/healthz.html"} {
		got := request(t, handler, target)
		if got.Code != http.StatusOK || got.Body.String() != "OK\n" {
			t.Errorf("GET %s = %d %q; want 200 %q", target, got.Code, got.Body.String(), "OK\n")
		}
	}
}

func TestHealthzAvailableDuringMaintenance(t *testing.T) {
	cfg := testConfig(t)
	cfg.Healthz = true
	cfg.Maintenance = true
	handler := NewHandler(cfg)

	got := request(t, handler, "/healthz")
	if got.Code != http.StatusOK || !strings.HasPrefix(got.Body.String(), "OK") {
		t.Errorf("GET /healthz during maintenance = %d %q; want 200 OK", got.Code, got.Body.String())
	}
}
