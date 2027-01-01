package runner

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/021flow/arcreactor-core/store"
	"github.com/021flow/arcreactor-core/internal/wp"
	"github.com/021flow/arcreactor-core/internal/wptest"
)

// steps 는 컨테이너 ID 대신 단계 UUID 를 바로 받는다.
type steps struct{}

func (steps) StepUUID(_ context.Context, id string) (string, error) {
	if id == "" {
		return "", errDenied
	}
	return id, nil
}

func setup(t *testing.T) (*API, func(step, method, path, body string) (int, string)) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	api := &API{WP: wptest.New(t, wptest.Fixture...), Store: st, Steps: steps{}, Limits: Limits{
		Artifact: 1 << 20, Cache: 1 << 20, CacheQuota: 1 << 20, KeepDefault: 24 * time.Hour, KeepMax: 48 * time.Hour}}
	h := api.Handler()
	return api, func(step, method, path, body string) (int, string) {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("X-Arc-Container", step)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code, w.Body.String()
	}
}

func zipped(name, body string) string {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	f, _ := z.Create(name)
	_, _ = io.WriteString(f, body)
	_ = z.Close()
	return b.String()
}

func TestOnlyKnownStepsGetIn(t *testing.T) {
	_, call := setup(t)
	for _, who := range []string{"", "u-unknown"} {
		if code, _ := call(who, "GET", "/v1/whoami", ""); code != http.StatusForbidden {
			t.Errorf("%q: %d", who, code)
		}
	}
	if code, body := call("u-t22", "GET", "/v1/whoami", ""); code != 200 || !strings.Contains(body, `"workflow":"test"`) || !strings.Contains(body, `"cache_scope":"pr-83"`) {
		t.Errorf("%d %s", code, body)
	}
}

func TestArtifactsAreInheritedByRerun(t *testing.T) {
	_, call := setup(t)
	if code, body := call("u-t20", "POST", "/v1/artifacts?name=dist&retention=999", zipped("a.txt", "원본")); code != 200 {
		t.Fatalf("%d %s", code, body)
	}
	if code, body := call("u-live", "GET", "/v1/artifacts/download?name=dist", ""); code != 200 || !strings.Contains(body, "a.txt") {
		t.Errorf("재실행은 원본의 아티팩트를 봐야 한다: %d", code)
	}
	if code, _ := call("u-lint", "GET", "/v1/artifacts/download?name=dist", ""); code != http.StatusNotFound {
		t.Errorf("다른 실행의 아티팩트가 보였다: %d", code)
	}
	for _, name := range []string{"", "..", "a/b", "a\\b", "a\x00"} {
		if code, _ := call("u-t20", "POST", "/v1/artifacts?name="+url.QueryEscape(name), zipped("a", "")); code != http.StatusBadRequest {
			t.Errorf("이름 %q: %d", name, code)
		}
	}
	if code, _ := call("u-t20", "POST", "/v1/artifacts?name=x", "zip 아님"); code != http.StatusBadRequest {
		t.Errorf("zip 이 아닌 것: %d", code)
	}
}

func TestPullRequestCannotWriteMainCache(t *testing.T) {
	_, call := setup(t)
	if code, b := call("u-t22", "POST", "/v1/cache?key=k&version=v", "pr 것"); code != 200 {
		t.Fatalf("%d %s", code, b)
	}
	if code, _ := call("u-lint", "GET", "/v1/cache?key=k&version=v", ""); code != http.StatusNoContent {
		t.Errorf("PR 이 저장한 캐시를 main 이 읽었다: %d", code)
	}
	call("u-lint", "POST", "/v1/cache?key=base&version=v", "main 것")
	if code, body := call("u-t22", "GET", "/v1/cache?key=base&version=v", ""); code != 200 || body != "main 것" {
		t.Errorf("PR 은 대상 브랜치의 캐시를 읽을 수 있어야 한다: %d %s", code, body)
	}
	if code, _ := call("u-t22", "POST", "/v1/cache?key=k&version=v", "다시"); code != http.StatusConflict {
		t.Errorf("%d", code)
	}
	if code, _ := call("u-t22", "HEAD", "/v1/cache?key=k&version=v", ""); code != 200 {
		t.Errorf("있는 캐시 확인: %d", code)
	}
}

func TestScopes(t *testing.T) {
	for ref, want := range map[string][]string{
		"refs/heads/dev":    {"heads/dev", "heads/main"},
		"refs/heads/main":   {"heads/main"},
		"refs/pull/5/merge": {"pr-5", "heads/dev", "heads/main"},
		"refs/tags/v1":      {"tags/v1", "heads/dev", "heads/main"},
	} {
		c := Caller{Run: wp.Run{Ref: ref, Branch: "dev"}, Repo: wp.Repo{Branch: "main"}}
		if ref == "refs/heads/main" {
			c.Run.Branch = "main"
		}
		if got := scopes(c); !slices.Equal(got, want) {
			t.Errorf("%s: %v", ref, got)
		}
	}
}

func TestReportsAndOutputs(t *testing.T) {
	api, call := setup(t)
	for _, c := range []struct {
		path, body string
		want       int
	}{
		{"/v1/summary", "# 결과", 200},
		{"/v1/summary", strings.Repeat("a", maxSummary+1), http.StatusRequestEntityTooLarge},
		{"/v1/annotations", `[{"level":"error","message":"x","path":"a.ts","line":3,"log_line":99}]`, 200},
		{"/v1/annotations", `[{"level":"fatal","message":"x"}]`, http.StatusBadRequest},
		{"/v1/tests", `<testsuite name="s"><testcase name="a"/></testsuite>`, 200},
		{"/v1/tests", `아님`, http.StatusBadRequest},
		{"/v1/outputs", `{"tag":"v1"}`, 200},
		{"/v1/outputs", `{"a b":"v1"}`, http.StatusBadRequest},
	} {
		if code, body := call("u-t22", "POST", c.path, c.body); code != c.want {
			t.Errorf("%s: %d %s", c.path, code, body)
		}
	}
	if _, v := call("u-live", "GET", "/v1/outputs?workflow=test&key=tag", ""); v != "v1" {
		t.Errorf("재실행에서 본 출력값 %q", v)
	}
	if n, _ := api.Store.Annotations(context.Background(), 11); len(n) != 1 || n[0].LogLine != 0 || n[0].Step != "unit" {
		t.Errorf("%+v", n)
	}
}

func TestDockerIdentity(t *testing.T) {
	good, stopped, plain := strings.Repeat("a", 64), strings.Repeat("b", 64), strings.Repeat("c", 64)
	sock := filepath.Join(t.TempDir(), "d.sock")
	l, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch id := strings.Split(r.URL.Path, "/")[2]; id {
		case good:
			_, _ = io.WriteString(w, `{"Id":"`+id+`","State":{"Running":true},"Config":{"Labels":{"wp_uuid":"u-1"}}}`)
		case stopped:
			_, _ = io.WriteString(w, `{"Id":"`+id+`","State":{"Running":false},"Config":{"Labels":{"wp_uuid":"u-2"}}}`)
		case plain:
			_, _ = io.WriteString(w, `{"Id":"`+id+`","State":{"Running":true},"Config":{"Labels":{}}}`)
		default:
			http.NotFound(w, r)
		}
	})}
	go srv.Serve(l) //nolint:errcheck
	defer srv.Close()
	d := NewDocker(sock)
	if u, err := d.StepUUID(context.Background(), good); u != "u-1" || err != nil {
		t.Errorf("%q %v", u, err)
	}
	for _, id := range []string{"", good[:12], "wp_u-1", good + "/../x", stopped, plain, strings.Repeat("d", 64)} {
		if _, err := d.StepUUID(context.Background(), id); err == nil {
			t.Errorf("%q 가 통했다", id)
		}
	}
}
