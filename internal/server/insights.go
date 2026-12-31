package server

import (
	"net/http"
	"slices"
	"sort"
	"time"

	"github.com/021flow/arcreactor_core/internal/wp"
)

func percentile(v []int64, p int) int64 {
	if len(v) == 0 {
		return 0
	}
	s := slices.Clone(v)
	slices.Sort(s)
	return s[min(len(s)-1, (len(s)*p)/100)]
}

type day struct {
	Date     string `json:"date"`
	Success  int    `json:"success"`
	Failure  int    `json:"failure"`
	Canceled int    `json:"canceled"`
	Median   int64  `json:"median"`
	took     []int64
}

type flowStat struct {
	Name     string  `json:"name"`
	Runs     int     `json:"runs"`
	Success  int     `json:"success"`
	Failure  int     `json:"failure"`
	Rate     float64 `json:"rate"`
	P50      int64   `json:"p50"`
	P95      int64   `json:"p95"`
	Total    int64   `json:"total"`
	Recovery int64   `json:"recovery"` // 실패한 뒤 다시 성공할 때까지의 중앙값(기본 브랜치)
	took     []int64
}

type stepStat struct {
	Workflow string  `json:"workflow"`
	Name     string  `json:"name"`
	Runs     int     `json:"runs"`
	Failure  int     `json:"failure"`
	P50      int64   `json:"p50"`
	P95      int64   `json:"p95"`
	Share    float64 `json:"share"` // 전체 실행 시간에서 차지하는 비율
	total    int64
	took     []int64
}

func canceled(state string) bool {
	return state == "killed" || state == "canceled" || state == "skipped" || state == "declined"
}

func (s *Server) insights(w http.ResponseWriter, r *http.Request, c scope) error {
	days := atoi(r.URL.Query().Get("days"), 30, 1, 90)
	loc, err := time.LoadLocation(r.URL.Query().Get("tz"))
	if err != nil {
		loc = time.UTC
	}
	now := time.Now().In(loc)
	from := time.Date(now.Year(), now.Month(), now.Day()-days+1, 0, 0, 0, 0, loc)
	runs, total, err := s.WP.Runs(r.Context(), wp.Filter{Repos: []int64{c.repo.ID}, After: from.Unix(), Limit: 5000})
	if err != nil {
		return err
	}
	steps, err := s.WP.StepStats(r.Context(), []int64{c.repo.ID}, from.Unix())
	if err != nil {
		return err
	}
	return reply(w, summarize(runs, steps, from, days, total, c.repo.Branch))
}

func summarize(runs []wp.Run, steps []wp.StepStat, from time.Time, days, total int, branch string) map[string]any {
	byDay := make([]*day, days)
	index := map[string]*day{}
	for i := range byDay {
		d := from.AddDate(0, 0, i).Format(time.DateOnly)
		byDay[i] = &day{Date: d}
		index[d] = byDay[i]
	}
	flows := map[string]*flowStat{}
	var queue, took []int64
	var ok, bad, busy int
	broken := map[string]int64{}
	fixed := map[string][]int64{}
	for i := len(runs) - 1; i >= 0; i-- { // 오래된 것부터
		p := runs[i]
		d := index[time.Unix(p.Created, 0).In(from.Location()).Format(time.DateOnly)]
		if d == nil {
			continue
		}
		if p.Started > 0 {
			queue = append(queue, max(0, p.Started-p.Created))
		}
		switch {
		case p.Status == "success":
			d.Success++
			ok++
		case p.Status == "failure" || p.Status == "error":
			d.Failure++
			bad++
		case canceled(p.Status):
			d.Canceled++
		}
		if p.Finished > p.Started && p.Started > 0 && !canceled(p.Status) {
			d.took = append(d.took, p.Finished-p.Started)
			took = append(took, p.Finished-p.Started)
		}
		for _, wf := range p.Workflows {
			f := flows[wf.Name]
			if f == nil {
				f = &flowStat{Name: wf.Name}
				flows[wf.Name] = f
			}
			f.Runs++
			if wf.Finished > wf.Started && wf.Started > 0 {
				f.Total += wf.Finished - wf.Started
				busy += int(wf.Finished - wf.Started)
				if !canceled(wf.State) {
					f.took = append(f.took, wf.Finished-wf.Started)
				}
			}
			switch wf.State {
			case "success":
				f.Success++
			case "failure", "error":
				f.Failure++
			}
			if p.Branch == branch && p.Event == "push" {
				switch since := broken[wf.Name]; {
				case wf.State == "failure" && since == 0:
					broken[wf.Name] = wf.Finished
				case wf.State == "success" && since > 0:
					fixed[wf.Name] = append(fixed[wf.Name], wf.Finished-since)
					broken[wf.Name] = 0
				}
			}
		}
	}
	for _, d := range byDay {
		d.Median = percentile(d.took, 50)
	}
	fl := []*flowStat{}
	for _, f := range flows {
		f.P50, f.P95, f.Recovery = percentile(f.took, 50), percentile(f.took, 95), percentile(fixed[f.Name], 50)
		if n := f.Success + f.Failure; n > 0 {
			f.Rate = float64(f.Success) / float64(n)
		}
		fl = append(fl, f)
	}
	sort.Slice(fl, func(i, j int) bool { return fl[i].Total > fl[j].Total })

	type key struct{ workflow, name string }
	group := map[key]*stepStat{}
	var all int64
	for _, st := range steps {
		k := key{st.Workflow, st.Name}
		g := group[k]
		if g == nil {
			g = &stepStat{Workflow: st.Workflow, Name: st.Name}
			group[k] = g
		}
		g.Runs++
		g.total += st.Seconds
		all += st.Seconds
		if st.State == "failure" || st.State == "error" {
			g.Failure++
		}
		if !canceled(st.State) {
			g.took = append(g.took, st.Seconds)
		}
	}
	sl := []*stepStat{}
	for _, g := range group {
		g.P50, g.P95 = percentile(g.took, 50), percentile(g.took, 95)
		if all > 0 {
			g.Share = float64(g.total) / float64(all)
		}
		sl = append(sl, g)
	}
	sort.Slice(sl, func(i, j int) bool {
		return sl[i].total > sl[j].total || sl[i].total == sl[j].total && sl[i].Name < sl[j].Name
	})
	if len(sl) > 40 {
		sl = sl[:40]
	}
	rate := 0.0
	if ok+bad > 0 {
		rate = float64(ok) / float64(ok+bad)
	}
	return map[string]any{
		"runs": total, "rate": rate, "median": percentile(took, 50), "p95": percentile(took, 95),
		"queue_median": percentile(queue, 50), "queue_p95": percentile(queue, 95), "busy": busy,
		"days": byDay, "workflows": fl, "steps": sl,
	}
}
