package runner

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/021flow/arcreactor-core/junit"
	"github.com/021flow/arcreactor-core/store"
	"github.com/021flow/arcreactor-core/internal/wp"
)

// Limits 는 한 번에 받는 크기와 보관 기간이다.
type Limits struct {
	Artifact    int64
	Cache       int64
	CacheQuota  int64
	KeepDefault time.Duration
	KeepMax     time.Duration
}

const (
	maxSummary = 1 << 20
	maxReport  = 64 << 20
	maxCases   = 20_000
	maxNotes   = 50
)

type API struct {
	WP    *wp.DB
	Store *store.Store
	Steps interface {
		StepUUID(context.Context, string) (string, error)
	}
	Limits Limits
}

type handler func(w http.ResponseWriter, r *http.Request, c Caller) error

type httpError struct {
	code int
	msg  string
}

func (e httpError) Error() string { return e.msg }

func fail(code int, format string, a ...any) error { return httpError{code, fmt.Sprintf(format, a...)} }

func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	for pattern, h := range map[string]handler{
		"GET /v1/whoami":             a.whoami,
		"POST /v1/artifacts":         a.uploadArtifact,
		"GET /v1/artifacts":          a.listArtifacts,
		"GET /v1/artifacts/download": a.downloadArtifact,
		"GET /v1/cache":              a.restoreCache,
		"HEAD /v1/cache":             a.probeCache,
		"POST /v1/cache":             a.saveCache,
		"POST /v1/summary":           a.addSummary,
		"POST /v1/annotations":       a.annotate,
		"POST /v1/tests":             a.addTests,
		"POST /v1/outputs":           a.setOutputs,
		"GET /v1/outputs":            a.getOutput,
	} {
		mux.Handle(pattern, a.auth(h))
	}
	return mux
}

func (a *API) auth(h handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := a.caller(r)
		if err == nil {
			err = h(w, r, c)
		}
		var he httpError
		var big *http.MaxBytesError
		switch {
		case err == nil:
		case errors.As(err, &he):
			http.Error(w, he.msg, he.code)
		case errors.Is(err, errDenied):
			http.Error(w, err.Error(), http.StatusForbidden)
		case errors.Is(err, store.ErrNotFound), errors.Is(err, wp.ErrNotFound):
			http.Error(w, "찾을 수 없다", http.StatusNotFound)
		case errors.Is(err, store.ErrTooLarge), errors.As(err, &big):
			http.Error(w, "허용 크기를 넘었다", http.StatusRequestEntityTooLarge)
		default:
			slog.Error("runner API", "path", r.URL.Path, "err", err)
			http.Error(w, "arc-hub 내부 오류", http.StatusInternalServerError)
		}
	})
}

func (a *API) caller(r *http.Request) (Caller, error) {
	uuid, err := a.Steps.StepUUID(r.Context(), r.Header.Get("X-Arc-Container"))
	if err != nil {
		return Caller{}, err
	}
	step, run, err := a.WP.StepByUUID(r.Context(), uuid)
	if errors.Is(err, wp.ErrNotFound) {
		return Caller{}, errDenied
	}
	if err != nil {
		return Caller{}, err
	}
	c := Caller{Run: run, Step: step}
	for _, w := range run.Workflows {
		if w.PID == step.PPID {
			c.Workflow = w
		}
	}
	c.Repo, err = a.WP.Repo(r.Context(), run.RepoID)
	return c, err
}

func (a *API) whoami(w http.ResponseWriter, _ *http.Request, c Caller) error {
	return reply(w, map[string]any{
		"repo": c.Repo.FullName, "run": c.Run.Number, "workflow": c.Workflow.Name, "step": c.Step.Name,
		"event": c.Run.Event, "cache_scope": scopes(c)[0],
	})
}

func reply(w http.ResponseWriter, v any) error {
	w.Header().Set("Content-Type", "application/json")
	return json.NewEncoder(w).Encode(v)
}

// ── 아티팩트 ─────────────────────────────────────────────

var artifactName = regexp.MustCompile(`^[^\x00-\x1f"*/:<>?\\|]{1,128}$`)

func (a *API) uploadArtifact(w http.ResponseWriter, r *http.Request, c Caller) error {
	name := r.URL.Query().Get("name")
	if !artifactName.MatchString(name) || strings.Trim(name, ". ") == "" || !utf8.ValidString(name) {
		return fail(http.StatusBadRequest, "아티팩트 이름에 쓸 수 없는 글자가 있다: %q", name)
	}
	keep := a.Limits.KeepDefault
	if d, err := strconv.Atoi(r.URL.Query().Get("retention")); err == nil && d > 0 {
		keep = min(time.Duration(d)*24*time.Hour, a.Limits.KeepMax)
	}
	art, err := a.Store.SaveArtifact(r.Context(), c.Where(), name, keep, a.Limits.Artifact, r.Body, func(path string) (int, error) {
		z, err := zip.OpenReader(path)
		if err != nil {
			return 0, fail(http.StatusBadRequest, "zip 이 아니다")
		}
		defer z.Close()
		return len(z.File), nil
	})
	if err != nil {
		return err
	}
	return reply(w, art)
}

// visible 은 이 실행과, 재실행이라면 원본 실행의 아티팩트다. 같은 이름은 가까운 실행의 것이 이긴다.
func (a *API) visible(ctx context.Context, c Caller) ([]store.Artifact, error) {
	ids, err := a.WP.Parents(ctx, c.Run.RepoID, c.Run.Number)
	if err != nil {
		return nil, err
	}
	have := map[string]bool{}
	out := []store.Artifact{}
	for _, id := range ids {
		list, err := a.Store.RunArtifacts(ctx, id)
		if err != nil {
			return nil, err
		}
		for _, art := range list {
			if !have[art.Name] {
				have[art.Name] = true
				out = append(out, art)
			}
		}
	}
	return out, nil
}

func (a *API) listArtifacts(w http.ResponseWriter, r *http.Request, c Caller) error {
	list, err := a.visible(r.Context(), c)
	if err != nil {
		return err
	}
	return reply(w, list)
}

func (a *API) downloadArtifact(w http.ResponseWriter, r *http.Request, c Caller) error {
	list, err := a.visible(r.Context(), c)
	if err != nil {
		return err
	}
	for _, art := range list {
		if art.Name == r.URL.Query().Get("name") {
			http.ServeFile(w, r, a.Store.ArtifactPath(art))
			return nil
		}
	}
	return store.ErrNotFound
}

// ── 캐시 ─────────────────────────────────────────────────

var pullRef = regexp.MustCompile(`^refs/(?:pull|merge-requests)/(\d+)/`)

// scopes 는 캐시를 찾는 순서다. 쓰기는 첫 번째에만 한다. PR 은 자기 범위에만 쓰므로 기본 브랜치의 캐시를 바꿀 수 없다.
func scopes(c Caller) []string {
	var out []string
	if m := pullRef.FindStringSubmatch(c.Run.Ref); m != nil {
		out = append(out, "pr-"+m[1])
	} else if strings.HasPrefix(c.Run.Ref, "refs/tags/") {
		out = append(out, strings.TrimPrefix(c.Run.Ref, "refs/"))
	}
	for _, b := range []string{c.Run.Branch, c.Repo.Branch} {
		if s := "heads/" + b; b != "" && (len(out) == 0 || out[len(out)-1] != s) {
			out = append(out, s)
		}
	}
	return out
}

func cacheQuery(r *http.Request) (keys []string, version string, err error) {
	q := r.URL.Query()
	keys, version = q["key"], q.Get("version")
	if len(keys) == 0 || len(keys) > 10 || version == "" || len(version) > 128 {
		return nil, "", fail(http.StatusBadRequest, "key 와 version 이 필요하다")
	}
	for _, k := range keys {
		if k == "" || len(k) > 512 || !utf8.ValidString(k) {
			return nil, "", fail(http.StatusBadRequest, "캐시 키는 1~512자여야 한다")
		}
	}
	return keys, version, nil
}

func (a *API) restoreCache(w http.ResponseWriter, r *http.Request, c Caller) error {
	keys, version, err := cacheQuery(r)
	if err != nil {
		return err
	}
	hit, exact, err := a.Store.FindCache(r.Context(), c.Run.RepoID, scopes(c), keys, version)
	if errors.Is(err, store.ErrNotFound) {
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
	if err != nil {
		return err
	}
	f, err := a.Store.OpenCache(hit)
	if err != nil {
		return err
	}
	defer f.Close()
	w.Header().Set("X-Arc-Key", hit.Key)
	w.Header().Set("X-Arc-Scope", hit.Scope)
	w.Header().Set("X-Arc-Exact", strconv.FormatBool(exact))
	w.Header().Set("Content-Length", strconv.FormatInt(hit.Size, 10))
	_, err = io.Copy(w, f)
	if err != nil {
		slog.Warn("캐시를 보내다 끊겼다", "key", hit.Key, "err", err)
	}
	return nil
}

// probeCache 는 저장 전에 이미 있는지 묻는다. 있으면 묶고 보내는 일을 건너뛴다.
func (a *API) probeCache(w http.ResponseWriter, r *http.Request, c Caller) error {
	keys, version, err := cacheQuery(r)
	if err != nil {
		return err
	}
	if !a.Store.HasCache(r.Context(), c.Run.RepoID, scopes(c)[0], keys[0], version) {
		w.WriteHeader(http.StatusNoContent)
	}
	return nil
}

func (a *API) saveCache(w http.ResponseWriter, r *http.Request, c Caller) error {
	keys, version, err := cacheQuery(r)
	if err != nil {
		return err
	}
	saved, err := a.Store.SaveCache(r.Context(), c.Run.RepoID, scopes(c)[0], keys[0], version, a.Limits.Cache, a.Limits.CacheQuota, r.Body)
	if errors.Is(err, store.ErrExists) {
		return fail(http.StatusConflict, "같은 키의 캐시가 이미 있다")
	}
	if err != nil {
		return err
	}
	return reply(w, saved)
}

// ── 요약·주석·테스트·출력값 ──────────────────────────────

func readText(w http.ResponseWriter, r *http.Request, limit int64) (string, error) {
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
	return strings.ToValidUTF8(string(b), "\uFFFD"), err
}

func (a *API) addSummary(w http.ResponseWriter, r *http.Request, c Caller) error {
	body, err := readText(w, r, maxSummary)
	if err != nil {
		return err
	}
	if strings.TrimSpace(body) == "" {
		return nil
	}
	return a.Store.AddSummary(r.Context(), c.Where(), body, maxSummary)
}

func (a *API) annotate(w http.ResponseWriter, r *http.Request, c Caller) error {
	var list []store.Annotation
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxSummary)).Decode(&list); err != nil {
		return fail(http.StatusBadRequest, "잘못된 주석: %s", err)
	}
	for i, n := range list {
		if n.Level != "error" && n.Level != "warning" && n.Level != "notice" {
			return fail(http.StatusBadRequest, "level 은 error·warning·notice 중 하나다: %q", n.Level)
		}
		if strings.TrimSpace(n.Message) == "" {
			return fail(http.StatusBadRequest, "주석 내용이 비었다")
		}
		list[i].LogLine = 0
	}
	return a.Store.AddAnnotations(r.Context(), c.Where(), list, maxNotes)
}

func (a *API) addTests(w http.ResponseWriter, r *http.Request, c Caller) error {
	cases, err := junit.Parse(http.MaxBytesReader(w, r.Body, maxReport), maxCases)
	if err != nil {
		return fail(http.StatusBadRequest, "테스트 결과를 읽을 수 없다: %s", err)
	}
	name := r.URL.Query().Get("name")
	if name == "" {
		name = c.Step.Name
	}
	res, err := a.Store.AddTests(r.Context(), c.Where(), name, cases)
	if err != nil {
		return err
	}
	return reply(w, res)
}

var outputKey = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]{0,127}$`)

func (a *API) setOutputs(w http.ResponseWriter, r *http.Request, c Caller) error {
	var values map[string]string
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxSummary)).Decode(&values); err != nil {
		return fail(http.StatusBadRequest, "잘못된 출력값: %s", err)
	}
	for k := range values {
		if !outputKey.MatchString(k) {
			return fail(http.StatusBadRequest, "출력값 이름에 쓸 수 없는 글자가 있다: %q", k)
		}
	}
	return a.Store.SetOutputs(r.Context(), c.Where(), values)
}

func (a *API) getOutput(w http.ResponseWriter, r *http.Request, c Caller) error {
	workflow := r.URL.Query().Get("workflow")
	if workflow == "" {
		workflow = c.Workflow.Name
	}
	ids, err := a.WP.Parents(r.Context(), c.Run.RepoID, c.Run.Number)
	if err != nil {
		return err
	}
	v, err := a.Store.Output(r.Context(), ids, workflow, r.URL.Query().Get("key"))
	if err != nil {
		return err
	}
	_, err = io.WriteString(w, v)
	return err
}
