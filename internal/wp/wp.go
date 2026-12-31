// Package wp 는 Woodpecker 의 SQLite 를 읽기 전용으로 조회한다.
//
// Woodpecker API 에는 워크플로·작성자별 거르기나 통계가 없어서 DB 를 직접 읽는다. 스키마는 버전에 묶이므로
// 서버 이미지를 올릴 때 이 패키지의 시험을 같이 돌린다(docs/hub.md). 쓰기는 절대 하지 않는다.
package wp

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	_ "modernc.org/sqlite" // SQLite 드라이버
)

var ErrNotFound = errors.New("찾을 수 없다")

type DB struct{ sql *sql.DB }

type Repo struct {
	ID       int64  `json:"id"`
	FullName string `json:"full_name"`
	Owner    string `json:"owner"`
	Name     string `json:"name"`
	Branch   string `json:"default_branch"`
	ForgeURL string `json:"forge_url"`
	Active   bool   `json:"active"`
}

type Step struct {
	ID        int64    `json:"id"`
	UUID      string   `json:"-"`
	PID       int      `json:"pid"`
	PPID      int      `json:"ppid"`
	Name      string   `json:"name"`
	State     string   `json:"state"`
	Error     string   `json:"error,omitempty"`
	ExitCode  int      `json:"exit_code"`
	Started   int64    `json:"started,omitempty"`
	Finished  int64    `json:"finished,omitempty"`
	Type      string   `json:"type"`
	DependsOn []string `json:"depends_on,omitempty"`
}

type Workflow struct {
	ID         int64             `json:"id"`
	PipelineID int64             `json:"pipeline_id"`
	PID        int               `json:"pid"`
	Name       string            `json:"name"`
	State      string            `json:"state"`
	Error      string            `json:"error,omitempty"`
	Started    int64             `json:"started,omitempty"`
	Finished   int64             `json:"finished,omitempty"`
	AgentID    int64             `json:"agent_id,omitempty"`
	Environ    map[string]string `json:"environ,omitempty"`
	DependsOn  []string          `json:"depends_on,omitempty"`
	Children   []Step            `json:"children,omitempty"`
}

// Run 의 JSON 이름은 Woodpecker API 의 Pipeline 과 같다. 화면이 두 출처를 같은 타입으로 다룬다.
type Run struct {
	ID         int64      `json:"id"`
	RepoID     int64      `json:"repo_id"`
	Number     int64      `json:"number"`
	Author     string     `json:"author"`
	Avatar     string     `json:"author_avatar"`
	Sender     string     `json:"sender"`
	Parent     int64      `json:"parent"`
	RerunCount int64      `json:"rerun_count"`
	Event      string     `json:"event"`
	Status     string     `json:"status"`
	Created    int64      `json:"created"`
	Started    int64      `json:"started"`
	Finished   int64      `json:"finished"`
	DeployTo   string     `json:"deploy_to"`
	Commit     string     `json:"commit"`
	Branch     string     `json:"branch"`
	Ref        string     `json:"ref"`
	Refspec    string     `json:"refspec"`
	Title      string     `json:"title"`
	Message    string     `json:"message"`
	ForgeURL   string     `json:"forge_url"`
	Cron       string     `json:"cron,omitempty"`
	Workflows  []Workflow `json:"workflows"`
}

const runColumns = `p.id, p.repo_id, p.number, p.author, p.avatar, p.sender, p.parent, p.rerun_count, p.event, p.status,
	p.created, p.started, p.finished, p.deploy, p."commit", p.branch, p.ref, p.refspec, p.title, p.message, p.forge_url, p.cron`

func Open(path string) (*DB, error) {
	// 읽는 동안 Woodpecker 의 쓰기를 막지 않도록 조회는 짧게 하고, 쓰기 잠금과 겹치면 기다린다.
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro&_pragma=busy_timeout(5000)&_pragma=query_only(1)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	return &DB{db}, nil
}

// New 는 시험에서 이미 연 연결을 감싼다.
func New(db *sql.DB) *DB { return &DB{db} }

func (d *DB) Close() error { return d.sql.Close() }
func (d *DB) Ping(ctx context.Context) error {
	return d.sql.QueryRowContext(ctx, `SELECT 1 FROM repos LIMIT 1`).Err()
}

func marks(n int) string { return strings.TrimSuffix(strings.Repeat("?,", n), ",") }

func anys[T any](in []T) []any {
	out := make([]any, len(in))
	for i, v := range in {
		out[i] = v
	}
	return out
}

type scanner interface{ Scan(dest ...any) error }

func scanRun(s scanner) (Run, error) {
	var r Run
	var author, avatar, sender, event, status, deploy, commit, branch, ref, refspec, title, message, forge, cron sql.NullString
	var parent, rerun, started, finished sql.NullInt64
	err := s.Scan(&r.ID, &r.RepoID, &r.Number, &author, &avatar, &sender, &parent, &rerun, &event, &status,
		&r.Created, &started, &finished, &deploy, &commit, &branch, &ref, &refspec, &title, &message, &forge, &cron)
	r.Author, r.Avatar, r.Sender, r.Event, r.Status = author.String, avatar.String, sender.String, event.String, status.String
	r.DeployTo, r.Commit, r.Branch, r.Ref, r.Refspec = deploy.String, commit.String, branch.String, ref.String, refspec.String
	r.Title, r.Message, r.ForgeURL, r.Cron = title.String, message.String, forge.String, cron.String
	r.Parent, r.RerunCount, r.Started, r.Finished = parent.Int64, rerun.Int64, started.Int64, finished.Int64
	r.Workflows = []Workflow{}
	return r, err
}

func (d *DB) Repo(ctx context.Context, id int64) (Repo, error) {
	var r Repo
	var forge, branch sql.NullString
	err := d.sql.QueryRowContext(ctx, `SELECT id, full_name, owner, name, branch, forge_url, active FROM repos WHERE id = ?`, id).
		Scan(&r.ID, &r.FullName, &r.Owner, &r.Name, &branch, &forge, &r.Active)
	r.Branch, r.ForgeURL = branch.String, forge.String
	if errors.Is(err, sql.ErrNoRows) {
		return r, ErrNotFound
	}
	return r, err
}

// Filter 는 실행 목록의 거르기 조건이다. 빈 값은 "전부"를 뜻한다.
type Filter struct {
	Repos    []int64
	Workflow string
	Branch   string
	Event    []string
	Status   []string
	Actor    string
	PR       int64
	Query    string
	After    int64
	// LatestCron 은 예약 작업마다 가장 최근 실행만 남긴다. 몇 분마다 도는 감시가 목록을 덮지 않게 한다.
	LatestCron bool
	Limit      int
	Offset     int
}

func (f Filter) where() (string, []any) {
	cond := []string{"p.repo_id IN (" + marks(len(f.Repos)) + ")"}
	args := anys(f.Repos)
	add := func(c string, a ...any) { cond = append(cond, c); args = append(args, a...) }
	switch {
	case f.Workflow != "" && len(f.Status) > 0:
		// 워크플로를 고르면 실행 전체가 아니라 그 워크플로의 결과로 거른다.
		add("EXISTS (SELECT 1 FROM workflows w WHERE w.pipeline_id = p.id AND w.name = ? AND w.state IN ("+marks(len(f.Status))+"))",
			append([]any{f.Workflow}, anys(f.Status)...)...)
	case f.Workflow != "":
		add("EXISTS (SELECT 1 FROM workflows w WHERE w.pipeline_id = p.id AND w.name = ?)", f.Workflow)
	case len(f.Status) > 0:
		add("p.status IN ("+marks(len(f.Status))+")", anys(f.Status)...)
	}
	if f.Branch != "" {
		add("p.branch = ?", f.Branch)
	}
	if len(f.Event) > 0 {
		add("p.event IN ("+marks(len(f.Event))+")", anys(f.Event)...)
	}
	if f.Actor != "" {
		add("p.author = ?", f.Actor)
	}
	if f.PR > 0 {
		add("(p.ref LIKE ? OR p.ref LIKE ?)", fmt.Sprintf("refs/pull/%d/%%", f.PR), fmt.Sprintf("refs/merge-requests/%d/%%", f.PR))
	}
	if f.After > 0 {
		add("p.created >= ?", f.After)
	}
	if f.LatestCron {
		add("(COALESCE(p.event, '') <> 'cron' OR p.id IN (SELECT MAX(id) FROM pipelines WHERE event = 'cron' AND repo_id IN ("+marks(len(f.Repos))+") GROUP BY repo_id, cron))",
			anys(f.Repos)...)
	}
	if q := strings.TrimSpace(f.Query); q != "" {
		like := "%" + likeEscaper.Replace(q) + "%"
		add(`(CAST(p.number AS TEXT) = ? OR p.message LIKE ? ESCAPE '\' OR p.title LIKE ? ESCAPE '\' OR p.branch LIKE ? ESCAPE '\' OR p.author LIKE ? ESCAPE '\' OR p."commit" LIKE ? ESCAPE '\')`,
			strings.TrimPrefix(q, "#"), like, like, like, like, likeEscaper.Replace(q)+"%")
	}
	return strings.Join(cond, " AND "), args
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// Runs 는 조건에 맞는 실행을 새 것부터 돌려준다. 두 번째 값은 전체 개수다.
func (d *DB) Runs(ctx context.Context, f Filter) ([]Run, int, error) {
	if len(f.Repos) == 0 {
		return []Run{}, 0, nil
	}
	where, args := f.where()
	var total int
	if err := d.sql.QueryRowContext(ctx, `SELECT COUNT(*) FROM pipelines p WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := d.sql.QueryContext(ctx, `SELECT `+runColumns+` FROM pipelines p WHERE `+where+` ORDER BY p.id DESC LIMIT ? OFFSET ?`,
		append(args, f.Limit, f.Offset)...)
	if err != nil {
		return nil, 0, err
	}
	runs, err := collectRuns(rows)
	if err != nil {
		return nil, 0, err
	}
	return runs, total, d.attachWorkflows(ctx, runs, false)
}

func collectRuns(rows *sql.Rows) ([]Run, error) {
	defer rows.Close()
	runs := []Run{}
	for rows.Next() {
		r, err := scanRun(rows)
		if err != nil {
			return nil, err
		}
		runs = append(runs, r)
	}
	return runs, rows.Err()
}

func (d *DB) one(ctx context.Context, where string, steps bool, args ...any) (Run, error) {
	r, err := scanRun(d.sql.QueryRowContext(ctx, `SELECT `+runColumns+` FROM pipelines p WHERE `+where, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return r, ErrNotFound
	}
	if err != nil {
		return r, err
	}
	list := []Run{r}
	err = d.attachWorkflows(ctx, list, steps)
	return list[0], err
}

func (d *DB) Run(ctx context.Context, repo, number int64) (Run, error) {
	return d.one(ctx, `p.repo_id = ? AND p.number = ?`, true, repo, number)
}

func (d *DB) RunByID(ctx context.Context, id int64) (Run, error) {
	return d.one(ctx, `p.id = ?`, true, id)
}

// chunk 는 SQLite 의 변수 개수 상한을 넘지 않게 나눈다.
func chunk[T any](in []T, n int, fn func([]T) error) error {
	for len(in) > 0 {
		k := min(n, len(in))
		if err := fn(in[:k]); err != nil {
			return err
		}
		in = in[k:]
	}
	return nil
}

func (d *DB) attachWorkflows(ctx context.Context, runs []Run, steps bool) error {
	index := make(map[int64]int, len(runs))
	ids := make([]int64, len(runs))
	for i, r := range runs {
		index[r.ID], ids[i] = i, r.ID
	}
	err := chunk(ids, 500, func(part []int64) error {
		rows, err := d.sql.QueryContext(ctx, `SELECT id, pipeline_id, pid, name, state, error, started, finished, agent_id, environ, depends_on
			FROM workflows WHERE pipeline_id IN (`+marks(len(part))+`) ORDER BY pipeline_id, pid`, anys(part)...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var w Workflow
			var name, state, werr, environ, deps sql.NullString
			var started, finished, agent sql.NullInt64
			if err := rows.Scan(&w.ID, &w.PipelineID, &w.PID, &name, &state, &werr, &started, &finished, &agent, &environ, &deps); err != nil {
				return err
			}
			w.Name, w.State, w.Error = name.String, state.String, werr.String
			w.Started, w.Finished, w.AgentID = started.Int64, finished.Int64, agent.Int64
			_ = json.Unmarshal([]byte(environ.String), &w.Environ)
			_ = json.Unmarshal([]byte(deps.String), &w.DependsOn)
			i := index[w.PipelineID]
			runs[i].Workflows = append(runs[i].Workflows, w)
		}
		return rows.Err()
	})
	if err != nil || !steps {
		return err
	}
	for i := range runs {
		list, err := d.Steps(ctx, runs[i].ID)
		if err != nil {
			return err
		}
		for j := range runs[i].Workflows {
			for _, s := range list {
				if s.PPID == runs[i].Workflows[j].PID {
					runs[i].Workflows[j].Children = append(runs[i].Workflows[j].Children, s)
				}
			}
		}
	}
	return nil
}

const stepColumns = `s.id, s.uuid, s.pid, s.ppid, s.name, s.state, s.error, s.exit_code, s.started, s.finished, s.type, s.depends_on`

func scanStep(s scanner, extra ...any) (Step, error) {
	var st Step
	var uuid, name, state, serr, typ, deps sql.NullString
	var exit, started, finished sql.NullInt64
	err := s.Scan(append([]any{&st.ID, &uuid, &st.PID, &st.PPID, &name, &state, &serr, &exit, &started, &finished, &typ, &deps}, extra...)...)
	st.UUID, st.Name, st.State, st.Error, st.Type = uuid.String, name.String, state.String, serr.String, typ.String
	st.ExitCode, st.Started, st.Finished = int(exit.Int64), started.Int64, finished.Int64
	_ = json.Unmarshal([]byte(deps.String), &st.DependsOn)
	return st, err
}

func (d *DB) Steps(ctx context.Context, pipelineID int64) ([]Step, error) {
	rows, err := d.sql.QueryContext(ctx, `SELECT `+stepColumns+` FROM steps s WHERE s.pipeline_id = ? ORDER BY s.pid`, pipelineID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Step
	for rows.Next() {
		s, err := scanStep(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// StepByUUID 는 단계 컨테이너의 이름표(wp_uuid)로 단계와 그 실행을 찾는다.
func (d *DB) StepByUUID(ctx context.Context, uuid string) (Step, Run, error) {
	var pipelineID int64
	s, err := scanStep(d.sql.QueryRowContext(ctx, `SELECT `+stepColumns+`, s.pipeline_id FROM steps s WHERE s.uuid = ?`, uuid), &pipelineID)
	if errors.Is(err, sql.ErrNoRows) {
		return s, Run{}, ErrNotFound
	}
	if err != nil {
		return s, Run{}, err
	}
	r, err := d.RunByID(ctx, pipelineID)
	return s, r, err
}

const logBatch = 2000

type logLine struct {
	line, at int64
	data     []byte
}

// Log 는 한 단계의 로그를 줄 순서대로 넘긴다. fn 이 false 를 돌려주면 멈춘다.
//
// fn 은 느릴 수 있다(내려받기, 줄마다 검사). 그동안 읽기 잠금을 쥐고 있으면 Woodpecker 가 로그를 쓰지 못하므로,
// 조금씩 다 읽고 조회를 닫은 뒤에 넘긴다.
func (d *DB) Log(ctx context.Context, stepID int64, fn func(line int, at int64, data []byte) bool) error {
	last := int64(-1)
	for {
		batch, err := d.logAfter(ctx, stepID, last)
		if err != nil {
			return err
		}
		for _, l := range batch {
			if !fn(int(l.line), l.at, l.data) {
				return nil
			}
			last = l.line
		}
		if len(batch) < logBatch {
			return nil
		}
	}
}

func (d *DB) logAfter(ctx context.Context, stepID, line int64) ([]logLine, error) {
	rows, err := d.sql.QueryContext(ctx, `SELECT line, COALESCE(time, 0), data FROM log_entries WHERE step_id = ? AND line > ? ORDER BY line LIMIT ?`, stepID, line, logBatch)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []logLine
	for rows.Next() {
		var l logLine
		if err := rows.Scan(&l.line, &l.at, &l.data); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// FinishedAfter 는 끝난 실행의 ID 를 끝난 순서대로 돌려준다(뒤처리용).
func (d *DB) FinishedAfter(ctx context.Context, finished int64, limit int) ([]int64, error) {
	rows, err := d.sql.QueryContext(ctx, `SELECT id FROM pipelines WHERE finished >= ? AND finished > 0
		AND status NOT IN ('running','pending','blocked','created') ORDER BY finished, id LIMIT ?`, finished, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// Missing 은 주어진 실행 중 Woodpecker 에서 지워진 것이다.
func (d *DB) Missing(ctx context.Context, ids []int64) ([]int64, error) {
	left := map[int64]bool{}
	for _, id := range ids {
		left[id] = true
	}
	err := chunk(ids, 500, func(part []int64) error {
		rows, err := d.sql.QueryContext(ctx, `SELECT id FROM pipelines WHERE id IN (`+marks(len(part))+`)`, anys(part)...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				return err
			}
			delete(left, id)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err // 다 읽지 못했으면 멀쩡한 실행까지 지워질 수 있다
	}
	out := make([]int64, 0, len(left))
	for id := range left {
		out = append(out, id)
	}
	return out, nil
}

type Facet struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}

// Facets 는 거르기 목록에 보여 줄 값과 개수다.
func (d *DB) Facets(ctx context.Context, repos []int64) (map[string][]Facet, error) {
	out := map[string][]Facet{}
	if len(repos) == 0 {
		return out, nil
	}
	for name, col := range map[string]string{"branches": "branch", "actors": "author", "events": "event", "statuses": "status"} {
		rows, err := d.sql.QueryContext(ctx, `SELECT `+col+`, COUNT(*) FROM pipelines WHERE repo_id IN (`+marks(len(repos))+`)
			AND `+col+` IS NOT NULL AND `+col+` <> '' GROUP BY 1 ORDER BY MAX(id) DESC LIMIT 100`, anys(repos)...)
		if err != nil {
			return nil, err
		}
		list := []Facet{}
		for rows.Next() {
			var f Facet
			if err := rows.Scan(&f.Value, &f.Count); err != nil {
				rows.Close()
				return nil, err
			}
			list = append(list, f)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
		out[name] = list
	}
	return out, nil
}

type WorkflowState struct {
	Name     string `json:"name"`
	Runs     int    `json:"runs"`
	State    string `json:"state"`
	Number   int64  `json:"number"`
	Started  int64  `json:"started"`
	Finished int64  `json:"finished"`
}

// Workflows 는 최근 실행에서 본 워크플로와 그 마지막 상태다.
func (d *DB) Workflows(ctx context.Context, repo int64) ([]WorkflowState, error) {
	rows, err := d.sql.QueryContext(ctx, `
		WITH seen AS (
			SELECT w.name, w.state, w.started, w.finished, p.number,
				ROW_NUMBER() OVER (PARTITION BY w.name ORDER BY w.id DESC) AS n,
				COUNT(*) OVER (PARTITION BY w.name) AS runs
			FROM workflows w JOIN pipelines p ON p.id = w.pipeline_id
			WHERE p.repo_id = ? AND p.id IN (SELECT id FROM pipelines WHERE repo_id = ? ORDER BY id DESC LIMIT 500))
		SELECT name, runs, state, number, started, finished FROM seen WHERE n = 1 ORDER BY name`, repo, repo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []WorkflowState{}
	for rows.Next() {
		var w WorkflowState
		var started, finished sql.NullInt64
		if err := rows.Scan(&w.Name, &w.Runs, &w.State, &w.Number, &started, &finished); err != nil {
			return nil, err
		}
		w.Started, w.Finished = started.Int64, finished.Int64
		out = append(out, w)
	}
	return out, rows.Err()
}

type StepStat struct {
	RunID    int64
	Workflow string
	Name     string
	State    string
	Seconds  int64
}

// StepStats 는 통계에 쓸 끝난 단계들이다(명령 단계만).
func (d *DB) StepStats(ctx context.Context, repos []int64, after int64) ([]StepStat, error) {
	if len(repos) == 0 {
		return nil, nil
	}
	rows, err := d.sql.QueryContext(ctx, `SELECT p.id, w.name, s.name, s.state, COALESCE(s.finished,0) - COALESCE(s.started,0)
		FROM steps s JOIN pipelines p ON p.id = s.pipeline_id JOIN workflows w ON w.pipeline_id = p.id AND w.pid = s.ppid
		WHERE p.repo_id IN (`+marks(len(repos))+`) AND p.created >= ? AND s.type IN ('commands','plugin') AND s.started > 0 AND s.finished > 0
		ORDER BY p.id DESC LIMIT 50000`, append(anys(repos), after)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StepStat
	for rows.Next() {
		var s StepStat
		if err := rows.Scan(&s.RunID, &s.Workflow, &s.Name, &s.State, &s.Seconds); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// Attempts 는 한 실행과 그 재실행들이다(오래된 것부터).
func (d *DB) Attempts(ctx context.Context, repo, number int64) ([]Run, error) {
	rows, err := d.sql.QueryContext(ctx, `
		WITH RECURSIVE up(number, parent, depth) AS (
			SELECT number, COALESCE(parent,0), 0 FROM pipelines WHERE repo_id = ?1 AND number = ?2
			UNION SELECT p.number, COALESCE(p.parent,0), up.depth + 1 FROM pipelines p JOIN up ON p.number = up.parent WHERE p.repo_id = ?1 AND up.depth < 50),
		root AS (SELECT number FROM up ORDER BY depth DESC LIMIT 1),
		down(number, depth) AS (
			SELECT number, 0 FROM root
			UNION SELECT p.number, down.depth + 1 FROM pipelines p JOIN down ON p.parent = down.number WHERE p.repo_id = ?1 AND down.depth < 50)
		SELECT `+runColumns+` FROM pipelines p WHERE p.repo_id = ?1 AND p.number IN (SELECT number FROM down) ORDER BY p.id`, repo, number)
	if err != nil {
		return nil, err
	}
	return collectRuns(rows)
}

// Parents 는 재실행의 원본들을 가까운 것부터 돌려준다. 아티팩트를 물려받을 때 쓴다.
func (d *DB) Parents(ctx context.Context, repo, number int64) ([]int64, error) {
	rows, err := d.sql.QueryContext(ctx, `
		WITH RECURSIVE up(id, parent, depth) AS (
			SELECT id, COALESCE(parent,0), 0 FROM pipelines WHERE repo_id = ?1 AND number = ?2
			UNION SELECT p.id, COALESCE(p.parent,0), up.depth + 1 FROM pipelines p JOIN up ON p.number = up.parent WHERE p.repo_id = ?1 AND up.depth < 50)
		SELECT id FROM up ORDER BY depth`, repo, number)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

type Agent struct {
	ID          int64             `json:"id"`
	Name        string            `json:"name"`
	Platform    string            `json:"platform"`
	Backend     string            `json:"backend"`
	Version     string            `json:"version"`
	Capacity    int               `json:"capacity"`
	LastContact int64             `json:"last_contact"`
	LastWork    int64             `json:"last_work"`
	NoSchedule  bool              `json:"no_schedule"`
	Labels      map[string]string `json:"labels"`
	Running     []Task            `json:"running"`
}

type Task struct {
	Workflow string   `json:"workflow"`
	RepoID   int64    `json:"repo_id"`
	Repo     string   `json:"repo"`
	Number   int64    `json:"number"`
	AgentID  int64    `json:"agent_id"`
	Created  int64    `json:"created"`
	Started  int64    `json:"started"`
	State    string   `json:"state"`
	Waiting  []string `json:"waiting_for"`
}

// Agents 는 실행기와 지금 하는 일이다. 연결 토큰은 읽지 않는다.
func (d *DB) Agents(ctx context.Context) ([]Agent, error) {
	rows, err := d.sql.QueryContext(ctx, `SELECT id, name, platform, backend, version, capacity, last_contact, last_work, no_schedule, custom_labels FROM agents ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Agent{}
	for rows.Next() {
		a := Agent{Running: []Task{}}
		var name, platform, backend, version, labels sql.NullString
		var capacity, contact, work sql.NullInt64
		var off sql.NullBool
		if err := rows.Scan(&a.ID, &name, &platform, &backend, &version, &capacity, &contact, &work, &off, &labels); err != nil {
			return nil, err
		}
		a.Name, a.Platform, a.Backend, a.Version = name.String, platform.String, backend.String, version.String
		a.Capacity, a.LastContact, a.LastWork, a.NoSchedule = int(capacity.Int64), contact.Int64, work.Int64, off.Bool
		_ = json.Unmarshal([]byte(labels.String), &a.Labels)
		out = append(out, a)
	}
	return out, rows.Err()
}

// Queue 는 아직 끝나지 않은 워크플로들이다(만든 순서).
func (d *DB) Queue(ctx context.Context) ([]Task, error) {
	rows, err := d.sql.QueryContext(ctx, `SELECT w.name, p.repo_id, r.full_name, p.number, COALESCE(w.agent_id,0), p.created, COALESCE(w.started,0), w.state, w.depends_on
		FROM workflows w JOIN pipelines p ON p.id = w.pipeline_id JOIN repos r ON r.id = p.repo_id
		WHERE w.state IN ('running','pending') AND p.status IN ('running','pending') ORDER BY p.created, w.pid LIMIT 500`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Task{}
	for rows.Next() {
		var t Task
		var deps sql.NullString
		if err := rows.Scan(&t.Workflow, &t.RepoID, &t.Repo, &t.Number, &t.AgentID, &t.Created, &t.Started, &t.State, &deps); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(deps.String), &t.Waiting)
		out = append(out, t)
	}
	return out, rows.Err()
}
