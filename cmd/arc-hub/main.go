// arc-hub 는 Woodpecker 앞에 서는 보조 서버다. 하는 일과 구성은 docs/hub.md 에 있다.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata" // 최소 이미지에는 시간대 자료가 없다

	"github.com/021flow/arcreactor-core/ext"
	"github.com/021flow/arcreactor-core/internal/ingest"
	"github.com/021flow/arcreactor-core/internal/prune"
	"github.com/021flow/arcreactor-core/internal/runner"
	"github.com/021flow/arcreactor-core/internal/server"
	"github.com/021flow/arcreactor-core/store"
	"github.com/021flow/arcreactor-core/internal/wp"
)

var version = "dev"

func env(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

func main() {
	ping := flag.Bool("ping", false, "상태만 확인하고 끝낸다(컨테이너 healthcheck)")
	pruning := flag.Bool("prune", false, "오래된 cron 실행 기록만 지운다(따로 띄우는 cron-prune 컨테이너)")
	flag.Parse()
	if *ping {
		res, err := (&http.Client{Timeout: 4 * time.Second}).Get("http://127.0.0.1:8000/healthz")
		if err != nil || res.StatusCode >= 300 {
			fmt.Fprintln(os.Stderr, "비정상", err)
			os.Exit(1)
		}
		return
	}
	if *pruning {
		if err := pruneLoop(); err != nil {
			slog.Error("기록 정리를 시작할 수 없다", "err", err)
			os.Exit(1)
		}
		return
	}
	if err := run(); err != nil {
		slog.Error("arc-hub 를 시작할 수 없다", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	upstream, err := url.Parse(env("ARC_WOODPECKER", "http://woodpecker-server:8000"))
	if err != nil {
		return err
	}
	db, err := wp.Open(env("ARC_WOODPECKER_DB", "/woodpecker/woodpecker.sqlite"))
	if err != nil {
		return err
	}
	defer db.Close()
	st, err := store.Open(env("ARC_DATA", "/data"))
	if err != nil {
		return err
	}
	defer st.Close()

	if err := installCLI(env("ARC_CLI", "/arc"), env("ARC_TOOLS", "/tools")); err != nil {
		return fmt.Errorf("arc 명령을 놓을 수 없다: %w", err)
	}

	library := env("ARC_WORKFLOWS", "/workflows")
	extension := &ext.Extension{Store: st, Library: func(name string) ([]byte, error) {
		return os.ReadFile(filepath.Join(library, name+".yaml"))
	}}
	front := &server.Server{Upstream: upstream, WP: db, Store: st, Ext: extension, Web: os.DirFS(env("ARC_WEB", "/web")), Version: version}
	handler, err := front.Handler()
	if err != nil {
		return fmt.Errorf("화면 파일을 읽을 수 없다: %w", err)
	}
	steps := &runner.API{WP: db, Store: st, Steps: runner.NewDocker(env("ARC_DOCKER", "/run/ci/docker.sock")), Limits: runner.Limits{
		Artifact: 2 << 30, Cache: 4 << 30, CacheQuota: 10 << 30, KeepDefault: 30 * 24 * time.Hour, KeepMax: 90 * 24 * time.Hour,
	}}

	sock := env("ARC_SOCKET", "/run/arc/hub.sock")
	if err := os.Remove(sock); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	unix, err := net.Listen("unix", sock)
	if err != nil {
		return err
	}
	// 단계 컨테이너는 아무 사용자로나 돈다. 누구인지는 runner 가 컨테이너 ID 로 확인한다.
	if err := os.Chmod(sock, 0o666); err != nil {
		return err
	}

	mk := func(h http.Handler) *http.Server {
		return &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute, MaxHeaderBytes: 64 << 10}
	}
	public, internal, runnerAPI := mk(handler), mk(extension), mk(steps.Handler())
	public.Addr = env("ARC_ADDR", ":8000")
	// 설정 확장은 Woodpecker 서버만 부른다. 터널이 향하는 포트와 나눠 밖에서 닿지 않게 한다.
	internal.Addr = env("ARC_EXT_ADDR", ":8001")

	go (&ingest.Ingester{WP: db, Store: st}).Loop(ctx)
	go clean(ctx, st, db)

	fail := make(chan error, 3)
	go func() { fail <- public.ListenAndServe() }()
	go func() { fail <- internal.ListenAndServe() }()
	go func() { fail <- runnerAPI.Serve(unix) }()
	slog.Info("arc-hub 시작", "version", version, "addr", public.Addr)

	select {
	case err := <-fail:
		return err
	case <-ctx.Done():
	}
	// 받는 중이던 아티팩트·캐시를 마저 받는다. 화면의 실시간 연결은 끝나지 않으므로 오래 기다리지 않는다.
	wait, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	_ = runnerAPI.Shutdown(wait)
	_ = internal.Shutdown(wait)
	return public.Close()
}

// pruneLoop 는 화면 서버와 다른 컨테이너에서 돈다. 화면 서버는 Woodpecker DB 를 읽기만 한다.
func pruneLoop() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	days, err := strconv.Atoi(env("ARC_PRUNE_DAYS", "30"))
	if err != nil || days < 1 {
		return fmt.Errorf("ARC_PRUNE_DAYS 는 1 이상의 정수여야 한다")
	}
	repos := strings.FieldsFunc(os.Getenv("ARC_PRUNE_REPOS"), func(r rune) bool { return r == ',' || r == ' ' })
	if len(repos) == 0 {
		return errors.New("ARC_PRUNE_REPOS 가 비었다")
	}
	opt := prune.Options{Repos: repos, Keep: time.Duration(days) * 24 * time.Hour, Min: 50, Now: time.Now}
	slog.Info("기록 정리 시작", "version", version, "repos", repos, "days", days)
	for {
		n, err := prune.Run(ctx, env("ARC_WOODPECKER_DB", "/woodpecker/woodpecker.sqlite"), opt)
		if err != nil && ctx.Err() == nil {
			slog.Warn("기록을 정리하지 못했다", "deleted", n, "err", err)
		} else if n > 0 {
			slog.Info("기록 정리", "deleted", n)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(6 * time.Hour):
		}
	}
}

// installCLI 는 단계 컨테이너에 붙는 폴더에 arc 를 놓는다. 돌고 있는 단계가 쓰는 파일을 덮어쓰지 않게 바꿔치기한다.
func installCLI(from, dir string) error {
	b, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, ".arc.new")
	if err := os.WriteFile(tmp, b, 0o755); err != nil {
		return err
	}
	if err := os.Chmod(tmp, 0o755); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, "arc"))
}

// dropDeleted 는 화면에서 지운 실행의 아티팩트·요약 등을 지운다.
func dropDeleted(ctx context.Context, st *store.Store, db *wp.DB) error {
	ids, err := st.KnownRuns(ctx)
	if err != nil {
		return err
	}
	gone, err := db.Missing(ctx, ids)
	if err != nil {
		return err
	}
	for _, id := range gone {
		if err := st.DropRun(ctx, id); err != nil {
			return err
		}
	}
	if len(gone) > 0 {
		slog.Info("지운 실행의 자료 청소", "runs", len(gone))
	}
	return nil
}

func clean(ctx context.Context, st *store.Store, db *wp.DB) {
	for {
		a, c, err := st.Clean(ctx, 14*24*time.Hour, 60*24*time.Hour)
		if err != nil && ctx.Err() == nil {
			slog.Warn("청소 실패", "err", err)
		} else if a+c > 0 {
			slog.Info("청소", "artifacts", a, "caches", c)
		}
		if err := dropDeleted(ctx, st, db); err != nil && ctx.Err() == nil {
			slog.Warn("지운 실행의 자료를 청소하지 못했다", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Hour):
		}
	}
}
