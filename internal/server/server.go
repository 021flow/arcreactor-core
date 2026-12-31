// Package server 는 브라우저가 만나는 앞단이다. 새 화면(web/)을 내보내고, Woodpecker API 는 그대로 넘기고,
// Woodpecker 에 없는 기능은 /arc/api 로 제공한다.
package server

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"mime"
	"net/http"
	"net/http/httputil"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/021flow/arcreactor_core/ext"
	"github.com/021flow/arcreactor_core/store"
	"github.com/021flow/arcreactor_core/internal/wp"
)

type Server struct {
	Upstream *url.URL
	WP       *wp.DB
	Store    *store.Store
	Ext      *ext.Extension
	Web      fs.FS
	Version  string

	auth   *auth
	assets map[string]asset
	index  asset
}

type asset struct {
	body, gz []byte
	mime     string
}

// csp 는 화면이 자기 서버하고만 통신하게 묶는다. 사용자 얼굴 그림만 밖(GitHub)에서 받는다.
const csp = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: https:; " +
	"font-src 'self' data:; connect-src 'self'; frame-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

func (s *Server) Handler() (http.Handler, error) {
	if err := s.loadAssets(); err != nil {
		return nil, err
	}
	s.auth = newAuth(s.Upstream)
	pass := s.proxy()
	proxy := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pass.ServeHTTP(w, r)
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.URL.Path != "/api/hook" {
			s.auth.forget()
		}
	})

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	for _, p := range []string{"/api/", "/authorize", "/logout", "/web-config.js", "/version", "/metrics", "/swagger/"} {
		mux.Handle(p, proxy)
	}
	s.routes(mux)
	mux.HandleFunc("GET /arc/files/{token}/{path...}", s.artifactFile)
	mux.Handle("/arc/", http.NotFoundHandler())
	mux.HandleFunc("/", s.page)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("X-Frame-Options", "DENY")
		mux.ServeHTTP(w, r)
	}), nil
}

// proxy 는 Woodpecker 로 그대로 넘긴다. 앞단(cloudflared)이 알려 준 원래 주소 정보도 유지해야
// 로그인 쿠키에 Secure 가 붙는다.
func (s *Server) proxy() http.Handler {
	return &httputil.ReverseProxy{
		FlushInterval: -1, // 실시간 로그(SSE)를 모으지 않고 바로 보낸다
		Rewrite: func(p *httputil.ProxyRequest) {
			p.SetURL(s.Upstream)
			p.Out.Host = p.In.Host
			for _, k := range []string{"X-Forwarded-For", "X-Forwarded-Proto", "X-Forwarded-Host"} {
				if v := p.In.Header.Values(k); len(v) > 0 {
					p.Out.Header[k] = v
				}
			}
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			if !errors.Is(err, context.Canceled) {
				slog.Warn("Woodpecker 에 연결할 수 없다", "path", r.URL.Path, "err", err)
			}
			http.Error(w, "CI 서버에 연결할 수 없습니다", http.StatusBadGateway)
		},
	}
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := errors.Join(s.WP.Ping(ctx), s.Store.Ping(ctx), s.auth.ping(ctx)); err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) loadAssets() error {
	s.assets = map[string]asset{}
	return fs.WalkDir(s.Web, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		body, err := fs.ReadFile(s.Web, name)
		if err != nil {
			return err
		}
		a := asset{body: body, mime: mime.TypeByExtension(path.Ext(name))}
		if a.mime == "" {
			a.mime = "application/octet-stream"
		}
		if strings.HasPrefix(a.mime, "text/") || strings.Contains(a.mime, "javascript") || strings.Contains(a.mime, "svg") || strings.Contains(a.mime, "json") {
			var b bytes.Buffer
			z, _ := gzip.NewWriterLevel(&b, gzip.BestCompression)
			_, _ = z.Write(body)
			_ = z.Close()
			if b.Len() < len(body) {
				a.gz = b.Bytes()
			}
		}
		if name == "index.html" {
			s.index = a
		} else {
			s.assets["/"+name] = a
		}
		return nil
	})
}

func (s *Server) page(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "허용하지 않는 방식입니다", http.StatusMethodNotAllowed)
		return
	}
	a, ok := s.assets[r.URL.Path]
	switch {
	case ok && strings.HasPrefix(r.URL.Path, "/assets/"):
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable") // 파일 이름에 내용 해시가 있다
	case ok:
		w.Header().Set("Cache-Control", "public, max-age=3600")
	case strings.HasPrefix(r.URL.Path, "/assets/"):
		http.NotFound(w, r)
		return
	default:
		a = s.index
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Content-Security-Policy", csp)
	}
	w.Header().Set("Content-Type", a.mime)
	w.Header().Add("Vary", "Accept-Encoding")
	body := a.body
	if a.gz != nil && strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		w.Header().Set("Content-Encoding", "gzip")
		body = a.gz
	}
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(body))
}

func reply(w http.ResponseWriter, v any) error {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	return json.NewEncoder(w).Encode(v)
}
