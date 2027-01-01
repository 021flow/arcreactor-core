package server

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/021flow/arcreactor-core/ext"
	"github.com/021flow/arcreactor-core/store"
	"github.com/021flow/arcreactor-core/internal/wptest"
)

type env struct {
	*httptest.Server
	st     *store.Store
	reruns []string
	active string // /api/user/repos 의 답
}

// 가짜 Woodpecker: 쿠키 owner 는 1번 저장소에 쓸 수 있고, viewer 는 읽기만 한다.
func setup(t *testing.T) *env {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	e := &env{st: st, active: `[{"id":1}]`}
	x := &ext.Extension{Store: st, Library: func(string) ([]byte, error) { return nil, io.EOF }}
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		who := ""
		if c, err := r.Cookie("user_sess"); err == nil {
			who = c.Value
		}
		send := func(v string) { w.Header().Set("Content-Type", "application/json"); _, _ = io.WriteString(w, v) }
		switch p := r.URL.Path; {
		case p == "/healthz":
			w.WriteHeader(http.StatusNoContent)
		case p == "/web-config.js":
			_, _ = io.WriteString(w, "proto="+r.Header.Get("X-Forwarded-Proto")+" host="+r.Host)
		case p == "/api/repos/3/permissions": // 공개 저장소
			send(`{"pull":true}`)
		case who == "":
			w.WriteHeader(http.StatusUnauthorized)
		case p == "/api/user":
			send(`{"id":1,"login":"` + who + `"}`)
		case p == "/api/user/repos":
			send(e.active)
		case p == "/api/repos" && r.Method == http.MethodPost: // 저장소 켜기
			e.active = `[{"id":1},{"id":2}]`
			send(`{"id":2}`)
		case p == "/api/repos/1/permissions" && who == "owner":
			send(`{"pull":true,"push":true,"admin":true}`)
		case p == "/api/repos/1/permissions":
			send(`{"pull":true}`)
		case p == "/api/repos/1/workflows":
			send(`[{"name":"deploy"},{"name":"check","depends_on":["deploy"]}]`)
		case r.Method == http.MethodPost && strings.HasPrefix(p, "/api/repos/1/pipelines/"):
			body, _ := json.Marshal(map[string]any{"repo": map[string]any{"id": 1}, "pipeline": map[string]any{"number": 2}, "restart": true,
				"configuration": []ext.File{{Name: "check", Data: "steps: []\n"}, {Name: "test", Data: "matrix: {NODE: [20, 22]}\n"}, {Name: "deploy", Data: "depends_on: [test]\n"}}})
			rec := httptest.NewRecorder()
			x.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body)))
			e.reruns = append(e.reruns, r.Header.Get("X-CSRF-TOKEN")+" "+rec.Body.String())
			send(`{"number":4}`)
		default:
			w.WriteHeader(http.StatusForbidden)
		}
	}))
	t.Cleanup(up.Close)
	u, _ := url.Parse(up.URL)
	s := &Server{Upstream: u, WP: wptest.New(t, wptest.Fixture...), Store: st, Ext: x,
		Web: fstest.MapFS{"index.html": {Data: []byte("<!doctype html>앱")}, "assets/a.js": {Data: []byte(strings.Repeat("let a;", 100))}}}
	h, err := s.Handler()
	if err != nil {
		t.Fatal(err)
	}
	e.Server = httptest.NewServer(h)
	t.Cleanup(e.Close)
	return e
}

func (e *env) do(t *testing.T, who, method, path, body string, head ...string) (*http.Response, string) {
	t.Helper()
	r, err := http.NewRequest(method, e.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if who != "" {
		r.Header.Set("Cookie", "user_sess="+who)
	}
	for i := 0; i < len(head); i += 2 {
		r.Header.Set(head[i], head[i+1])
	}
	res, err := http.DefaultTransport.RoundTrip(r)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res, string(b)
}

func TestAccess(t *testing.T) {
	e := setup(t)
	csrf := []string{"X-CSRF-TOKEN", "t"}
	for _, c := range []struct {
		who, method, path string
		head              []string
		want              int
	}{
		{"", "GET", "/arc/api/overview", nil, 401},
		{"", "GET", "/arc/api/repos/1/runs", nil, 404},
		{"owner", "GET", "/arc/api/repos/1/runs", nil, 200},
		{"viewer", "GET", "/arc/api/repos/1/runs", nil, 200},
		{"viewer", "GET", "/arc/api/repos/2/runs", nil, 404},
		{"viewer", "GET", "/arc/api/repos/1/dispatch", nil, 403},
		{"viewer", "DELETE", "/arc/api/repos/1/caches/1", csrf, 403},
		{"owner", "DELETE", "/arc/api/repos/1/caches/1", nil, 403}, // CSRF 헤더가 없다
		{"owner", "DELETE", "/arc/api/repos/1/caches/1", []string{"X-CSRF-TOKEN", "t", "Sec-Fetch-Site", "cross-site"}, 403},
		{"owner", "DELETE", "/arc/api/repos/1/caches/1", csrf, 404},
		{"owner", "GET", "/arc/api/repos/x/runs", nil, 400},
		{"owner", "GET", "/arc/none", nil, 404},
		{"", "GET", "/arc/api/repos/3/runs", nil, 200},
		{"", "GET", "/arc/api/repos/3/caches", nil, 401},
		{"", "GET", "/arc/api/repos/3/artifacts/1/download", nil, 401},
		{"viewer", "GET", "/arc/api/repos/3/caches", nil, 200},
	} {
		if res, body := e.do(t, c.who, c.method, c.path, "", c.head...); res.StatusCode != c.want {
			t.Errorf("%s %s %s: %d %s", c.who, c.method, c.path, res.StatusCode, body)
		}
	}
}

// 저장소를 켜면 홈에 바로 보여야 한다. 기억해 둔 목록이 남아 있으면 안 된다.
func TestActivatedRepoShowsUpAtOnce(t *testing.T) {
	e := setup(t)
	if _, body := e.do(t, "owner", "GET", "/arc/api/overview", ""); strings.Contains(body, "acme/other") {
		t.Fatalf("아직 켜지 않은 저장소가 보인다: %s", body)
	}
	if res, body := e.do(t, "owner", "POST", "/api/repos?forge_remote_id=2", ""); res.StatusCode != 200 {
		t.Fatalf("%d %s", res.StatusCode, body)
	}
	if _, body := e.do(t, "owner", "GET", "/arc/api/overview", ""); !strings.Contains(body, "acme/other") {
		t.Errorf("켠 저장소가 바로 보이지 않는다: %s", body)
	}
}

func TestPagesAndProxy(t *testing.T) {
	e := setup(t)
	for _, p := range []string{"/", "/repos/1/pipeline/3", "/login"} {
		if res, body := e.do(t, "", "GET", p, ""); res.StatusCode != 200 || !strings.Contains(body, "앱") || res.Header.Get("Content-Security-Policy") == "" {
			t.Errorf("%s: %d %s", p, res.StatusCode, body)
		}
	}
	if res, _ := e.do(t, "", "GET", "/assets/a.js", "", "Accept-Encoding", "gzip"); res.Header.Get("Content-Encoding") != "gzip" || !strings.Contains(res.Header.Get("Cache-Control"), "immutable") {
		t.Errorf("%v", res.Header)
	}
	if res, _ := e.do(t, "", "GET", "/assets/none.js", ""); res.StatusCode != 404 {
		t.Errorf("없는 자산: %d", res.StatusCode)
	}
	if _, body := e.do(t, "", "GET", "/web-config.js", "", "X-Forwarded-Proto", "https"); !strings.HasPrefix(body, "proto=https host=127.0.0.1") {
		t.Errorf("앞단의 정보가 전달돼야 한다: %s", body)
	}
	if res, _ := e.do(t, "", "GET", "/healthz", ""); res.StatusCode != 204 {
		t.Errorf("healthz %d", res.StatusCode)
	}
}

func TestRunsAndDetail(t *testing.T) {
	e := setup(t)
	var list struct {
		Total int
		Runs  []struct{ Number int }
	}
	_, body := e.do(t, "owner", "GET", "/arc/api/repos/1/runs?status=failure&workflow=test", "")
	if err := json.Unmarshal([]byte(body), &list); err != nil || list.Total != 1 || list.Runs[0].Number != 2 {
		t.Errorf("%s", body)
	}
	_, body = e.do(t, "owner", "GET", "/arc/api/runs?repo=2", "")
	if !strings.Contains(body, `"total":0`) {
		t.Errorf("볼 수 없는 저장소: %s", body)
	}
	var d struct {
		Attempts []struct{ Number int }
		Expected map[string]int
		Agents   map[string]string
	}
	_, body = e.do(t, "owner", "GET", "/arc/api/repos/1/runs/2", "")
	if err := json.Unmarshal([]byte(body), &d); err != nil || len(d.Attempts) != 2 || d.Expected["check"] != 100 || d.Agents["1"] != "linux" {
		t.Errorf("%s", body)
	}
	_, body = e.do(t, "viewer", "GET", "/arc/api/runners", "")
	if strings.Contains(body, "비밀토큰") || !strings.Contains(body, `"number":3`) {
		t.Errorf("%s", body)
	}
	for _, p := range []string{"/arc/api/overview", "/arc/api/repos/1/facets", "/arc/api/repos/1/workflows", "/arc/api/repos/1/insights?tz=Asia/Seoul", "/arc/api/repos/1/deployments", "/arc/api/repos/1/tests", "/arc/api/repos/1/caches", "/arc/api/repos/1/artifacts"} {
		if res, body := e.do(t, "viewer", "GET", p, ""); res.StatusCode != 200 || strings.Contains(body, ":null") {
			t.Errorf("%s: %d %s", p, res.StatusCode, body)
		}
	}
	res, body := e.do(t, "viewer", "GET", "/arc/api/repos/1/runs/2/logs.zip", "")
	z, err := zip.NewReader(strings.NewReader(body), int64(len(body)))
	if err != nil || res.Header.Get("Content-Disposition") != "attachment; filename=app-2-logs.zip" || len(z.File) != 2 {
		t.Errorf("로그 묶음 %v %v", err, res.Header)
	}
}

func TestRerun(t *testing.T) {
	e := setup(t)
	post := func(who, body string) int {
		res, _ := e.do(t, who, "POST", "/arc/api/repos/1/runs/2/rerun", body, "X-CSRF-TOKEN", "tok")
		return res.StatusCode
	}
	if c := post("viewer", `{"failed":true}`); c != 403 {
		t.Errorf("읽기 권한으로 재실행: %d", c)
	}
	if c := post("owner", `{"failed":true}`); c != 200 || len(e.reruns) != 1 {
		t.Fatalf("%d %v", c, e.reruns)
	}
	got := e.reruns[0]
	// check 와 NODE=20 은 성공했으니 빠지고, 실패한 NODE=22 와 건너뛴 deploy 만 남는다.
	if !strings.HasPrefix(got, "tok ") || strings.Contains(got, `"check"`) || strings.Contains(got, `"20\"`) || !strings.Contains(got, `22`) || !strings.Contains(got, `"deploy"`) {
		t.Errorf("%s", got)
	}
	if c := post("owner", `{"workflow":2}`); c != 200 || !strings.Contains(e.reruns[1], `20`) || !strings.Contains(e.reruns[1], `"deploy"`) {
		t.Errorf("고른 것과 그 뒤의 것: %d %v", c, e.reruns)
	}
	if c := post("owner", `{}`); c != 200 || strings.TrimSpace(e.reruns[2]) != "tok" {
		t.Errorf("전체 재실행은 설정을 건드리지 않는다: %d %q", c, e.reruns[2])
	}
	if c := post("owner", `{"workflow":77}`); c != 409 {
		t.Errorf("없는 워크플로: %d", c)
	}
}

func TestArtifactFilesAreIsolated(t *testing.T) {
	e := setup(t)
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for n, v := range map[string]string{"index.html": "<script>1</script>", "data/한글.json": "{}", "x.xml": "<a/>"} {
		f, _ := z.Create(n)
		_, _ = io.WriteString(f, v)
	}
	_ = z.Close()
	a, err := e.st.SaveArtifact(context.Background(), store.Where{RepoID: 1, PipelineID: 11, Number: 2}, "보고서", time.Hour, 1<<20, &b, func(string) (int, error) { return 3, nil })
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != 1 {
		t.Fatal(a.ID)
	}
	_, body := e.do(t, "viewer", "GET", "/arc/api/repos/1/artifacts/1/files", "")
	var d struct {
		Base  string
		Files []struct{ Name string }
	}
	if err := json.Unmarshal([]byte(body), &d); err != nil || len(d.Files) != 3 {
		t.Fatalf("%s", body)
	}
	res, body := e.do(t, "", "GET", d.Base, "")
	csp := res.Header.Get("Content-Security-Policy")
	if res.StatusCode != 200 || body != "<script>1</script>" || !strings.HasPrefix(csp, "sandbox") || strings.Contains(csp, "allow-same-origin") {
		t.Errorf("%d %s %s", res.StatusCode, csp, body)
	}
	if res, body := e.do(t, "", "GET", d.Base+"data/"+url.PathEscape("한글.json"), ""); res.StatusCode != 200 || body != "{}" {
		t.Errorf("한글 파일: %d %s", res.StatusCode, body)
	}
	if res, _ := e.do(t, "", "GET", d.Base+"../../../etc/passwd", ""); res.StatusCode == 200 {
		t.Error("바깥 파일이 열렸다")
	}
	if res, _ := e.do(t, "owner", "GET", "/arc/files/1.99999999999.AAAA/index.html", ""); res.StatusCode != 403 {
		t.Errorf("가짜 주소표: %d", res.StatusCode)
	}
	if res, _ := e.do(t, "viewer", "GET", "/arc/api/repos/1/artifacts/1/download", ""); res.StatusCode != 200 || res.Header.Get("Content-Type") != "application/zip" {
		t.Errorf("내려받기 %d %v", res.StatusCode, res.Header)
	}
}
