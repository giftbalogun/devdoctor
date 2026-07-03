package website

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/giftbalogun/devdoctor/pkg/checks"
)

func TestWebsiteCheckerRun(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "geolocation=()")
		w.Header().Set("Cache-Control", "public, max-age=60")
		w.Header().Set("Content-Encoding", "gzip")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`<!doctype html><html><head><title>Example</title><meta name="description" content="ok"><meta name="viewport" content="width=device-width"><link rel="canonical" href="/"><meta property="og:title" content="Example"><meta name="twitter:card" content="summary"></head><body><img src="/a.png" alt=""><a href="/ok">ok</a></body></html>`))
	})
	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/sitemap.xml", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	checker := New(server.URL, checks.Runtime{Timeout: 2 * time.Second, UserAgent: "test", FollowRedirects: true})
	result, err := checker.Run()
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if result.Score <= 0 {
		t.Fatalf("expected positive score, got %d", result.Score)
	}
	if len(result.Findings) == 0 {
		t.Fatal("expected findings")
	}
}

func TestNormalizeURL(t *testing.T) {
	got := normalizeURL("example.com")
	if got != "https://example.com" {
		t.Fatalf("normalizeURL() = %q", got)
	}
}

func TestExtractLinksKeepsInternalLinks(t *testing.T) {
	base := mustParseURL(t, "https://example.com/docs")
	links := extractLinks(base, `<a href="/a">A</a><a href="https://other.test/b">B</a><a href="#top">Top</a>`, 10)
	if len(links) != 1 || links[0] != "https://example.com/a" {
		t.Fatalf("unexpected links: %#v", links)
	}
}

func mustParseURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	parsed, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}
