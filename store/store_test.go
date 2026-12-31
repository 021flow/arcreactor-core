package store

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

var ctx = context.Background()

func anyFile(string) (int, error) { return 1, nil }

func TestArtifactReplaceExpireSign(t *testing.T) {
	s := open(t)
	at := Where{RepoID: 1, PipelineID: 10, Number: 1, Workflow: "w", Step: "s"}
	a, err := s.SaveArtifact(ctx, at, "dist", time.Hour, 100, strings.NewReader("하나"), anyFile)
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.SaveArtifact(ctx, at, "dist", time.Hour, 100, strings.NewReader("둘째 것"), anyFile)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(s.ArtifactPath(a)); !errors.Is(err, os.ErrNotExist) {
		t.Error("바뀐 옛 파일이 남았다")
	}
	if l, _ := s.RunArtifacts(ctx, 10); len(l) != 1 || l[0].SHA256 != b.SHA256 {
		t.Errorf("%+v", l)
	}
	if _, err := s.SaveArtifact(ctx, at, "big", time.Hour, 3, strings.NewReader("1234"), anyFile); !errors.Is(err, ErrTooLarge) {
		t.Errorf("상한: %v", err)
	}

	tok := s.SignArtifact(b.ID, time.Minute)
	if id, ok := s.VerifyArtifact(tok); !ok || id != b.ID {
		t.Error("주소표가 맞아야 한다")
	}
	for _, bad := range []string{"", "x", strings.Replace(tok, ".", ".9", 1), "2" + tok[1:], tok + "x"} {
		if id, ok := s.VerifyArtifact(bad); ok {
			t.Errorf("고친 주소표가 통했다: %q → %d", bad, id)
		}
	}
	s.now = func() time.Time { return time.Now().Add(2 * time.Hour) }
	if _, ok := s.VerifyArtifact(tok); ok {
		t.Error("기한이 지난 주소표가 통했다")
	}
	if n, _, err := s.Clean(ctx, time.Hour, time.Hour); n != 1 || err != nil {
		t.Errorf("청소 %d %v", n, err)
	}
	if _, err := os.Stat(s.ArtifactPath(b)); !errors.Is(err, os.ErrNotExist) {
		t.Error("청소한 파일이 남았다")
	}
	if left, _ := os.ReadDir(s.dir + "/tmp"); len(left) != 0 {
		t.Errorf("임시 파일이 남았다: %v", left)
	}
}

func save(t *testing.T, s *Store, scope, key, body string) {
	t.Helper()
	if _, err := s.SaveCache(ctx, 1, scope, key, "v", 100, 20, strings.NewReader(body)); err != nil {
		t.Fatal(err)
	}
}

func TestCacheScopeAndPrefix(t *testing.T) {
	s := open(t)
	save(t, s, "heads/main", "npm-aaa", "1")
	save(t, s, "heads/main", "npm-bbb", "2")
	save(t, s, "pr-9", "npm-ccc", "3")

	if _, err := s.SaveCache(ctx, 1, "heads/main", "npm-aaa", "v", 100, 20, strings.NewReader("다른 내용")); !errors.Is(err, ErrExists) {
		t.Errorf("캐시는 바뀌지 않아야 한다: %v", err)
	}
	find := func(scopes, keys []string, version string) string {
		c, exact, err := s.FindCache(ctx, 1, scopes, keys, version)
		if err != nil {
			return "없음"
		}
		if exact {
			return "=" + c.Key
		}
		return c.Key
	}
	main := []string{"heads/main"}
	for _, c := range []struct {
		scopes, keys []string
		version      string
		want         string
	}{
		{main, []string{"npm-aaa"}, "v", "=npm-aaa"},
		{main, []string{"npm-"}, "v", "없음"},                 // 첫 키는 정확히 맞아야 한다
		{main, []string{"npm-zzz", "npm-"}, "v", "npm-bbb"}, // 앞부분은 가장 새것
		{main, []string{"npm-ccc"}, "v", "없음"},              // 다른 PR 의 캐시는 안 보인다
		{[]string{"pr-9", "heads/main"}, []string{"npm-aaa", "npm-"}, "v", "npm-ccc"},
		{main, []string{"npm-aaa"}, "v2", "없음"},  // 경로가 다르면 다른 캐시다
		{main, []string{"x", "npm_"}, "v", "없음"}, // 밑줄이 아무 글자로 통하면 안 된다
	} {
		if got := find(c.scopes, c.keys, c.version); got != c.want {
			t.Errorf("%v %v: %s, 원하는 값 %s", c.scopes, c.keys, got, c.want)
		}
	}
	if _, _, err := s.FindCache(ctx, 2, main, []string{"npm-aaa"}, "v"); !errors.Is(err, ErrNotFound) {
		t.Error("다른 저장소의 캐시가 보였다")
	}
}

func TestCacheQuotaDropsLeastRecent(t *testing.T) {
	s := open(t)
	at := time.Now()
	s.now = func() time.Time { at = at.Add(time.Second); return at }
	save(t, s, "b", "old", "12345678")
	save(t, s, "b", "used", "12345678")
	if _, _, err := s.FindCache(ctx, 1, []string{"b"}, []string{"old"}, "v"); err != nil {
		t.Fatal(err)
	}
	save(t, s, "b", "new", "12345678") // 상한 20: 가장 오래 안 쓴 used 가 빠진다
	list, used, err := s.Caches(ctx, 1)
	if err != nil || used != 16 || len(list) != 2 || list[0].Key != "new" || list[1].Key != "old" {
		t.Errorf("%+v %d %v", list, used, err)
	}
}

func TestTestReport(t *testing.T) {
	s := open(t)
	for i, st := range []string{"passed", "failed", "passed", "failed"} {
		_, err := s.AddTests(ctx, Where{RepoID: 1, PipelineID: int64(i), Number: int64(i + 1)}, "unit", []TestCase{
			{Suite: "a", Name: "흔들림", Status: st, DurationMS: 10}, {Suite: "a", Name: "느림", Status: "passed", DurationMS: 900}, {Suite: "a", Name: "안 함", Status: "skipped"},
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	r, err := s.TestReport(ctx, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	failing, slow := r["failing"].([]TestHistory), r["slowest"].([]TestHistory)
	if len(failing) != 1 || failing[0].Flips != 3 || failing[0].Failed != 2 || failing[0].Last != 4 {
		t.Errorf("%+v", failing)
	}
	if len(slow) != 2 || slow[0].Name != "느림" {
		t.Errorf("%+v", slow)
	}
	runs, err := s.RunTests(ctx, 1)
	if err != nil || len(runs) != 1 || runs[0].Failed != 1 || runs[0].Skipped != 1 || runs[0].Cases[0].Status != "failed" {
		t.Errorf("%+v %v", runs, err)
	}
	if ids, err := s.KnownRuns(ctx); err != nil || len(ids) != 4 {
		t.Errorf("%v %v", ids, err)
	}
	if err := s.DropRun(ctx, 1); err != nil {
		t.Fatal(err)
	}
	var left int
	if _ = s.db.QueryRow(`SELECT COUNT(*) FROM test_cases`).Scan(&left); left != 9 {
		t.Errorf("지운 실행의 테스트가 남았다: %d", left)
	}
}

func TestOutputsAndSummary(t *testing.T) {
	s := open(t)
	old, cur := Where{PipelineID: 1, Workflow: "build"}, Where{PipelineID: 2, Workflow: "build"}
	_ = s.SetOutputs(ctx, old, map[string]string{"tag": "v1", "only": "옛것"})
	_ = s.SetOutputs(ctx, cur, map[string]string{"tag": "v2"})
	if v, _ := s.Output(ctx, []int64{2, 1}, "build", "tag"); v != "v2" {
		t.Errorf("tag %q", v)
	}
	if v, _ := s.Output(ctx, []int64{2, 1}, "build", "only"); v != "옛것" {
		t.Errorf("only %q", v)
	}
	if _, err := s.Output(ctx, []int64{2, 1}, "build", "none"); !errors.Is(err, ErrNotFound) {
		t.Errorf("%v", err)
	}
	if err := s.AddSummary(ctx, cur, "12345", 8); err != nil {
		t.Fatal(err)
	}
	if err := s.AddSummary(ctx, cur, "6789", 8); !errors.Is(err, ErrTooLarge) {
		t.Errorf("한 실행의 상한: %v", err)
	}
}
