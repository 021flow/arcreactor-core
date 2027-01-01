// Package ingest 는 끝난 실행의 로그를 읽어 오류·경고 위치(주석)를 뽑는다.
package ingest

import (
	"context"
	"log/slog"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/021flow/arcreactor-core/store"
	"github.com/021flow/arcreactor-core/internal/wp"
)

const (
	perStep  = 50
	maxLines = 200_000
)

type Ingester struct {
	WP    *wp.DB
	Store *store.Store
}

// Loop 는 새로 끝난 실행을 몇 초 간격으로 찾아 처리한다.
func (g *Ingester) Loop(ctx context.Context) {
	for {
		if err := g.Once(ctx); err != nil && ctx.Err() == nil {
			slog.Warn("끝난 실행 처리 실패, 다시 시도한다", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Second):
		}
	}
}

func (g *Ingester) Once(ctx context.Context) error {
	since, err := g.Store.LastIngested(ctx)
	if err != nil {
		return err
	}
	// 끝난 시각이 같은 실행을 놓치지 않게 조금 겹쳐 읽고, 처리한 것은 건너뛴다.
	ids, err := g.WP.FinishedAfter(ctx, max(0, since-600), 500)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if done, err := g.Store.Ingested(ctx, id); err != nil || done {
			if err != nil {
				return err
			}
			continue
		}
		run, err := g.WP.RunByID(ctx, id)
		if err != nil {
			return err
		}
		if busy(run) {
			continue // 취소 직후에는 에이전트가 아직 로그를 보내고 있다
		}
		for _, w := range run.Workflows {
			for _, s := range w.Children {
				if s.Started == 0 || s.Type == "clone" || s.Type == "service" {
					continue
				}
				found, err := g.scan(ctx, s)
				if err != nil {
					return err
				}
				at := store.Where{RepoID: run.RepoID, PipelineID: run.ID, Number: run.Number, Workflow: w.Name, WorkflowPID: w.PID, Step: s.Name, StepPID: s.PID}
				if err := g.Store.AddAnnotations(ctx, at, found, perStep); err != nil {
					return err
				}
			}
		}
		if err := g.Store.MarkIngested(ctx, id, run.Finished); err != nil {
			return err
		}
	}
	return nil
}

func busy(r wp.Run) bool {
	for _, w := range r.Workflows {
		if w.State == "running" {
			return true
		}
	}
	return false
}

func (g *Ingester) scan(ctx context.Context, s wp.Step) ([]store.Annotation, error) {
	m := &Matcher{Failed: s.State == "failure" || s.State == "error"}
	n := 0
	err := g.WP.Log(ctx, s.ID, func(line int, _ int64, data []byte) bool {
		m.Line(line+1, string(data))
		n++
		return n < maxLines && len(m.Found) < perStep*4
	})
	return m.Result(perStep), err
}

// Matcher 는 로그 한 단계를 줄마다 보며 주석을 모은다.
type Matcher struct {
	Failed bool // 실패한 단계에서만 도구 출력의 오류를 오류로 본다
	Found  []store.Annotation
	file   string // eslint 처럼 파일 이름이 먼저 나오고 줄이 뒤따르는 형식
	seen   map[string]bool
}

var (
	ansi    = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]|\x1b\][^\x07]*(?:\x07|\x1b\\)`)
	command = regexp.MustCompile(`^\s*::(error|warning|notice)(?:\s+([^:]*(?::[^:]+)*?))?::(.*)$`)
	tsc     = regexp.MustCompile(`^\s*([\w@./\\\-\[\]()+ ]+\.[cm]?[jt]sx?|[\w@./\-]+\.vue)(?:\((\d+),(\d+)\):|:(\d+):(\d+) -) (error|warning) (TS\d+: .+)$`)
	gcc     = regexp.MustCompile(`^\s*((?:\.{0,2}/)?[\w@.\-/]+\.\w{1,6}):(\d+)(?::(\d+))?: (?:(fatal error|error|warning)(?:\[\w+\])?: )?(.+)$`)
	esFile  = regexp.MustCompile(`^\s*(/?(?:[\w@.\-\[\]()+]+/)*[\w@.\-\[\]()+]+\.(?:[cm]?[jt]sx?|vue|svelte|astro))\s*$`)
	esLine  = regexp.MustCompile(`^\s+(\d+):(\d+)\s+(error|warning)\s+(.+?)(?:\s{2,}(\S+))?\s*$`)
	pyFail  = regexp.MustCompile(`^(?:FAILED|ERROR) ([\w./\-]+\.py)(?:::(\S+))?(?: - (.+))?$`)
	jsFail  = regexp.MustCompile(`^\s*(?:FAIL)\s+(\S+\.(?:test|spec)\.[cm]?[jt]sx?)(?:\s*>\s*(.+))?`)
)

func (m *Matcher) add(a store.Annotation) {
	a.Path = strings.TrimPrefix(a.Path, "./")
	if i := strings.Index(a.Path, "/woodpecker/src/"); i == 0 {
		// 작업 폴더 /woodpecker/src/<호스트>/<조직>/<저장소>/ 를 떼어 저장소 안의 경로로 만든다
		if parts := strings.SplitN(a.Path, "/", 7); len(parts) == 7 {
			a.Path = parts[6]
		}
	}
	if len(a.Message) > 2000 {
		a.Message = strings.ToValidUTF8(a.Message[:2000], "") + "…"
	}
	key := a.Level + "\x00" + a.Path + "\x00" + strconv.Itoa(a.Line) + "\x00" + a.Message
	if m.seen == nil {
		m.seen = map[string]bool{}
	}
	if !m.seen[key] {
		m.seen[key] = true
		m.Found = append(m.Found, a)
	}
}

func atoi(s string) int { n, _ := strconv.Atoi(s); return n }

func (m *Matcher) Line(no int, raw string) {
	line := strings.TrimRight(ansi.ReplaceAllString(raw, ""), "\r\n")
	if len(line) > 4000 {
		return
	}
	if c := command.FindStringSubmatch(line); c != nil {
		a := store.Annotation{Level: c[1], Message: unescape(c[3]), LogLine: no}
		for _, kv := range strings.Split(c[2], ",") {
			k, v, _ := strings.Cut(strings.TrimSpace(kv), "=")
			switch v = unescape(v); k {
			case "file":
				a.Path = v
			case "line":
				a.Line = atoi(v)
			case "col":
				a.Col = atoi(v)
			case "title":
				a.Title = v
			}
		}
		m.add(a)
		return
	}
	level := func(s string) string {
		if s == "warning" || !m.Failed {
			return "warning"
		}
		return "error"
	}
	if c := tsc.FindStringSubmatch(line); c != nil {
		m.add(store.Annotation{Level: level(c[6]), Path: c[1], Line: atoi(c[2] + c[4]), Col: atoi(c[3] + c[5]), Message: c[7], LogLine: no})
		return
	}
	if m.file != "" {
		if c := esLine.FindStringSubmatch(line); c != nil {
			if c[3] == "error" { // 경고까지 모으면 진짜 오류가 묻힌다
				m.add(store.Annotation{Level: level("error"), Path: m.file, Line: atoi(c[1]), Col: atoi(c[2]), Title: c[5], Message: c[4], LogLine: no})
			}
			return
		}
	}
	if c := esFile.FindStringSubmatch(line); c != nil {
		m.file = c[1]
		return
	}
	if strings.TrimSpace(line) == "" {
		m.file = ""
	}
	if !m.Failed {
		return
	}
	if c := pyFail.FindStringSubmatch(line); c != nil {
		msg := c[3]
		if msg == "" {
			msg = "테스트 실패"
		}
		m.add(store.Annotation{Level: "error", Path: c[1], Title: c[2], Message: msg, LogLine: no})
		return
	}
	if c := jsFail.FindStringSubmatch(line); c != nil {
		msg := strings.TrimSpace(c[2])
		if msg == "" {
			msg = "테스트 실패"
		}
		m.add(store.Annotation{Level: "error", Path: c[1], Message: msg, LogLine: no})
		return
	}
	if c := gcc.FindStringSubmatch(line); c != nil && (c[4] != "" || strings.HasSuffix(c[1], ".go")) {
		lv := "error"
		if c[4] == "warning" {
			lv = "warning"
		}
		m.add(store.Annotation{Level: lv, Path: c[1], Line: atoi(c[2]), Col: atoi(c[3]), Message: c[5], LogLine: no})
	}
}

// Result 는 오류를 먼저 채우고 남은 자리에 경고를 넣는다.
func (m *Matcher) Result(limit int) []store.Annotation {
	var out []store.Annotation
	for _, lv := range []string{"error", "warning", "notice"} {
		for _, a := range m.Found {
			if a.Level == lv && len(out) < limit {
				out = append(out, a)
			}
		}
	}
	return out
}

var escapes = strings.NewReplacer("%0D", "\r", "%0A", "\n", "%3A", ":", "%2C", ",", "%25", "%")

func unescape(s string) string { return escapes.Replace(s) }
