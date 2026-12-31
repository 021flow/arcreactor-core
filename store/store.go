// Package store 는 arc-hub 가 직접 갖는 자료다: 아티팩트·캐시·요약·주석·테스트 결과와 워크플로 설정.
// 큰 파일은 디스크에, 목록은 SQLite 에 둔다.
package store

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/021flow/arcreactor_core/junit"

	_ "modernc.org/sqlite" // SQLite 드라이버
)

var (
	ErrNotFound = errors.New("찾을 수 없다")
	ErrTooLarge = errors.New("허용 크기를 넘었다")
	ErrExists   = errors.New("이미 있다")
)

const schema = `
CREATE TABLE IF NOT EXISTS artifacts (
	id INTEGER PRIMARY KEY, repo_id INTEGER NOT NULL, pipeline_id INTEGER NOT NULL, number INTEGER NOT NULL,
	workflow TEXT NOT NULL, step TEXT NOT NULL, name TEXT NOT NULL, size INTEGER NOT NULL, files INTEGER NOT NULL,
	sha256 TEXT NOT NULL, blob TEXT NOT NULL, created INTEGER NOT NULL, expires INTEGER NOT NULL,
	UNIQUE (pipeline_id, name));
CREATE INDEX IF NOT EXISTS artifacts_repo ON artifacts (repo_id, id);
CREATE TABLE IF NOT EXISTS caches (
	id INTEGER PRIMARY KEY, repo_id INTEGER NOT NULL, scope TEXT NOT NULL, key TEXT NOT NULL, version TEXT NOT NULL,
	size INTEGER NOT NULL, blob TEXT NOT NULL, created INTEGER NOT NULL, last_used INTEGER NOT NULL, hits INTEGER NOT NULL DEFAULT 0,
	UNIQUE (repo_id, scope, key, version));
CREATE TABLE IF NOT EXISTS summaries (
	id INTEGER PRIMARY KEY, pipeline_id INTEGER NOT NULL, workflow TEXT NOT NULL, workflow_pid INTEGER NOT NULL,
	step TEXT NOT NULL, step_pid INTEGER NOT NULL, body TEXT NOT NULL, created INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS summaries_pipeline ON summaries (pipeline_id);
CREATE TABLE IF NOT EXISTS annotations (
	id INTEGER PRIMARY KEY, pipeline_id INTEGER NOT NULL, workflow TEXT NOT NULL, workflow_pid INTEGER NOT NULL,
	step TEXT NOT NULL, step_pid INTEGER NOT NULL, level TEXT NOT NULL, path TEXT NOT NULL, line INTEGER NOT NULL,
	col INTEGER NOT NULL, title TEXT NOT NULL, message TEXT NOT NULL, log_line INTEGER NOT NULL, created INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS annotations_pipeline ON annotations (pipeline_id);
CREATE TABLE IF NOT EXISTS test_runs (
	id INTEGER PRIMARY KEY, repo_id INTEGER NOT NULL, pipeline_id INTEGER NOT NULL, number INTEGER NOT NULL,
	workflow TEXT NOT NULL, workflow_pid INTEGER NOT NULL, step TEXT NOT NULL, step_pid INTEGER NOT NULL, name TEXT NOT NULL,
	total INTEGER NOT NULL, failed INTEGER NOT NULL, skipped INTEGER NOT NULL, duration_ms INTEGER NOT NULL, created INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS test_runs_repo ON test_runs (repo_id, id);
CREATE INDEX IF NOT EXISTS test_runs_pipeline ON test_runs (pipeline_id);
CREATE TABLE IF NOT EXISTS test_cases (
	test_run_id INTEGER NOT NULL REFERENCES test_runs (id) ON DELETE CASCADE, suite TEXT NOT NULL, name TEXT NOT NULL,
	file TEXT NOT NULL, status TEXT NOT NULL, duration_ms INTEGER NOT NULL, message TEXT NOT NULL);
CREATE INDEX IF NOT EXISTS test_cases_run ON test_cases (test_run_id);
CREATE TABLE IF NOT EXISTS outputs (
	pipeline_id INTEGER NOT NULL, workflow TEXT NOT NULL, key TEXT NOT NULL, value TEXT NOT NULL,
	PRIMARY KEY (pipeline_id, workflow, key));
CREATE TABLE IF NOT EXISTS disabled_workflows (
	repo_id INTEGER NOT NULL, name TEXT NOT NULL, by_user TEXT NOT NULL, at INTEGER NOT NULL, PRIMARY KEY (repo_id, name));
CREATE TABLE IF NOT EXISTS workflow_inputs (
	repo_id INTEGER NOT NULL, branch TEXT NOT NULL, workflow TEXT NOT NULL, spec TEXT NOT NULL, PRIMARY KEY (repo_id, branch, workflow));
CREATE TABLE IF NOT EXISTS sources (
	pipeline_id INTEGER NOT NULL, name TEXT NOT NULL, body TEXT NOT NULL, PRIMARY KEY (pipeline_id, name));
CREATE TABLE IF NOT EXISTS ingested (pipeline_id INTEGER PRIMARY KEY, finished INTEGER NOT NULL);
`

type Store struct {
	db   *sql.DB
	dir  string
	key  []byte
	now  func() time.Time
	open sync.Mutex // 같은 이름의 캐시·아티팩트를 동시에 저장할 때 순서를 지킨다
}

func Open(dir string) (*Store, error) {
	for _, d := range []string{"artifacts", "caches", "tmp"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o700); err != nil {
			return nil, err
		}
	}
	// 지난번에 올리다 만 파일은 쓸 데가 없다.
	if old, err := filepath.Glob(filepath.Join(dir, "tmp", "*")); err == nil {
		for _, f := range old {
			_ = os.Remove(f)
		}
	}
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "hub.sqlite")+
		"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		return nil, fmt.Errorf("hub DB 준비 실패: %w", err)
	}
	key, err := loadKey(filepath.Join(dir, "url.key"))
	if err != nil {
		return nil, err
	}
	return &Store{db: db, dir: dir, key: key, now: time.Now}, nil
}

func loadKey(path string) ([]byte, error) {
	if key, err := os.ReadFile(path); err == nil && len(key) == 32 {
		return key, nil
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	return key, os.WriteFile(path, key, 0o600)
}

func (s *Store) Close() error                   { return s.db.Close() }
func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }

// Where 는 자료를 남긴 단계다.
type Where struct {
	RepoID      int64
	PipelineID  int64
	Number      int64
	Workflow    string
	WorkflowPID int
	Step        string
	StepPID     int
}

// receive 는 본문을 임시 파일로 받고 크기와 해시를 잰다. 호출한 쪽이 파일을 옮기거나 지운다.
func (s *Store) receive(r io.Reader, limit int64) (path string, size int64, sum string, err error) {
	f, err := os.CreateTemp(filepath.Join(s.dir, "tmp"), "up-*")
	if err != nil {
		return "", 0, "", err
	}
	h := sha256.New()
	size, err = io.Copy(io.MultiWriter(f, h), io.LimitReader(r, limit+1))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil && size > limit {
		err = ErrTooLarge
	}
	if err != nil {
		_ = os.Remove(f.Name())
		return "", 0, "", err
	}
	return f.Name(), size, hex.EncodeToString(h.Sum(nil)), nil
}

func (s *Store) place(kind, tmp string) (string, error) {
	id := make([]byte, 16)
	if _, err := rand.Read(id); err != nil {
		return "", err
	}
	name := hex.EncodeToString(id)
	return name, os.Rename(tmp, filepath.Join(s.dir, kind, name))
}

func (s *Store) drop(kind, blob string) { _ = os.Remove(filepath.Join(s.dir, kind, blob)) }

// ── 아티팩트 ─────────────────────────────────────────────

type Artifact struct {
	ID         int64  `json:"id"`
	RepoID     int64  `json:"repo_id"`
	PipelineID int64  `json:"-"`
	Number     int64  `json:"number"`
	Workflow   string `json:"workflow"`
	Step       string `json:"step"`
	Name       string `json:"name"`
	Size       int64  `json:"size"`
	Files      int    `json:"files"`
	SHA256     string `json:"sha256"`
	Created    int64  `json:"created"`
	Expires    int64  `json:"expires"`
	blob       string
}

const artifactColumns = `id, repo_id, pipeline_id, number, workflow, step, name, size, files, sha256, blob, created, expires`

func scanArtifact(r interface{ Scan(...any) error }) (Artifact, error) {
	var a Artifact
	err := r.Scan(&a.ID, &a.RepoID, &a.PipelineID, &a.Number, &a.Workflow, &a.Step, &a.Name, &a.Size, &a.Files, &a.SHA256, &a.blob, &a.Created, &a.Expires)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return a, err
}

// SaveArtifact 는 zip 을 저장한다. 같은 실행에서 같은 이름을 다시 올리면 새것으로 바꾼다.
// check 는 받은 파일을 확인하고 안에 든 파일 수를 돌려준다.
func (s *Store) SaveArtifact(ctx context.Context, at Where, name string, keep time.Duration, limit int64, body io.Reader, check func(path string) (int, error)) (Artifact, error) {
	tmp, size, sum, err := s.receive(body, limit)
	if err != nil {
		return Artifact{}, err
	}
	defer os.Remove(tmp)
	files, err := check(tmp)
	if err != nil {
		return Artifact{}, err
	}
	s.open.Lock()
	defer s.open.Unlock()
	blob, err := s.place("artifacts", tmp)
	if err != nil {
		return Artifact{}, err
	}
	var old string
	_ = s.db.QueryRowContext(ctx, `SELECT blob FROM artifacts WHERE pipeline_id = ? AND name = ?`, at.PipelineID, name).Scan(&old)
	now := s.now()
	a, err := scanArtifact(s.db.QueryRowContext(ctx, `INSERT INTO artifacts (repo_id, pipeline_id, number, workflow, step, name, size, files, sha256, blob, created, expires)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT (pipeline_id, name) DO UPDATE SET workflow=excluded.workflow, step=excluded.step, size=excluded.size, files=excluded.files,
			sha256=excluded.sha256, blob=excluded.blob, created=excluded.created, expires=excluded.expires
		RETURNING `+artifactColumns,
		at.RepoID, at.PipelineID, at.Number, at.Workflow, at.Step, name, size, files, sum, blob, now.Unix(), now.Add(keep).Unix()))
	if err != nil {
		s.drop("artifacts", blob)
		return a, err
	}
	if old != "" {
		s.drop("artifacts", old)
	}
	return a, nil
}

func (s *Store) artifacts(ctx context.Context, where string, args ...any) ([]Artifact, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+artifactColumns+` FROM artifacts WHERE `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Artifact{}
	for rows.Next() {
		a, err := scanArtifact(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) Artifacts(ctx context.Context, repo int64, limit, offset int) ([]Artifact, int, int64, error) {
	var total int
	var size sql.NullInt64
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*), SUM(size) FROM artifacts WHERE repo_id = ?`, repo).Scan(&total, &size); err != nil {
		return nil, 0, 0, err
	}
	list, err := s.artifacts(ctx, `repo_id = ? ORDER BY id DESC LIMIT ? OFFSET ?`, repo, limit, offset)
	return list, total, size.Int64, err
}

func (s *Store) RunArtifacts(ctx context.Context, pipelineID int64) ([]Artifact, error) {
	return s.artifacts(ctx, `pipeline_id = ? ORDER BY name`, pipelineID)
}

func (s *Store) Artifact(ctx context.Context, id int64) (Artifact, error) {
	return scanArtifact(s.db.QueryRowContext(ctx, `SELECT `+artifactColumns+` FROM artifacts WHERE id = ?`, id))
}

func (s *Store) ArtifactPath(a Artifact) string { return filepath.Join(s.dir, "artifacts", a.blob) }

func (s *Store) DeleteArtifact(ctx context.Context, a Artifact) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM artifacts WHERE id = ?`, a.ID); err != nil {
		return err
	}
	s.drop("artifacts", a.blob)
	return nil
}

// SignArtifact 는 로그인 쿠키 없이 한 아티팩트의 파일만 볼 수 있는 짧은 수명의 주소표를 만든다.
// 아티팩트 안의 HTML 은 격리된 출처에서 열려 쿠키를 쓸 수 없기 때문이다.
func (s *Store) SignArtifact(id int64, keep time.Duration) string {
	body := fmt.Sprintf("%d.%d", id, s.now().Add(keep).Unix())
	return body + "." + s.mac(body)
}

func (s *Store) mac(body string) string {
	h := hmac.New(sha256.New, s.key)
	h.Write([]byte(body))
	return base64.RawURLEncoding.EncodeToString(h.Sum(nil))
}

func (s *Store) VerifyArtifact(token string) (int64, bool) {
	i := strings.LastIndexByte(token, '.')
	if i < 0 || !hmac.Equal([]byte(token[i+1:]), []byte(s.mac(token[:i]))) {
		return 0, false
	}
	id, exp, _ := strings.Cut(token[:i], ".")
	until, err1 := strconv.ParseInt(exp, 10, 64)
	n, err2 := strconv.ParseInt(id, 10, 64)
	return n, err1 == nil && err2 == nil && s.now().Unix() < until
}

// ── 캐시 ─────────────────────────────────────────────────

type Cache struct {
	ID       int64  `json:"id"`
	Scope    string `json:"scope"`
	Key      string `json:"key"`
	Version  string `json:"version"`
	Size     int64  `json:"size"`
	Created  int64  `json:"created"`
	LastUsed int64  `json:"last_used"`
	Hits     int    `json:"hits"`
	blob     string
}

const cacheColumns = `id, scope, key, version, size, blob, created, last_used, hits`

func scanCache(r interface{ Scan(...any) error }) (Cache, error) {
	var c Cache
	err := r.Scan(&c.ID, &c.Scope, &c.Key, &c.Version, &c.Size, &c.blob, &c.Created, &c.LastUsed, &c.Hits)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return c, err
}

// HasCache 는 이 범위에 같은 키가 이미 있는지 본다. 캐시는 한 번 저장하면 바뀌지 않는다.
func (s *Store) HasCache(ctx context.Context, repo int64, scope, key, version string) bool {
	var n int
	_ = s.db.QueryRowContext(ctx, `SELECT 1 FROM caches WHERE repo_id = ? AND scope = ? AND key = ? AND version = ?`, repo, scope, key, version).Scan(&n)
	return n == 1
}

// SaveCache 는 캐시를 저장하고, 저장소 상한을 넘으면 오래 안 쓴 것부터 지운다.
func (s *Store) SaveCache(ctx context.Context, repo int64, scope, key, version string, limit, quota int64, body io.Reader) (Cache, error) {
	tmp, size, _, err := s.receive(body, limit)
	if err != nil {
		return Cache{}, err
	}
	defer os.Remove(tmp)
	s.open.Lock()
	defer s.open.Unlock()
	if s.HasCache(ctx, repo, scope, key, version) {
		return Cache{}, ErrExists
	}
	blob, err := s.place("caches", tmp)
	if err != nil {
		return Cache{}, err
	}
	now := s.now().Unix()
	c, err := scanCache(s.db.QueryRowContext(ctx, `INSERT INTO caches (repo_id, scope, key, version, size, blob, created, last_used)
		VALUES (?,?,?,?,?,?,?,?) RETURNING `+cacheColumns, repo, scope, key, version, size, blob, now, now))
	if err != nil {
		s.drop("caches", blob)
		return c, err
	}
	return c, s.trimCaches(ctx, repo, quota, c.ID)
}

func (s *Store) trimCaches(ctx context.Context, repo, quota, keep int64) error {
	list, used, err := s.Caches(ctx, repo)
	if err != nil {
		return err
	}
	for i := len(list) - 1; i >= 0 && used > quota; i-- {
		if list[i].ID == keep {
			continue
		}
		if err := s.deleteCache(ctx, list[i]); err != nil {
			return err
		}
		used -= list[i].Size
	}
	return nil
}

// Caches 는 최근에 쓴 순서다.
func (s *Store) Caches(ctx context.Context, repo int64) ([]Cache, int64, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+cacheColumns+` FROM caches WHERE repo_id = ? ORDER BY last_used DESC, id DESC`, repo)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []Cache{}
	var used int64
	for rows.Next() {
		c, err := scanCache(rows)
		if err != nil {
			return nil, 0, err
		}
		used += c.Size
		out = append(out, c)
	}
	return out, used, rows.Err()
}

// FindCache 는 범위 순서(내 브랜치 → 대상 브랜치 → 기본 브랜치)로 찾는다. 범위마다 첫 키는 정확히,
// 그다음 키들은 앞부분이 같은 것 중 가장 새것을 고른다.
func (s *Store) FindCache(ctx context.Context, repo int64, scopes, keys []string, version string) (Cache, bool, error) {
	for _, scope := range scopes {
		for i, key := range keys {
			q, arg := `key = ?`, key
			if i > 0 {
				q, arg = `substr(key, 1, length(?)) = ?`, key
			}
			args := []any{repo, scope, version, arg}
			if i > 0 {
				args = append(args, arg)
			}
			c, err := scanCache(s.db.QueryRowContext(ctx, `SELECT `+cacheColumns+` FROM caches WHERE repo_id = ? AND scope = ? AND version = ? AND `+q+` ORDER BY id DESC LIMIT 1`, args...))
			if errors.Is(err, ErrNotFound) {
				continue
			}
			if err != nil {
				return c, false, err
			}
			_, _ = s.db.ExecContext(ctx, `UPDATE caches SET last_used = ?, hits = hits + 1 WHERE id = ?`, s.now().Unix(), c.ID)
			return c, i == 0, nil
		}
	}
	return Cache{}, false, ErrNotFound
}

func (s *Store) OpenCache(c Cache) (*os.File, error) {
	return os.Open(filepath.Join(s.dir, "caches", c.blob))
}

func (s *Store) deleteCache(ctx context.Context, c Cache) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM caches WHERE id = ?`, c.ID); err != nil {
		return err
	}
	s.drop("caches", c.blob)
	return nil
}

func (s *Store) DeleteCache(ctx context.Context, repo, id int64) error {
	c, err := scanCache(s.db.QueryRowContext(ctx, `SELECT `+cacheColumns+` FROM caches WHERE repo_id = ? AND id = ?`, repo, id))
	if err != nil {
		return err
	}
	return s.deleteCache(ctx, c)
}

// ── 요약·주석·출력값 ──────────────────────────────────────

type Summary struct {
	Workflow    string `json:"workflow"`
	WorkflowPID int    `json:"workflow_pid"`
	Step        string `json:"step"`
	StepPID     int    `json:"step_pid"`
	Body        string `json:"body"`
	Created     int64  `json:"created"`
}

func (s *Store) AddSummary(ctx context.Context, at Where, body string, perRun int) error {
	var used sql.NullInt64
	if err := s.db.QueryRowContext(ctx, `SELECT SUM(length(body)) FROM summaries WHERE pipeline_id = ?`, at.PipelineID).Scan(&used); err != nil {
		return err
	}
	if int(used.Int64)+len(body) > perRun {
		return ErrTooLarge
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO summaries (pipeline_id, workflow, workflow_pid, step, step_pid, body, created) VALUES (?,?,?,?,?,?,?)`,
		at.PipelineID, at.Workflow, at.WorkflowPID, at.Step, at.StepPID, body, s.now().Unix())
	return err
}

func (s *Store) Summaries(ctx context.Context, pipelineID int64) ([]Summary, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT workflow, workflow_pid, step, step_pid, body, created FROM summaries WHERE pipeline_id = ? ORDER BY workflow_pid, step_pid, id`, pipelineID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Summary{}
	for rows.Next() {
		var m Summary
		if err := rows.Scan(&m.Workflow, &m.WorkflowPID, &m.Step, &m.StepPID, &m.Body, &m.Created); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

type Annotation struct {
	Workflow    string `json:"workflow"`
	WorkflowPID int    `json:"workflow_pid"`
	Step        string `json:"step"`
	StepPID     int    `json:"step_pid"`
	Level       string `json:"level"`
	Path        string `json:"path,omitempty"`
	Line        int    `json:"line,omitempty"`
	Col         int    `json:"col,omitempty"`
	Title       string `json:"title,omitempty"`
	Message     string `json:"message"`
	LogLine     int    `json:"log_line,omitempty"` // 1부터. 0 이면 로그가 아니라 arc annotate 로 남긴 것
}

func (s *Store) AddAnnotations(ctx context.Context, at Where, list []Annotation, perStep int) error {
	var have int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM annotations WHERE pipeline_id = ? AND step_pid = ?`, at.PipelineID, at.StepPID).Scan(&have); err != nil {
		return err
	}
	return s.tx(ctx, func(tx *sql.Tx) error {
		for i, a := range list {
			if have+i >= perStep {
				break
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO annotations (pipeline_id, workflow, workflow_pid, step, step_pid, level, path, line, col, title, message, log_line, created)
				VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`, at.PipelineID, at.Workflow, at.WorkflowPID, at.Step, at.StepPID,
				a.Level, a.Path, a.Line, a.Col, a.Title, a.Message, a.LogLine, s.now().Unix()); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) Annotations(ctx context.Context, pipelineID int64) ([]Annotation, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT workflow, workflow_pid, step, step_pid, level, path, line, col, title, message, log_line FROM annotations
		WHERE pipeline_id = ? ORDER BY CASE level WHEN 'error' THEN 0 WHEN 'warning' THEN 1 ELSE 2 END, step_pid, id`, pipelineID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Annotation{}
	for rows.Next() {
		var a Annotation
		if err := rows.Scan(&a.Workflow, &a.WorkflowPID, &a.Step, &a.StepPID, &a.Level, &a.Path, &a.Line, &a.Col, &a.Title, &a.Message, &a.LogLine); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) tx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // Commit 뒤에는 아무 일도 하지 않는다
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) SetOutputs(ctx context.Context, at Where, values map[string]string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		for k, v := range values {
			if _, err := tx.ExecContext(ctx, `INSERT INTO outputs (pipeline_id, workflow, key, value) VALUES (?,?,?,?)
				ON CONFLICT DO UPDATE SET value = excluded.value`, at.PipelineID, at.Workflow, k, v); err != nil {
				return err
			}
		}
		return nil
	})
}

// Output 은 가까운 실행부터 찾는다. 실패한 작업만 다시 돌리면 앞 실행의 값을 쓴다.
func (s *Store) Output(ctx context.Context, pipelines []int64, workflow, key string) (string, error) {
	for _, id := range pipelines {
		var v string
		err := s.db.QueryRowContext(ctx, `SELECT value FROM outputs WHERE pipeline_id = ? AND workflow = ? AND key = ?`, id, workflow, key).Scan(&v)
		if err == nil || !errors.Is(err, sql.ErrNoRows) {
			return v, err
		}
	}
	return "", ErrNotFound
}

// ── 테스트 결과 ──────────────────────────────────────────

type TestCase = junit.TestCase

type TestRun struct {
	ID          int64      `json:"id"`
	Number      int64      `json:"number"`
	Workflow    string     `json:"workflow"`
	WorkflowPID int        `json:"workflow_pid"`
	Step        string     `json:"step"`
	StepPID     int        `json:"step_pid"`
	Name        string     `json:"name"`
	Total       int        `json:"total"`
	Failed      int        `json:"failed"`
	Skipped     int        `json:"skipped"`
	DurationMS  int64      `json:"duration_ms"`
	Created     int64      `json:"created"`
	Cases       []TestCase `json:"cases,omitempty"`
}

func (s *Store) AddTests(ctx context.Context, at Where, name string, cases []TestCase) (TestRun, error) {
	t := TestRun{Number: at.Number, Workflow: at.Workflow, WorkflowPID: at.WorkflowPID, Step: at.Step, StepPID: at.StepPID, Name: name, Total: len(cases), Created: s.now().Unix()}
	for _, c := range cases {
		t.DurationMS += c.DurationMS
		switch c.Status {
		case "failed":
			t.Failed++
		case "skipped":
			t.Skipped++
		}
	}
	err := s.tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `INSERT INTO test_runs (repo_id, pipeline_id, number, workflow, workflow_pid, step, step_pid, name, total, failed, skipped, duration_ms, created)
			VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`, at.RepoID, at.PipelineID, at.Number, at.Workflow, at.WorkflowPID, at.Step, at.StepPID, name, t.Total, t.Failed, t.Skipped, t.DurationMS, t.Created)
		if err != nil {
			return err
		}
		if t.ID, err = res.LastInsertId(); err != nil {
			return err
		}
		ins, err := tx.PrepareContext(ctx, `INSERT INTO test_cases (test_run_id, suite, name, file, status, duration_ms, message) VALUES (?,?,?,?,?,?,?)`)
		if err != nil {
			return err
		}
		defer ins.Close()
		for _, c := range cases {
			if _, err := ins.ExecContext(ctx, t.ID, c.Suite, c.Name, c.File, c.Status, c.DurationMS, c.Message); err != nil {
				return err
			}
		}
		return nil
	})
	return t, err
}

const testRunColumns = `id, number, workflow, workflow_pid, step, step_pid, name, total, failed, skipped, duration_ms, created`

func (s *Store) testRuns(ctx context.Context, where string, args ...any) ([]TestRun, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+testRunColumns+` FROM test_runs WHERE `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TestRun{}
	for rows.Next() {
		var t TestRun
		if err := rows.Scan(&t.ID, &t.Number, &t.Workflow, &t.WorkflowPID, &t.Step, &t.StepPID, &t.Name, &t.Total, &t.Failed, &t.Skipped, &t.DurationMS, &t.Created); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// RunTests 는 한 실행의 결과다. 통과한 것은 느린 순서로 일부만 싣는다.
func (s *Store) RunTests(ctx context.Context, pipelineID int64) ([]TestRun, error) {
	runs, err := s.testRuns(ctx, `pipeline_id = ? ORDER BY id`, pipelineID)
	if err != nil {
		return nil, err
	}
	for i := range runs {
		runs[i].Cases, err = s.cases(ctx, `test_run_id = ? ORDER BY CASE status WHEN 'failed' THEN 0 WHEN 'passed' THEN 1 ELSE 2 END, duration_ms DESC LIMIT 500`, runs[i].ID)
		if err != nil {
			return nil, err
		}
	}
	return runs, nil
}

func (s *Store) cases(ctx context.Context, where string, args ...any) ([]TestCase, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT suite, name, file, status, duration_ms, message FROM test_cases WHERE `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TestCase{}
	for rows.Next() {
		var c TestCase
		if err := rows.Scan(&c.Suite, &c.Name, &c.File, &c.Status, &c.DurationMS, &c.Message); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

type TestHistory struct {
	Suite  string  `json:"suite"`
	Name   string  `json:"name"`
	Runs   int     `json:"runs"`
	Failed int     `json:"failed"`
	Flips  int     `json:"flips"` // 통과↔실패가 바뀐 횟수. 많으면 불안정한 테스트다
	AvgMS  float64 `json:"avg_ms"`
	Last   int64   `json:"last_failed_number"`
}

// TestReport 는 저장소의 최근 결과 추이와, 자주 실패하거나 느린 테스트다.
func (s *Store) TestReport(ctx context.Context, repo, after int64) (map[string]any, error) {
	runs, err := s.testRuns(ctx, `repo_id = ? AND created >= ? ORDER BY id DESC LIMIT 200`, repo, after)
	if err != nil {
		return nil, err
	}
	query := func(having, order string) ([]TestHistory, error) {
		rows, err := s.db.QueryContext(ctx, `
			WITH c AS (
				SELECT c.suite, c.name, c.status, c.duration_ms, r.number,
					LAG(c.status) OVER (PARTITION BY c.suite, c.name ORDER BY r.id) AS prev
				FROM test_cases c JOIN test_runs r ON r.id = c.test_run_id
				WHERE r.repo_id = ? AND r.created >= ? AND c.status <> 'skipped')
			SELECT suite, name, COUNT(*) AS runs, SUM(status = 'failed') AS failed, SUM(prev IS NOT NULL AND prev <> status) AS flips,
				AVG(duration_ms) AS avg_ms, COALESCE(MAX(CASE WHEN status = 'failed' THEN number END), 0)
			FROM c GROUP BY suite, name `+having+` ORDER BY `+order+` LIMIT 25`, repo, after)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		out := []TestHistory{}
		for rows.Next() {
			var h TestHistory
			if err := rows.Scan(&h.Suite, &h.Name, &h.Runs, &h.Failed, &h.Flips, &h.AvgMS, &h.Last); err != nil {
				return nil, err
			}
			out = append(out, h)
		}
		return out, rows.Err()
	}
	failing, err := query(`HAVING failed > 0`, `flips DESC, failed DESC, name`)
	if err != nil {
		return nil, err
	}
	slow, err := query(``, `avg_ms DESC, name`)
	if err != nil {
		return nil, err
	}
	return map[string]any{"runs": runs, "failing": failing, "slowest": slow}, nil
}

// ── 워크플로 설정 ────────────────────────────────────────

func (s *Store) SetWorkflowDisabled(ctx context.Context, repo int64, name, user string, off bool) error {
	if !off {
		_, err := s.db.ExecContext(ctx, `DELETE FROM disabled_workflows WHERE repo_id = ? AND name = ?`, repo, name)
		return err
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO disabled_workflows (repo_id, name, by_user, at) VALUES (?,?,?,?) ON CONFLICT DO NOTHING`, repo, name, user, s.now().Unix())
	return err
}

func (s *Store) DisabledWorkflows(ctx context.Context, repo int64) (map[string]bool, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT name FROM disabled_workflows WHERE repo_id = ?`, repo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		out[n] = true
	}
	return out, rows.Err()
}

// SetInputs 는 한 브랜치에서 본 수동 실행 입력 정의를 통째로 바꾼다.
func (s *Store) SetInputs(ctx context.Context, repo int64, branch string, specs map[string]json.RawMessage) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM workflow_inputs WHERE repo_id = ? AND branch = ?`, repo, branch); err != nil {
			return err
		}
		for name, spec := range specs {
			if _, err := tx.ExecContext(ctx, `INSERT INTO workflow_inputs (repo_id, branch, workflow, spec) VALUES (?,?,?,?)`, repo, branch, name, string(spec)); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) Inputs(ctx context.Context, repo int64, branch string) (map[string]json.RawMessage, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT workflow, spec FROM workflow_inputs WHERE repo_id = ? AND branch = ?`, repo, branch)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]json.RawMessage{}
	for rows.Next() {
		var name, spec string
		if err := rows.Scan(&name, &spec); err != nil {
			return nil, err
		}
		out[name] = json.RawMessage(spec)
	}
	return out, rows.Err()
}

// SaveSources 는 hub 가 고치기 전의 원본 워크플로 파일이다. 화면의 "워크플로 파일"에 이것을 보여 준다.
func (s *Store) SaveSources(ctx context.Context, pipelineID int64, files map[string]string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		for name, body := range files {
			if _, err := tx.ExecContext(ctx, `INSERT INTO sources (pipeline_id, name, body) VALUES (?,?,?) ON CONFLICT DO UPDATE SET body = excluded.body`, pipelineID, name, body); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) Sources(ctx context.Context, pipelineID int64) (map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT name, body FROM sources WHERE pipeline_id = ?`, pipelineID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var name, body string
		if err := rows.Scan(&name, &body); err != nil {
			return nil, err
		}
		out[name] = body
	}
	return out, rows.Err()
}

// ── 뒤처리와 청소 ────────────────────────────────────────

func (s *Store) Ingested(ctx context.Context, pipelineID int64) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT 1 FROM ingested WHERE pipeline_id = ?`, pipelineID).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return n == 1, err
}

func (s *Store) MarkIngested(ctx context.Context, pipelineID, finished int64) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO ingested (pipeline_id, finished) VALUES (?,?) ON CONFLICT DO NOTHING`, pipelineID, finished)
	return err
}

func (s *Store) LastIngested(ctx context.Context) (int64, error) {
	var at sql.NullInt64
	err := s.db.QueryRowContext(ctx, `SELECT MAX(finished) FROM ingested`).Scan(&at)
	return at.Int64, err
}

// KnownRuns 는 자료가 남아 있는 실행들이다.
func (s *Store) KnownRuns(ctx context.Context) ([]int64, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT pipeline_id FROM artifacts UNION SELECT pipeline_id FROM summaries UNION SELECT pipeline_id FROM annotations
		UNION SELECT pipeline_id FROM test_runs UNION SELECT pipeline_id FROM outputs UNION SELECT pipeline_id FROM sources`)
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

// DropRun 은 지운 실행의 자료를 같이 지운다.
func (s *Store) DropRun(ctx context.Context, pipelineID int64) error {
	list, err := s.RunArtifacts(ctx, pipelineID)
	if err != nil {
		return err
	}
	for _, a := range list {
		if err := s.DeleteArtifact(ctx, a); err != nil {
			return err
		}
	}
	return s.tx(ctx, func(tx *sql.Tx) error {
		for _, t := range []string{"summaries", "annotations", "test_runs", "outputs", "sources"} {
			if _, err := tx.ExecContext(ctx, `DELETE FROM `+t+` WHERE pipeline_id = ?`, pipelineID); err != nil {
				return err
			}
		}
		return nil
	})
}

// Clean 은 기한이 지난 아티팩트, 오래 안 쓴 캐시, 오래된 테스트 상세를 지운다.
func (s *Store) Clean(ctx context.Context, cacheIdle, testKeep time.Duration) (artifacts, caches int, err error) {
	now := s.now()
	old, err := s.artifacts(ctx, `expires < ?`, now.Unix())
	if err != nil {
		return 0, 0, err
	}
	for _, a := range old {
		if err := s.DeleteArtifact(ctx, a); err != nil {
			return artifacts, 0, err
		}
		artifacts++
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+cacheColumns+` FROM caches WHERE last_used < ?`, now.Add(-cacheIdle).Unix())
	if err != nil {
		return artifacts, 0, err
	}
	var idle []Cache
	for rows.Next() {
		c, serr := scanCache(rows)
		if serr != nil {
			rows.Close()
			return artifacts, 0, serr
		}
		idle = append(idle, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return artifacts, 0, err
	}
	for _, c := range idle {
		if err := s.deleteCache(ctx, c); err != nil {
			return artifacts, caches, err
		}
		caches++
	}
	_, err = s.db.ExecContext(ctx, `DELETE FROM test_runs WHERE created < ?`, now.Add(-testKeep).Unix())
	return artifacts, caches, err
}
