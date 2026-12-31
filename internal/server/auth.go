package server

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"
)

// auth 는 로그인과 저장소 권한을 Woodpecker 에 물어 정한다. hub 는 자기 계정·권한을 따로 갖지 않는다.
type auth struct {
	base   *url.URL
	client *http.Client
	mu     sync.Mutex
	cache  map[string]cached
}

type cached struct {
	value any
	err   error
	until time.Time
}

type perm struct{ Pull, Push, Admin bool }

type user struct {
	ID    int64
	Login string
	Admin bool
}

var (
	errLogin  = errors.New("로그인이 필요합니다")
	errAccess = errors.New("권한이 없거나 없는 저장소입니다")
)

const keepAuth = 15 * time.Second

func newAuth(base *url.URL) *auth {
	return &auth{base: base, client: &http.Client{Timeout: 15 * time.Second}, cache: map[string]cached{}}
}

// forget 은 기억한 권한을 버린다. 저장소를 켜거나 끄면 목록이 바로 바뀌어야 한다.
func (a *auth) forget() {
	a.mu.Lock()
	clear(a.cache)
	a.mu.Unlock()
}

func credentials(r *http.Request) string {
	h := sha256.New()
	fmt.Fprintf(h, "%s\x00%s", r.Header.Get("Cookie"), r.Header.Get("Authorization"))
	return string(h.Sum(nil))
}

// forward 는 사용자의 자격 그대로 Woodpecker API 를 부른다.
func (a *auth) forward(r *http.Request, method, path string, q url.Values) (*http.Response, error) {
	u := *a.base
	u.Path, u.RawQuery = path, q.Encode()
	req, err := http.NewRequestWithContext(r.Context(), method, u.String(), nil)
	if err != nil {
		return nil, err
	}
	for _, k := range []string{"Cookie", "Authorization", "X-CSRF-TOKEN"} {
		if v := r.Header.Get(k); v != "" {
			req.Header.Set(k, v)
		}
	}
	req.Host = r.Host
	return a.client.Do(req)
}

func ask[T any](a *auth, r *http.Request, path string, denied error) (T, error) {
	var zero T
	key := credentials(r) + path
	a.mu.Lock()
	hit, ok := a.cache[key]
	if len(a.cache) > 5000 {
		clear(a.cache)
	}
	a.mu.Unlock()
	if ok && time.Now().Before(hit.until) {
		if hit.err != nil {
			return zero, hit.err
		}
		return hit.value.(T), nil
	}
	res, err := a.forward(r, http.MethodGet, path, nil)
	if err != nil {
		return zero, err
	}
	defer res.Body.Close()
	var v T
	switch {
	case res.StatusCode == http.StatusOK:
		if err := json.NewDecoder(io.LimitReader(res.Body, 32<<20)).Decode(&v); err != nil {
			return zero, err
		}
	case res.StatusCode < 500:
		err = denied
	default:
		return zero, fmt.Errorf("CI 서버 오류 %d", res.StatusCode)
	}
	a.mu.Lock()
	a.cache[key] = cached{v, err, time.Now().Add(keepAuth)}
	a.mu.Unlock()
	return v, err
}

func (a *auth) user(r *http.Request) (user, error) { return ask[user](a, r, "/api/user", errLogin) }

func (a *auth) repo(r *http.Request, id int64) (perm, error) {
	p, err := ask[perm](a, r, "/api/repos/"+strconv.FormatInt(id, 10)+"/permissions", errAccess)
	if err == nil && !p.Pull {
		err = errAccess
	}
	return p, err
}

// repos 는 이 사용자가 볼 수 있는 켜진 저장소다.
func (a *auth) repos(r *http.Request) ([]int64, error) {
	list, err := ask[[]struct{ ID int64 }](a, r, "/api/user/repos", errLogin)
	ids := make([]int64, len(list))
	for i, v := range list {
		ids[i] = v.ID
	}
	return ids, err
}

func (a *auth) ping(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.base.JoinPath("/healthz").String(), nil)
	if err != nil {
		return err
	}
	res, err := a.client.Do(req)
	if err != nil {
		return err
	}
	res.Body.Close()
	if res.StatusCode >= 300 {
		return fmt.Errorf("Woodpecker 상태 %d", res.StatusCode)
	}
	return nil
}
