package main

import (
	"crypto/sha256"
	"fmt"
	"github.com/021flow/arcreactor-core/graphics"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestDemo(t *testing.T) {
	h := demo()
	for _, tc := range []struct {
		method, path string
		status       int
	}{{"GET", "/", 200}, {"GET", "/arc-reactor.js", 200}, {"GET", "/controls.js", 200}, {"POST", "/", 405}, {"GET", "/api/repos", 404}, {"GET", "/.env", 404}} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.status {
			t.Fatalf("%s %s: %d", tc.method, tc.path, w.Code)
		}
		if tc.path == "/arc-reactor.js" && !strings.Contains(w.Body.String(), "export function createReactor") {
			t.Fatal("missing renderer")
		}
		if w.Code == 200 && tc.path == "/" {
			for _, s := range []string{"<arc-reactor", "./v/1.0.0-rc.3/arc-reactor.js", "ARC REACTOR CORE", "npm install /path/to/arcreactor-core", "go run ./cmd/arc-demo", "aria-pressed=\"true\""} {
				if !strings.Contains(w.Body.String(), s) {
					t.Errorf("missing %s", s)
				}
			}
		}
	}
}

func TestVersionPin(t *testing.T) {
	h := demo()
	for path, want := range map[string]int{"/healthz": 200, "/v/0.9.0/arc-reactor.js": 200, "/arc-reactor.js?v=0.9.0": 200, "/arc-reactor.js?v=0.8.0": 404, "/arc-reactor.js?v=1.0.0-rc.1": 200, "/v/1.0.0-rc.1/arc-reactor.js": 200, "/v/future/arc-reactor.js": 404, "/latest/arc-reactor.js": 200, "/v/" + graphics.Version + "/arc-reactor.js": 200} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != want {
			t.Error(path, w.Code)
		}
		if want != 200 || path == "/healthz" {
			continue
		}
		if strings.Contains(w.Header().Get("Cache-Control"), "immutable") != strings.HasPrefix(path, "/v/") {
			t.Error(path)
		}
		if strings.Contains(path, "0.9.0") {
			if fmt.Sprintf("%x", sha256.Sum256(w.Body.Bytes())) != "536c07cf431b79a86969c3529154807cc9d061125c12a62550c7bbb60d826976" {
				t.Error("archive changed")
			}
		} else if strings.Contains(path, "1.0.0-rc.1") {
			if fmt.Sprintf("%x", sha256.Sum256(w.Body.Bytes())) != "d311f55aa62ae762d54d7ee61de22f7b429672f6dfd8f0c985cceedfe3d47550" {
				t.Error("rc.1 archive changed")
			}
		} else if w.Body.String() != graphics.Module {
			t.Error("module snapshot mismatch")
		}
	}
}

func TestGithubStats(t *testing.T) {
	path := t.TempDir() + "/github.json"
	handler := playground(path)
	for input, status := range map[string]int{`{"stars":0,"private":true,"extra":"sensitive"}`: 200, `{"stars":107,"private":false}`: 200, `{"stars":-1,"private":false}`: 503, `{}`: 503} {
		if err := os.WriteFile(path, []byte(input), 0600); err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", "/github.json", nil))
		if w.Code != status || strings.Contains(w.Body.String(), "sensitive") {
			t.Fatal(input, w.Body.String())
		}
	}
}

func TestShareAssetsAndStats(t *testing.T) {
	h := demo()
	for _, tc := range []struct {
		method, path string
		want         int
	}{
		{"GET", "/social/preview.png", 200}, {"GET", "/social/classic.jpg", 200}, {"GET", "/social/no.jpg", 404},
		{"POST", "/events/reddit/npm-copy", 204}, {"POST", "/events/threads/gallery", 204}, {"POST", "/events/unknown/view", 400}, {"POST", "/events/github/token", 400},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.want {
			t.Errorf("%s: %d", tc.path, w.Code)
		}
	}
}

func TestChunkedEvent(t *testing.T) {
	for payload, want := range map[string]int{"": 204, "x": 400} {
		r := httptest.NewRequest("POST", "/events/direct/view", strings.NewReader(payload))
		r.ContentLength = -1
		r.TransferEncoding = []string{"chunked"}
		w := httptest.NewRecorder()
		demo().ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("chunked %q: %d", payload, w.Code)
		}
	}
}

func TestIntroRanges(t *testing.T) {
	h := demo()
	for _, lang := range []string{"ko", "en"} {
		for _, ext := range []string{"mp4", "webm"} {
			path := "/social/intro-" + lang + "." + ext
			r := httptest.NewRequest("GET", path, nil)
			r.Header.Set("Range", "bytes=0-31")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != 206 || w.Body.Len() != 32 || w.Header().Get("Content-Type") != "video/"+ext {
				t.Errorf("%s: %d %v", path, w.Code, w.Header())
			}
		}
	}
}

func TestAnalyticsConfig(t *testing.T) {
	for id, status := range map[string]int{"": 204, "invalid": 204, "G-1234567890": 200} {
		t.Setenv("GA4_MEASUREMENT_ID", id)
		w := httptest.NewRecorder()
		demo().ServeHTTP(w, httptest.NewRequest("GET", "/analytics.json", nil))
		if w.Code != status || (status == 200 && strings.TrimSpace(w.Body.String()) != fmt.Sprintf("%q", id)) {
			t.Fatal(id, w.Code, w.Body.String())
		}
	}
}
