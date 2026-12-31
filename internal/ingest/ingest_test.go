package ingest

import (
	"context"
	"strings"
	"testing"

	"github.com/021flow/arcreactor_core/store"
	"github.com/021flow/arcreactor_core/internal/wptest"
)

func match(failed bool, log string) []store.Annotation {
	m := &Matcher{Failed: failed}
	for i, l := range strings.Split(log, "\n") {
		m.Line(i+1, l)
	}
	return m.Result(50)
}

func TestMatcher(t *testing.T) {
	log := strings.Join([]string{
		`::error file=src/a.ts,line=4,col=2,title=제목::첫 줄%0A둘째 줄`,
		"\x1b[31msrc/b.ts\x1b[0m(10,5): error TS2322: Type 'a' is not assignable.",
		`src/b.ts:12:3 - error TS1005: ';' expected.`,
		`/woodpecker/src/github.com/acme/app/src/c.tsx`,
		`  7:15  error    Unexpected any. Specify a different type  @typescript-eslint/no-explicit-any`,
		`  9:1   warning  Missing return type                       some/rule`,
		``,
		`  1:1  error  파일 이름이 없으면 무시`,
		`FAILED tests/test_x.py::test_login - AssertionError: 1 != 2`,
		` FAIL  src/app.test.ts > 로그인 > 틀린 비밀번호`,
		`main.go:14:6: undefined: foo`,
		`./lib/x.c:3:1: warning: unused variable`,
		`12:30:45 server: listening`,
		`https://example.com:443/path: ok`,
	}, "\n")
	got := match(true, log)
	want := []struct {
		level, path string
		line, log   int
		msg         string
	}{
		{"error", "src/a.ts", 4, 1, "첫 줄\n둘째 줄"},
		{"error", "src/b.ts", 10, 2, "TS2322: Type 'a' is not assignable."},
		{"error", "src/b.ts", 12, 3, "TS1005: ';' expected."},
		{"error", "src/c.tsx", 7, 5, "Unexpected any. Specify a different type"},
		{"error", "tests/test_x.py", 0, 9, "AssertionError: 1 != 2"},
		{"error", "src/app.test.ts", 0, 10, "로그인 > 틀린 비밀번호"},
		{"error", "main.go", 14, 11, "undefined: foo"},
		{"warning", "lib/x.c", 3, 12, "unused variable"},
	}
	if len(got) != len(want) {
		t.Fatalf("%d개, 원하는 개수 %d: %+v", len(got), len(want), got)
	}
	for i, w := range want {
		g := got[i]
		if g.Level != w.level || g.Path != w.path || g.Line != w.line || g.LogLine != w.log || g.Message != w.msg {
			t.Errorf("%d: %+v, 원하는 값 %+v", i, g, w)
		}
	}
}

func TestPassedStepHasNoToolErrors(t *testing.T) {
	got := match(false, "main.go:14:6: undefined: foo\nsrc/b.ts(1,2): error TS1: x\n::error::직접 남긴 것")
	if len(got) != 2 || got[0].Message != "직접 남긴 것" || got[1].Level != "warning" {
		t.Errorf("%+v", got)
	}
}

func TestDuplicatesCollapse(t *testing.T) {
	if got := match(true, "a.go:1:1: x\na.go:1:1: x"); len(got) != 1 {
		t.Errorf("%+v", got)
	}
}

func TestOnce(t *testing.T) {
	db := wptest.New(t, wptest.Fixture...)
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	g := &Ingester{WP: db, Store: st}
	for range 2 { // 두 번 돌려도 겹쳐 쌓이지 않는다
		if err := g.Once(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	notes, err := st.Annotations(context.Background(), 11)
	if err != nil || len(notes) != 2 {
		t.Fatalf("%+v %v", notes, err)
	}
	if notes[0].Level != "error" || notes[0].StepPID != 6 || notes[0].Workflow != "test" || notes[1].Title != "느림" {
		t.Errorf("%+v", notes)
	}
	if done, _ := st.Ingested(context.Background(), 12); done {
		t.Error("도는 중인 실행을 처리했다")
	}
}
