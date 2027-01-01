package wp_test

import (
	"context"
	"database/sql"
	"slices"
	"testing"

	"github.com/021flow/arcreactor-core/internal/wp"
	"github.com/021flow/arcreactor-core/internal/wptest"
)

func numbers(t *testing.T, db *wp.DB, f wp.Filter) []int64 {
	t.Helper()
	if f.Limit == 0 {
		f.Limit = 50
	}
	runs, total, err := db.Runs(context.Background(), f)
	if err != nil {
		t.Fatal(err)
	}
	out := []int64{}
	for _, r := range runs {
		out = append(out, r.Number)
	}
	if f.Offset == 0 && len(runs) < f.Limit && total != len(runs) {
		t.Errorf("전체 개수 %d, 받은 것 %d", total, len(runs))
	}
	return out
}

func TestRunsFilter(t *testing.T) {
	db := wptest.New(t, wptest.Fixture...)
	one := []int64{1}
	for name, c := range map[string]struct {
		f    wp.Filter
		want []int64
	}{
		"저장소만":         {wp.Filter{Repos: one}, []int64{3, 2, 1}},
		"권한 없음":        {wp.Filter{}, []int64{}},
		"워크플로":         {wp.Filter{Repos: one, Workflow: "check"}, []int64{2, 1}},
		"워크플로의 결과":     {wp.Filter{Repos: one, Workflow: "check", Status: []string{"failure"}}, []int64{}},
		"매트릭스 중 하나 실패": {wp.Filter{Repos: one, Workflow: "test", Status: []string{"failure"}}, []int64{2}},
		"실행의 결과":       {wp.Filter{Repos: one, Status: []string{"failure", "running"}}, []int64{3, 2}},
		"작성자·이벤트":      {wp.Filter{Repos: one, Actor: "lee", Event: []string{"pull_request"}}, []int64{3, 2}},
		"PR 번호":        {wp.Filter{Repos: one, PR: 83}, []int64{3, 2}},
		"PR 번호 앞부분":    {wp.Filter{Repos: one, PR: 8}, []int64{}},
		"실행 번호 검색":     {wp.Filter{Repos: one, Query: "#2"}, []int64{2}},
		"밑줄은 글자 그대로":   {wp.Filter{Repos: one, Query: "x_l"}, []int64{3, 2}},
		"퍼센트는 글자 그대로":  {wp.Filter{Repos: one, Query: "0%"}, []int64{1}},
		"커밋 검색":        {wp.Filter{Repos: one, Query: "aaaa"}, []int64{1}},
		"쪽 나누기":        {wp.Filter{Repos: one, Limit: 1, Offset: 1}, []int64{2}},
	} {
		if got := numbers(t, db, c.f); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, 원하는 값 %v", name, got, c.want)
		}
	}
}

func TestLatestCron(t *testing.T) {
	db := wptest.New(t, append(slices.Clone(wptest.Fixture), `INSERT INTO pipelines (id, repo_id, number, event, status, created, cron) VALUES
		(30,1,4,'cron','success',4000,'monitor'), (31,1,5,'cron','failure',4100,'monitor'), (32,1,6,'cron','success',4200,'nightly'),
		(33,2,2,'cron','success',4300,'monitor'), (34,1,7,'cron','success',4400,'monitor'), (35,1,8,NULL,'success',4500,NULL)`)...)
	if got := numbers(t, db, wp.Filter{Repos: []int64{1, 2}, LatestCron: true}); !slices.Equal(got, []int64{8, 7, 2, 6, 1, 3, 2, 1}) {
		t.Errorf("예약 작업마다 하나씩이어야 한다: %v", got)
	}
	if got := numbers(t, db, wp.Filter{Repos: []int64{1}, LatestCron: true, Event: []string{"cron"}}); !slices.Equal(got, []int64{7, 6}) {
		t.Errorf("이벤트와 같이 거르기: %v", got)
	}
	if got := numbers(t, db, wp.Filter{Repos: []int64{1}}); len(got) != 8 {
		t.Errorf("평소에는 전부 보여야 한다: %v", got)
	}
}

func TestRunTree(t *testing.T) {
	db := wptest.New(t, wptest.Fixture...)
	r, err := db.Run(context.Background(), 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Workflows) != 4 || r.Workflows[2].Environ["NODE"] != "22" || len(r.Workflows[2].Children) != 1 || r.Workflows[2].Children[0].ExitCode != 1 {
		t.Errorf("워크플로 구조가 다르다: %+v", r.Workflows)
	}
	if !slices.Equal(r.Workflows[3].DependsOn, []string{"test"}) {
		t.Errorf("depends_on %v", r.Workflows[3].DependsOn)
	}
	if _, err := db.Run(context.Background(), 1, 99); err != wp.ErrNotFound {
		t.Errorf("없는 실행: %v", err)
	}
}

func TestAttemptsAndParents(t *testing.T) {
	db := wptest.New(t, wptest.Fixture...)
	for _, n := range []int64{2, 3} { // 원본에서 보든 재실행에서 보든 같은 묶음이다
		runs, err := db.Attempts(context.Background(), 1, n)
		if err != nil || len(runs) != 2 || runs[0].Number != 2 || runs[1].Number != 3 {
			t.Errorf("#%d 의 시도: %v %v", n, runs, err)
		}
	}
	ids, err := db.Parents(context.Background(), 1, 3)
	if err != nil || !slices.Equal(ids, []int64{12, 11}) {
		t.Errorf("원본 %v %v", ids, err)
	}
}

func TestMissing(t *testing.T) {
	db := wptest.New(t, wptest.Fixture...)
	ids, err := db.Missing(context.Background(), []int64{10, 11, 999})
	if err != nil || !slices.Equal(ids, []int64{999}) {
		t.Errorf("%v %v", ids, err)
	}
	db.Close()
	if ids, err := db.Missing(context.Background(), []int64{10}); err == nil || ids != nil {
		t.Errorf("읽지 못했으면 아무것도 지우면 안 된다: %v %v", ids, err)
	}
}

func TestAgentsQueueWorkflows(t *testing.T) {
	db := wptest.New(t, wptest.Fixture...)
	ctx := context.Background()
	agents, err := db.Agents(ctx)
	if err != nil || len(agents) != 1 || agents[0].Labels["pool"] != "linux" {
		t.Errorf("실행기 %+v %v", agents, err)
	}
	queue, err := db.Queue(ctx)
	if err != nil || len(queue) != 1 || queue[0].Number != 3 || queue[0].Repo != "acme/app" {
		t.Errorf("대기열 %+v %v", queue, err)
	}
	flows, err := db.Workflows(ctx, 1)
	if err != nil || len(flows) != 3 || flows[2].Name != "test" || flows[2].State != "running" || flows[2].Runs != 3 {
		t.Errorf("워크플로 %+v %v", flows, err)
	}
	facets, err := db.Facets(ctx, []int64{1})
	if err != nil || len(facets["actors"]) != 2 || facets["actors"][0].Value != "lee" || facets["actors"][0].Count != 2 {
		t.Errorf("거르기 목록 %+v %v", facets, err)
	}
}

// 로그를 받는 쪽이 아무리 느려도 Woodpecker 의 쓰기를 막지 않는다.
func TestLogDoesNotBlockWriter(t *testing.T) {
	big := `INSERT INTO log_entries (step_id, line, time, data) WITH RECURSIVE n(i) AS (SELECT 0 UNION ALL SELECT i + 1 FROM n WHERE i < 4999) SELECT 1001, i, i, 'line ' || i FROM n`
	db, path := wptest.NewAt(t, append(slices.Clone(wptest.Fixture), big)...)
	writer, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(0)")
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	next := 0
	err = db.Log(context.Background(), 1001, func(line int, _ int64, data []byte) bool {
		if line != next {
			t.Fatalf("%d 번째 줄 자리에 %d", next, line)
		}
		if next++; line%1999 == 0 {
			if _, err := writer.Exec(`UPDATE steps SET state = 'success' WHERE id = 1200`); err != nil {
				t.Fatalf("%d 번째 줄을 넘기는 동안 쓰지 못했다: %v", line, err)
			}
		}
		return true
	})
	if err != nil || next != 5000 {
		t.Errorf("%d줄 %v", next, err)
	}
}
