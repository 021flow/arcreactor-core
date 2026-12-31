package prune_test

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/021flow/arcreactor_core/internal/prune"
	"github.com/021flow/arcreactor_core/internal/wptest"
)

const day = 24 * 60 * 60

// add 는 실행 하나와 그에 딸린 작업·단계·로그·설정을 넣는다.
func add(id, repo int64, event, status string, created, config int64) string {
	return fmt.Sprintf(`INSERT INTO pipelines (id, repo_id, number, event, status, created) VALUES (%[1]d,%[2]d,%[1]d,'%[3]s','%[4]s',%[5]d);
		INSERT INTO workflows (id, pipeline_id, pid, name, state) VALUES (%[1]d,%[1]d,1,'monitor','success');
		INSERT INTO steps (id, pipeline_id, pid, ppid, name) VALUES (%[1]d,%[1]d,2,1,'check');
		INSERT INTO log_entries (step_id, line, data) VALUES (%[1]d,0,'a'),(%[1]d,1,'b');
		INSERT INTO pipeline_configs (config_id, pipeline_id) VALUES (%[6]d,%[1]d)`, id, repo, event, status, created, config)
}

func ids(t *testing.T, db *sql.DB, q string) []int64 {
	t.Helper()
	rows, err := db.Query(q)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		out = append(out, id)
	}
	return out
}

func TestRun(t *testing.T) {
	now := int64(100 * day)
	old, fresh := now-31*day, now-29*day
	_, path := wptest.NewAt(t,
		`INSERT INTO repos (id, full_name) VALUES (1,'acme/site'), (2,'acme/other')`,
		`INSERT INTO configs (id, repo_id, hash, name) VALUES (1,1,'a','monitor'), (2,1,'b','monitor'), (3,2,'c','nightly')`,
		add(1, 1, "cron", "success", old, 1), // 지운다. 설정 1 은 이 실행만 쓴다
		add(2, 1, "cron", "failure", old, 2), // 지운다. 설정 2 는 다른 실행도 쓴다
		add(3, 1, "push", "success", old, 2), // cron 이 아니다
		add(4, 1, "cron", "running", old, 2), // 아직 돈다
		add(5, 2, "cron", "success", old, 3), // 고르지 않은 저장소
		add(6, 1, "cron", "success", fresh, 2),
		add(7, 1, "cron", "success", old, 2), // 오래됐지만 최신 두 개에 든다
	)
	opt := prune.Options{Repos: []string{" acme/site", "acme/gone"}, Keep: 30 * day * time.Second, Min: 2, Now: func() time.Time { return time.Unix(now, 0) }}
	for i, want := range []int{2, 0} {
		if n, err := prune.Run(context.Background(), path, opt); err != nil || n != want {
			t.Fatalf("%d번째: %d개, %v", i+1, n, err)
		}
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	left := []int64{3, 4, 5, 6, 7}
	for _, q := range []string{
		`SELECT id FROM pipelines ORDER BY id`, `SELECT pipeline_id FROM workflows ORDER BY 1`, `SELECT pipeline_id FROM steps ORDER BY 1`,
		`SELECT DISTINCT step_id FROM log_entries ORDER BY 1`, `SELECT pipeline_id FROM pipeline_configs ORDER BY 1`,
	} {
		if got := ids(t, db, q); !slices.Equal(got, left) {
			t.Errorf("%s: %v", q, got)
		}
	}
	if got := ids(t, db, `SELECT id FROM configs ORDER BY id`); !slices.Equal(got, []int64{2, 3}) {
		t.Errorf("남은 설정 %v", got)
	}
}

func TestRefusesUnsafe(t *testing.T) {
	_, path := wptest.NewAt(t)
	for _, o := range []prune.Options{{Keep: time.Hour}, {Min: 5}} {
		o.Now = time.Now
		if _, err := prune.Run(context.Background(), path, o); err == nil {
			t.Errorf("%+v 를 받아들였다", o)
		}
	}
	// 경로가 틀리면 빈 DB 를 만들지 않고 실패한다
	missing := filepath.Join(t.TempDir(), "none.sqlite")
	if _, err := prune.Run(context.Background(), missing, prune.Options{Repos: []string{"a/b"}, Keep: time.Hour, Min: 1, Now: time.Now}); err == nil {
		t.Error("없는 DB 인데 성공했다")
	}
}
