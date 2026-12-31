// Package runner 는 CI 단계 안의 `arc` 명령이 쓰는 API 다. 유닉스 소켓으로만 연다.
//
// 단계에 토큰을 주지 않는다. `arc` 는 자기 컨테이너의 전체 ID(64자리)를 보내고, hub 는 CI 전용 Docker 에
// 물어 지금 돌고 있는 단계인지 확인한 뒤 어느 실행의 어느 단계인지 정한다. 전체 ID 는 그 컨테이너 안에서만 보인다.
package runner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"regexp"
	"sync"
	"time"

	"github.com/021flow/arcreactor_core/store"
	"github.com/021flow/arcreactor_core/internal/wp"
)

var (
	containerID = regexp.MustCompile(`^[0-9a-f]{64}$`)
	errDenied   = errors.New("돌고 있는 CI 단계가 아니다")
)

// Caller 는 요청한 단계다.
type Caller struct {
	Run      wp.Run
	Step     wp.Step
	Workflow wp.Workflow
	Repo     wp.Repo
}

func (c Caller) Where() store.Where {
	return store.Where{RepoID: c.Run.RepoID, PipelineID: c.Run.ID, Number: c.Run.Number, Workflow: c.Workflow.Name, WorkflowPID: c.Workflow.PID, Step: c.Step.Name, StepPID: c.Step.PID}
}

// Docker 는 컨테이너 ID 를 Woodpecker 단계의 UUID 로 바꾼다.
type Docker struct {
	client *http.Client
	mu     sync.Mutex
	seen   map[string]seen
}

type seen struct {
	uuid string
	at   time.Time
}

func NewDocker(socket string) *Docker {
	dial := func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", socket)
	}
	return &Docker{client: &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{DialContext: dial}}, seen: map[string]seen{}}
}

func (d *Docker) StepUUID(ctx context.Context, id string) (string, error) {
	if !containerID.MatchString(id) {
		return "", errDenied
	}
	d.mu.Lock()
	hit, ok := d.seen[id]
	for k, v := range d.seen {
		if time.Since(v.at) > time.Minute {
			delete(d.seen, k)
		}
	}
	d.mu.Unlock()
	if ok && time.Since(hit.at) < 5*time.Second {
		return hit.uuid, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://docker/containers/"+id+"/json", nil)
	if err != nil {
		return "", err
	}
	res, err := d.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("CI Docker 에 물을 수 없다: %w", err)
	}
	defer res.Body.Close()
	var info struct {
		ID     string `json:"Id"`
		State  struct{ Running bool }
		Config struct{ Labels map[string]string }
	}
	if res.StatusCode != http.StatusOK || json.NewDecoder(res.Body).Decode(&info) != nil || info.ID != id ||
		!info.State.Running || info.Config.Labels["wp_uuid"] == "" {
		return "", errDenied
	}
	uuid := info.Config.Labels["wp_uuid"]
	d.mu.Lock()
	d.seen[id] = seen{uuid, time.Now()}
	d.mu.Unlock()
	return uuid, nil
}
