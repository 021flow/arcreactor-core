package server

import (
	"archive/zip"
	"io"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/021flow/arcreactor-core/store"
)

func disposition(name string) string {
	return mime.FormatMediaType("attachment", map[string]string{"filename": name})
}

func (s *Server) artifacts(w http.ResponseWriter, r *http.Request, c scope) error {
	limit := atoi(r.URL.Query().Get("limit"), 30, 1, 100)
	page := atoi(r.URL.Query().Get("page"), 1, 1, 100000)
	l, total, size, err := s.Store.Artifacts(r.Context(), c.repo.ID, limit, (page-1)*limit)
	if err != nil {
		return err
	}
	return reply(w, map[string]any{"artifacts": l, "total": total, "used": size})
}

func (s *Server) artifact(r *http.Request, c scope) (store.Artifact, error) {
	id, err := number(r, "id")
	if err != nil {
		return store.Artifact{}, err
	}
	a, err := s.Store.Artifact(r.Context(), id)
	if err == nil && a.RepoID != c.repo.ID {
		err = store.ErrNotFound
	}
	return a, err
}

func (s *Server) deleteArtifact(w http.ResponseWriter, r *http.Request, c scope) error {
	a, err := s.artifact(r, c)
	if err != nil {
		return err
	}
	if err := s.Store.DeleteArtifact(r.Context(), a); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) downloadArtifact(w http.ResponseWriter, r *http.Request, c scope) error {
	a, err := s.artifact(r, c)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", disposition(a.Name+".zip"))
	http.ServeFile(w, r, s.Store.ArtifactPath(a))
	return nil
}

// artifactFiles 는 안에 든 파일 목록과, 파일을 바로 열어 볼 수 있는 한 시간짜리 주소를 준다.
func (s *Server) artifactFiles(w http.ResponseWriter, r *http.Request, c scope) error {
	a, err := s.artifact(r, c)
	if err != nil {
		return err
	}
	z, err := zip.OpenReader(s.Store.ArtifactPath(a))
	if err != nil {
		return err
	}
	defer z.Close()
	type file struct {
		Name string `json:"name"`
		Size uint64 `json:"size"`
	}
	files := []file{}
	for _, f := range z.File {
		if len(files) < 5000 && !strings.HasSuffix(f.Name, "/") {
			files = append(files, file{f.Name, f.UncompressedSize64})
		}
	}
	return reply(w, map[string]any{"artifact": a, "files": files, "base": "/arc/files/" + s.Store.SignArtifact(a.ID, time.Hour) + "/"})
}

// artifactFile 은 아티팩트 안의 파일 하나를 연다. CI 가 만든 HTML 이 관리자 화면의 권한을 쓰지 못하도록
// sandbox 로 출처를 떼어 낸다(allow-same-origin 을 주지 않는다). 그래서 쿠키 대신 주소표로 확인한다.
func (s *Server) artifactFile(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Security-Policy", "sandbox allow-scripts allow-popups allow-downloads")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cache-Control", "private, max-age=600")
	h.Set("Access-Control-Allow-Origin", "*") // 떼어 낸 출처에서 자기 파일을 읽을 수 있게 한다. 주소표가 곧 권한이다
	h.Del("X-Frame-Options")
	id, ok := s.Store.VerifyArtifact(r.PathValue("token"))
	if !ok {
		http.Error(w, "주소가 만료됐습니다. 아티팩트 화면에서 다시 열어 주세요.", http.StatusForbidden)
		return
	}
	a, err := s.Store.Artifact(r.Context(), id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	z, err := zip.OpenReader(s.Store.ArtifactPath(a))
	if err != nil {
		http.Error(w, "아티팩트를 열 수 없습니다", http.StatusInternalServerError)
		return
	}
	defer z.Close()
	name := r.PathValue("path")
	if name == "" || strings.HasSuffix(name, "/") {
		name += "index.html"
	}
	for _, f := range z.File {
		if f.Name != name {
			continue
		}
		typ := mime.TypeByExtension(strings.ToLower(path.Ext(name)))
		if typ == "" || strings.HasPrefix(typ, "application/xml") {
			typ = "text/plain; charset=utf-8"
		}
		h.Set("Content-Type", typ)
		h.Set("Content-Length", strconv.FormatUint(f.UncompressedSize64, 10))
		in, err := f.Open()
		if err != nil {
			http.Error(w, "파일을 읽을 수 없습니다", http.StatusInternalServerError)
			return
		}
		defer in.Close()
		_, _ = io.Copy(w, in) //nolint:gosec // 크기는 올릴 때 제한한다
		return
	}
	http.NotFound(w, r)
}
