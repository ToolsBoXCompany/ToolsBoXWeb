package web

import (
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestMaintenanceServesCustomPage(t *testing.T) {
	cfg := testConfig(t)
	cfg.Maintenance = true
	const customPage = "custom maintenance page"
	if err := os.WriteFile(filepath.Join(cfg.Root, "503.html"), []byte(customPage), 0o644); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(cfg)

	for _, target := range []string{"/", "/page", "/missing"} {
		got := request(t, handler, target)
		if got.Code != http.StatusServiceUnavailable {
			t.Errorf("GET %s = %d; want 503", target, got.Code)
		}
		if body := got.Body.String(); body != customPage {
			t.Errorf("GET %s body = %q; want custom page", target, body)
		}
		if ct := got.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
			t.Errorf("GET %s Content-Type = %q; want text/html", target, ct)
		}
		if cl := got.Header().Get("Content-Length"); cl != strconv.Itoa(len(customPage)) {
			t.Errorf("GET %s Content-Length = %q; want %d", target, cl, len(customPage))
		}
		if cc := got.Header().Get("Cache-Control"); cc != "no-store" {
			t.Errorf("GET %s Cache-Control = %q; want no-store", target, cc)
		}
		if ra := got.Header().Get("Retry-After"); ra == "" {
			t.Errorf("GET %s missing Retry-After header", target)
		}
	}

	got := requestMethod(t, handler, http.MethodHead, "/page")
	if got.Code != http.StatusServiceUnavailable || got.Body.Len() != 0 {
		t.Errorf("HEAD /page = %d with %d body bytes; want 503 without body", got.Code, got.Body.Len())
	}
	if cl := got.Header().Get("Content-Length"); cl != strconv.Itoa(len(customPage)) {
		t.Errorf("HEAD /page Content-Length = %q; want %d", cl, len(customPage))
	}
}

func TestMaintenanceServesEveryPath(t *testing.T) {
	cfg := testConfig(t)
	cfg.Maintenance = true
	handler := NewHandler(cfg)

	for _, target := range []string{"/", "/page", "/missing", "/.env", "/.git/config", "/docs/"} {
		got := request(t, handler, target)
		if got.Code != http.StatusServiceUnavailable {
			t.Errorf("GET %s = %d; want 503", target, got.Code)
		}
		if body := got.Body.String(); !strings.Contains(body, "We'll be right back.") {
			t.Errorf("GET %s body does not contain the built-in maintenance page", target)
		}
		if ct := got.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
			t.Errorf("GET %s Content-Type = %q; want text/html", target, ct)
		}
		if cc := got.Header().Get("Cache-Control"); cc != "no-store" {
			t.Errorf("GET %s Cache-Control = %q; want no-store", target, cc)
		}
		if ra := got.Header().Get("Retry-After"); ra == "" {
			t.Errorf("GET %s missing Retry-After header", target)
		}
	}

	got := requestMethod(t, handler, http.MethodPost, "/page")
	if got.Code != http.StatusServiceUnavailable {
		t.Errorf("POST /page = %d; want 503", got.Code)
	}

	got = requestMethod(t, handler, http.MethodHead, "/page")
	if got.Code != http.StatusServiceUnavailable || got.Body.Len() != 0 {
		t.Errorf("HEAD /page = %d with %d body bytes; want 503 without body", got.Code, got.Body.Len())
	}
}

func TestMaintenanceDisabledServesSite(t *testing.T) {
	handler := NewHandler(testConfig(t))

	got := request(t, handler, "/")
	if got.Code != http.StatusOK || got.Body.String() != "home page" {
		t.Errorf("GET / = %d %q; want normal site", got.Code, got.Body.String())
	}
}
