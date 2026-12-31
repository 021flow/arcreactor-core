package server

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/021flow/arcreactor_core/ext"
	"github.com/021flow/arcreactor_core/store"
	"github.com/021flow/arcreactor_core/internal/wp"
)

// scope 는 저장소 하나에 대한 요청이다.
type scope struct {
	repo wp.Repo
	perm perm
}

type httpError struct {
	code int
	msg  string
}

func (e httpError) Error() string { return e.msg }

func (s *Server) routes(mux *http.ServeMux) {
	read := func(pattern string, h func(http.ResponseWriter, *http.Request, scope) error) {
		mux.HandleFunc(pattern, s.wrap(s.inRepo(h, func(perm) bool { return true })))
	}
	write := func(pattern string, h func(http.ResponseWriter, *http.Request, scope) error) {
		mux.HandleFunc(pattern, s.wrap(s.inRepo(h, func(p perm) bool { return p.Push || p.Admin })))
	}
	// 공개 저장소라도 산출물은 로그인한 사람만 받는다.
	member := func(pattern string, h func(http.ResponseWriter, *http.Request, scope) error) {
		read(pattern, func(w http.ResponseWriter, r *http.Request, c scope) error {
			if _, err := s.auth.user(r); err != nil {
				return err
			}
			return h(w, r, c)
		})
	}
	mux.HandleFunc("GET /arc/api/overview", s.wrap(s.overview))
	mux.HandleFunc("GET /arc/api/runs", s.wrap(s.allRuns))
	mux.HandleFunc("GET /arc/api/runners", s.wrap(s.runners))

	read("GET /arc/api/repos/{repo}/runs", s.repoRuns)
	read("GET /arc/api/repos/{repo}/facets", s.facets)
	read("GET /arc/api/repos/{repo}/workflows", s.workflows)
	write("PUT /arc/api/repos/{repo}/workflows/{name}", s.toggleWorkflow)
	write("GET /arc/api/repos/{repo}/dispatch", s.dispatch)
	read("GET /arc/api/repos/{repo}/runs/{number}", s.runDetail)
	write("POST /arc/api/repos/{repo}/runs/{number}/rerun", s.rerun)
	read("GET /arc/api/repos/{repo}/runs/{number}/logs.zip", s.runLogs)
	read("GET /arc/api/repos/{repo}/insights", s.insights)
	read("GET /arc/api/repos/{repo}/deployments", s.deployments)
	read("GET /arc/api/repos/{repo}/tests", s.tests)
	member("GET /arc/api/repos/{repo}/caches", s.caches)
	write("DELETE /arc/api/repos/{repo}/caches/{id}", s.deleteCache)
	read("GET /arc/api/repos/{repo}/artifacts", s.artifacts)
	write("DELETE /arc/api/repos/{repo}/artifacts/{id}", s.deleteArtifact)
	member("GET /arc/api/repos/{repo}/artifacts/{id}/download", s.downloadArtifact)
	member("GET /arc/api/repos/{repo}/artifacts/{id}/files", s.artifactFiles)
}

func (s *Server) wrap(h func(http.ResponseWriter, *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := h(w, r)
		var he httpError
		switch {
		case err == nil:
		case errors.As(err, &he):
			http.Error(w, he.msg, he.code)
		case errors.Is(err, errLogin):
			http.Error(w, err.Error(), http.StatusUnauthorized)
		case errors.Is(err, errAccess):
			http.Error(w, err.Error(), http.StatusNotFound)
		case errors.Is(err, wp.ErrNotFound), errors.Is(err, store.ErrNotFound):
			http.Error(w, "찾을 수 없습니다", http.StatusNotFound)
		case r.Context().Err() != nil:
		default:
			slog.Error("arc API", "path", r.URL.Path, "err", err)
			http.Error(w, "내부 오류가 났습니다", http.StatusInternalServerError)
		}
	}
}

func (s *Server) inRepo(h func(http.ResponseWriter, *http.Request, scope) error, allowed func(perm) bool) func(http.ResponseWriter, *http.Request) error {
	return func(w http.ResponseWriter, r *http.Request) error {
		id, err := number(r, "repo")
		if err != nil {
			return err
		}
		if r.Method != http.MethodGet {
			// 쿠키만으로 다른 사이트가 요청을 만들 수 없게, 화면만 붙일 수 있는 헤더를 요구한다.
			site := r.Header.Get("Sec-Fetch-Site")
			if r.Header.Get("X-CSRF-TOKEN") == "" && r.Header.Get("Authorization") == "" || site != "" && site != "same-origin" && site != "none" {
				return httpError{http.StatusForbidden, "허용되지 않은 요청입니다"}
			}
		}
		p, err := s.auth.repo(r, id)
		if err != nil {
			return err
		}
		if !allowed(p) {
			return httpError{http.StatusForbidden, "이 저장소에 쓸 권한이 없습니다"}
		}
		repo, err := s.WP.Repo(r.Context(), id)
		if err != nil {
			return err
		}
		return h(w, r, scope{repo, p})
	}
}

func number(r *http.Request, name string) (int64, error) {
	n, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || n < 1 {
		return 0, httpError{http.StatusBadRequest, "잘못된 번호입니다"}
	}
	return n, nil
}

func atoi(s string, def, lo, hi int) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		n = def
	}
	return min(max(n, lo), hi)
}

func list(q url.Values, key string) []string {
	if v := q.Get(key); v != "" {
		return strings.Split(v, ",")
	}
	return nil
}

func filter(r *http.Request, repos []int64) wp.Filter {
	q := r.URL.Query()
	limit := atoi(q.Get("limit"), 25, 1, 100)
	pr, _ := strconv.ParseInt(q.Get("pr"), 10, 64)
	return wp.Filter{
		Repos: repos, Workflow: q.Get("workflow"), Branch: q.Get("branch"), Actor: q.Get("actor"), Query: q.Get("q"),
		Event: list(q, "event"), Status: list(q, "status"), PR: pr, LatestCron: q.Get("cron") == "latest",
		Limit: limit, Offset: (atoi(q.Get("page"), 1, 1, 100000) - 1) * limit,
	}
}

func (s *Server) sendRuns(w http.ResponseWriter, r *http.Request, f wp.Filter) error {
	runs, total, err := s.WP.Runs(r.Context(), f)
	if err != nil {
		return err
	}
	return reply(w, map[string]any{"runs": runs, "total": total})
}

func (s *Server) repoRuns(w http.ResponseWriter, r *http.Request, c scope) error {
	return s.sendRuns(w, r, filter(r, []int64{c.repo.ID}))
}

func (s *Server) allRuns(w http.ResponseWriter, r *http.Request) error {
	ids, err := s.auth.repos(r)
	if err != nil {
		return err
	}
	if one := r.URL.Query().Get("repo"); one != "" {
		id, _ := strconv.ParseInt(one, 10, 64)
		ids = slices.DeleteFunc(ids, func(v int64) bool { return v != id })
	}
	return s.sendRuns(w, r, filter(r, ids))
}

func (s *Server) facets(w http.ResponseWriter, r *http.Request, c scope) error {
	f, err := s.WP.Facets(r.Context(), []int64{c.repo.ID})
	if err != nil {
		return err
	}
	return reply(w, f)
}

// overview 는 첫 화면이다: 저장소마다 최근 실행 30개의 상태와 지금 도는 것.
func (s *Server) overview(w http.ResponseWriter, r *http.Request) error {
	ids, err := s.auth.repos(r)
	if err != nil {
		return err
	}
	type card struct {
		wp.Repo
		Recent  []wp.Run `json:"recent"`
		Running int      `json:"running"`
	}
	cards := []card{}
	for _, id := range ids {
		repo, err := s.WP.Repo(r.Context(), id)
		if err != nil {
			return err
		}
		runs, _, err := s.WP.Runs(r.Context(), wp.Filter{Repos: []int64{id}, Limit: 30})
		if err != nil {
			return err
		}
		c := card{Repo: repo, Recent: runs}
		for i := range runs {
			if runs[i].Status == "running" || runs[i].Status == "pending" {
				c.Running++
			}
			runs[i].Workflows, runs[i].Message = []wp.Workflow{}, firstLine(runs[i].Message)
		}
		cards = append(cards, c)
	}
	sort.SliceStable(cards, func(i, j int) bool { return newest(cards[i].Recent) > newest(cards[j].Recent) })
	return reply(w, map[string]any{"repos": cards, "version": s.Version})
}

func firstLine(s string) string { l, _, _ := strings.Cut(s, "\n"); return l }

func newest(r []wp.Run) int64 {
	if len(r) == 0 {
		return 0
	}
	return r[0].Created
}

func (s *Server) runners(w http.ResponseWriter, r *http.Request) error {
	ids, err := s.auth.repos(r)
	if err != nil {
		return err
	}
	agents, err := s.WP.Agents(r.Context())
	if err != nil {
		return err
	}
	queue, err := s.WP.Queue(r.Context())
	if err != nil {
		return err
	}
	pending := []wp.Task{}
	for _, t := range queue {
		if !slices.Contains(ids, t.RepoID) {
			t.Repo, t.Workflow, t.RepoID, t.Number = "", "", 0, 0 // 볼 수 없는 저장소는 자리만 차지한다고 알린다
		}
		if t.State != "running" {
			pending = append(pending, t)
			continue
		}
		for i := range agents {
			if agents[i].ID == t.AgentID {
				agents[i].Running = append(agents[i].Running, t)
			}
		}
	}
	return reply(w, map[string]any{"agents": agents, "pending": pending, "now": time.Now().Unix()})
}

// ── 워크플로 ─────────────────────────────────────────────

func (s *Server) workflows(w http.ResponseWriter, r *http.Request, c scope) error {
	seen, err := s.WP.Workflows(r.Context(), c.repo.ID)
	if err != nil {
		return err
	}
	off, err := s.Store.DisabledWorkflows(r.Context(), c.repo.ID)
	if err != nil {
		return err
	}
	type item struct {
		wp.WorkflowState
		Disabled bool `json:"disabled"`
	}
	out := []item{}
	for _, v := range seen {
		out = append(out, item{v, off[v.Name]})
		delete(off, v.Name)
	}
	for name := range off {
		out = append(out, item{wp.WorkflowState{Name: name}, true})
	}
	return reply(w, out)
}

func (s *Server) toggleWorkflow(w http.ResponseWriter, r *http.Request, c scope) error {
	var body struct{ Disabled bool }
	if err := json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&body); err != nil {
		return httpError{http.StatusBadRequest, "잘못된 요청입니다"}
	}
	u, err := s.auth.user(r)
	if err != nil {
		return err
	}
	name := r.PathValue("name")
	if len(name) > 200 {
		return httpError{http.StatusBadRequest, "이름이 너무 깁니다"}
	}
	if err := s.Store.SetWorkflowDisabled(r.Context(), c.repo.ID, name, u.Login, body.Disabled); err != nil {
		return err
	}
	slog.Info("워크플로 설정", "repo", c.repo.FullName, "workflow", name, "disabled", body.Disabled, "by", u.Login)
	return reply(w, map[string]bool{"disabled": body.Disabled})
}

// dispatch 는 수동으로 돌릴 수 있는 워크플로와 입력 정의다. Woodpecker 가 그 브랜치의 파일을 읽을 때
// 설정 확장이 입력 정의를 떼어 저장하므로, 먼저 Woodpecker 에 묻고 저장된 것을 붙인다.
func (s *Server) dispatch(w http.ResponseWriter, r *http.Request, c scope) error {
	branch := r.URL.Query().Get("branch")
	if branch == "" {
		branch = c.repo.Branch
	}
	res, err := s.auth.forward(r, http.MethodGet, fmt.Sprintf("/api/repos/%d/workflows", c.repo.ID), url.Values{"branch": {branch}})
	if err != nil {
		return err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return err
	}
	if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusNoContent {
		return httpError{http.StatusUnprocessableEntity, strings.TrimSpace(string(body))}
	}
	var flows []struct {
		Name      string            `json:"name"`
		DependsOn []string          `json:"depends_on"`
		Inputs    []json.RawMessage `json:"inputs"`
	}
	if len(body) > 0 {
		if err := json.Unmarshal(body, &flows); err != nil {
			return err
		}
	}
	specs, err := s.Store.Inputs(r.Context(), c.repo.ID, branch)
	if err != nil {
		return err
	}
	for i := range flows {
		flows[i].Inputs = []json.RawMessage{}
		if spec := specs[flows[i].Name]; spec != nil {
			_ = json.Unmarshal(spec, &flows[i].Inputs)
		}
	}
	if flows == nil {
		return reply(w, []string{})
	}
	return reply(w, flows)
}

// ── 실행 하나 ────────────────────────────────────────────

func (s *Server) run(r *http.Request, c scope) (wp.Run, error) {
	n, err := number(r, "number")
	if err != nil {
		return wp.Run{}, err
	}
	return s.WP.Run(r.Context(), c.repo.ID, n)
}

func (s *Server) runDetail(w http.ResponseWriter, r *http.Request, c scope) error {
	run, err := s.run(r, c)
	if err != nil {
		return err
	}
	ctx := r.Context()
	artifacts, e1 := s.Store.RunArtifacts(ctx, run.ID)
	summaries, e2 := s.Store.Summaries(ctx, run.ID)
	notes, e3 := s.Store.Annotations(ctx, run.ID)
	tests, e4 := s.Store.RunTests(ctx, run.ID)
	sources, e5 := s.Store.Sources(ctx, run.ID)
	attempts, e6 := s.WP.Attempts(ctx, c.repo.ID, run.Number)
	agents, e7 := s.WP.Agents(ctx)
	ingested, e9 := s.Store.Ingested(ctx, run.ID)
	// 최근 성공한 작업의 중앙값으로 걸릴 시간을 어림한다.
	past, _, e8 := s.WP.Runs(ctx, wp.Filter{Repos: []int64{c.repo.ID}, Limit: 40})
	if err := errors.Join(e1, e2, e3, e4, e5, e6, e7, e8, e9); err != nil {
		return err
	}
	names := map[int64]string{}
	for _, a := range agents {
		names[a.ID] = a.Name
	}
	expected := map[string]int64{}
	took := map[string][]int64{}
	for _, p := range past {
		for _, wf := range p.Workflows {
			if wf.State == "success" && wf.Finished > wf.Started && p.ID != run.ID {
				took[wf.Name] = append(took[wf.Name], wf.Finished-wf.Started)
			}
		}
	}
	for name, v := range took {
		expected[name] = percentile(v, 50)
	}
	type attempt struct {
		Number  int64  `json:"number"`
		Status  string `json:"status"`
		Created int64  `json:"created"`
	}
	tries := []attempt{}
	for _, a := range attempts {
		tries = append(tries, attempt{a.Number, a.Status, a.Created})
	}
	return reply(w, map[string]any{
		"artifacts": artifacts, "summaries": summaries, "annotations": notes, "tests": tests, "sources": sources,
		"attempts": tries, "agents": names, "expected": expected, "ingested": ingested,
	})
}

// rerun 은 실패한 것만, 또는 고른 워크플로(와 그것을 기다리던 워크플로)만 다시 돌린다.
// 권한 확인과 실제 재실행은 Woodpecker 가 사용자의 자격으로 한다.
func (s *Server) rerun(w http.ResponseWriter, r *http.Request, c scope) error {
	run, err := s.run(r, c)
	if err != nil {
		return err
	}
	var body struct {
		Failed   bool
		Workflow int // 워크플로 pid
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&body); err != nil && !errors.Is(err, io.EOF) {
		return httpError{http.StatusBadRequest, "잘못된 요청입니다"}
	}
	if body.Failed || body.Workflow > 0 {
		only := choose(run, body.Failed, body.Workflow)
		if len(only) == 0 {
			return httpError{http.StatusConflict, "다시 돌릴 작업이 없습니다"}
		}
		release, err := s.Ext.Rerun(c.repo.ID, run.Number, only)
		if err != nil {
			return httpError{http.StatusConflict, err.Error()}
		}
		defer release()
	}
	res, err := s.auth.forward(r, http.MethodPost, fmt.Sprintf("/api/repos/%d/pipelines/%d", c.repo.ID, run.Number), nil)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	w.Header().Set("Content-Type", res.Header.Get("Content-Type"))
	w.WriteHeader(res.StatusCode)
	_, err = io.Copy(w, res.Body)
	return err
}

// choose 는 다시 돌릴 워크플로를 고른다. 매트릭스에서 일부 조합만 고르면 그 조합을 같이 넘긴다.
func choose(run wp.Run, failed bool, pid int) []ext.Failed {
	want := map[int]bool{}
	for _, w := range run.Workflows {
		if failed && w.State != "success" || w.PID == pid {
			want[w.PID] = true
		}
	}
	if pid > 0 && len(want) > 0 {
		// 고른 워크플로의 결과에 기대던 것들도 같이 돌린다.
		for changed := true; changed; {
			changed = false
			names := map[string]bool{}
			for _, w := range run.Workflows {
				if want[w.PID] {
					names[w.Name] = true
				}
			}
			for _, w := range run.Workflows {
				if !want[w.PID] && slices.ContainsFunc(w.DependsOn, func(d string) bool { return names[d] }) {
					want[w.PID], changed = true, true
				}
			}
		}
	}
	total := map[string]int{}
	picked := map[string][]map[string]string{}
	var order []string
	for _, w := range run.Workflows {
		total[w.Name]++
		if want[w.PID] {
			if _, ok := picked[w.Name]; !ok {
				order = append(order, w.Name)
			}
			picked[w.Name] = append(picked[w.Name], w.Environ)
		}
	}
	var out []ext.Failed
	for _, name := range order {
		f := ext.Failed{Name: name}
		if len(picked[name]) < total[name] {
			f.Axes = picked[name]
		}
		out = append(out, f)
	}
	return out
}

func (s *Server) runLogs(w http.ResponseWriter, r *http.Request, c scope) error {
	run, err := s.run(r, c)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", disposition(fmt.Sprintf("%s-%d-logs.zip", c.repo.Name, run.Number)))
	z := zip.NewWriter(w)
	defer z.Close()
	safe := strings.NewReplacer("/", "_", "\\", "_", "..", "_")
	for _, wf := range run.Workflows {
		for i, st := range wf.Children {
			f, err := z.Create(fmt.Sprintf("%d_%s/%d_%s.txt", wf.PID, safe.Replace(wf.Name), i+1, safe.Replace(st.Name)))
			if err != nil {
				return nil //nolint:nilerr // 받는 쪽이 끊었다
			}
			var werr error
			if err := s.WP.Log(r.Context(), st.ID, func(_ int, _ int64, data []byte) bool {
				_, werr = f.Write(append(data, '\n'))
				return werr == nil
			}); err != nil || werr != nil {
				slog.Warn("로그 묶음을 보내다 멈췄다", "run", run.Number, "err", errors.Join(err, werr))
				return nil
			}
		}
	}
	return nil
}

func (s *Server) deployments(w http.ResponseWriter, r *http.Request, c scope) error {
	runs, _, err := s.WP.Runs(r.Context(), wp.Filter{Repos: []int64{c.repo.ID}, Event: []string{"deployment"}, Limit: 100})
	if err != nil {
		return err
	}
	return reply(w, runs)
}

func (s *Server) tests(w http.ResponseWriter, r *http.Request, c scope) error {
	days := atoi(r.URL.Query().Get("days"), 30, 1, 90)
	rep, err := s.Store.TestReport(r.Context(), c.repo.ID, time.Now().AddDate(0, 0, -days).Unix())
	if err != nil {
		return err
	}
	return reply(w, rep)
}

func (s *Server) caches(w http.ResponseWriter, r *http.Request, c scope) error {
	l, used, err := s.Store.Caches(r.Context(), c.repo.ID)
	if err != nil {
		return err
	}
	return reply(w, map[string]any{"caches": l, "used": used})
}

func (s *Server) deleteCache(w http.ResponseWriter, r *http.Request, c scope) error {
	id, err := number(r, "id")
	if err != nil {
		return err
	}
	if err := s.Store.DeleteCache(r.Context(), c.repo.ID, id); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
