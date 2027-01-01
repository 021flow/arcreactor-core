// Command arc-demo serves the graphics playground and its standalone module.
package main

import (
	"encoding/json"
	"flag"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/021flow/arcreactor-core/graphics"
)

func githubStats(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var stats struct {
			Stars   *int  `json:"stars"`
			Private *bool `json:"private"`
		}
		w.Header().Set("Cache-Control", "no-cache")
		data, err := os.ReadFile(path)
		if err != nil || json.Unmarshal(data, &stats) != nil || stats.Stars == nil || *stats.Stars < 0 || stats.Private == nil {
			http.Error(w, "GitHub metadata unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(stats)
	}
}

func demo() http.Handler { return playground("") }
func playground(cache string) http.Handler {
	mux := http.NewServeMux()
	id := os.Getenv("GA4_MEASUREMENT_ID")
	if regexp.MustCompile("^G-[A-Z0-9]{6,20}$").MatchString(id) {
		mux.HandleFunc("GET /analytics.json", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "no-store")
			json.NewEncoder(w).Encode(id)
		})
	} else {
		mux.HandleFunc("GET /analytics.json", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	}
	mux.HandleFunc("POST /events/{source}/{event}", recordEvent)
	mux.HandleFunc("GET /social/{name}", func(w http.ResponseWriter, r *http.Request) {
		file := "social/" + r.PathValue("name")
		if _, err := fs.Stat(graphics.Social, file); err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=3600")
		http.ServeFileFS(w, r, graphics.Social, file)
	})
	if cache != "" {
		mux.HandleFunc("GET /github.json", githubStats(cache))
	}
	serve := func(path, mime, data string) {
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			body := data
			w.Header().Set("Cache-Control", "no-cache")
			if strings.HasPrefix(path, "/v/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			if strings.HasSuffix(path, "/arc-reactor.js") {
				if path == "/arc-reactor.js" && r.URL.Query().Has("v") {
					version := r.URL.Query().Get("v")
					if strings.ContainsAny(version, "/\\") || version == "" {
						http.NotFound(w, r)
						return
					}
					if version != graphics.Version {
						old, err := graphics.Versions.ReadFile("versions/" + version + "/arc-reactor.js")
						if err != nil {
							http.NotFound(w, r)
							return
						}
						body = string(old)
					}
				}
				w.Header().Set("Access-Control-Allow-Origin", "*")
			}
			w.Header().Set("Content-Type", mime+"; charset=utf-8")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Content-Security-Policy", "default-src 'none'; connect-src 'self' https://*.google-analytics.com https://*.analytics.google.com https://www.googletagmanager.com; img-src 'self' data:; media-src 'self'; style-src 'unsafe-inline'; script-src 'self' 'unsafe-inline' https://www.googletagmanager.com; frame-ancestors 'none'")
			if _, err := io.WriteString(w, body); err != nil {
				log.Print(err)
			}
		})
	}
	serve("/{$}", "text/html", graphics.Demo)
	serve("/arc-reactor.js", "text/javascript", graphics.Module)
	serve("/controls.js", "text/javascript", graphics.Controls)
	serve("/latest/arc-reactor.js", "text/javascript", graphics.Module)
	serve("/healthz", "text/plain", graphics.Version)
	versions, err := graphics.Versions.ReadDir("versions")
	if err != nil {
		panic(err)
	}
	for _, v := range versions {
		data, err := graphics.Versions.ReadFile("versions/" + v.Name() + "/arc-reactor.js")
		if err != nil {
			panic(err)
		}
		serve("/v/"+v.Name()+"/arc-reactor.js", "text/javascript", string(data))
	}
	return mux
}

func main() {
	addr := flag.String("listen", "127.0.0.1:18761", "HTTP listen address")
	cache := flag.String("github-cache", "", "optional path to filtered GitHub star metadata")
	flag.Parse()
	server := http.Server{Addr: *addr, Handler: playground(*cache), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second}
	log.Fatal(server.ListenAndServe())
}
