// Package prune 은 오래된 예약(cron) 실행 기록을 Woodpecker DB 에서 지운다.
// Woodpecker 에는 보관 기간 설정이 없어, 몇 분마다 도는 감시는 기록이 끝없이 쌓인다.
package prune

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type Options struct {
	Repos []string // 지울 저장소의 전체 이름(owner/name). 여기 없는 저장소는 건드리지 않는다.
	Keep  time.Duration
	Min   int // 오래됐어도 저장소마다 남기는 최신 실행 수. 실행 번호가 되돌아가지 않게 1 이상이어야 한다.
	Now   func() time.Time
}

// Run 은 지운 실행 수를 돌려준다. 실행 하나를 거래 하나로 지워 Woodpecker 의 쓰기를 오래 막지 않는다.
func Run(ctx context.Context, path string, o Options) (int, error) {
	if o.Min < 1 || o.Keep <= 0 {
		return 0, fmt.Errorf("보관 조건이 잘못됐다: 기간 %s, 최소 %d개", o.Keep, o.Min)
	}
	db, err := sql.Open("sqlite", "file:"+path+"?mode=rw&_txlock=immediate&_pragma=busy_timeout(10000)")
	if err != nil {
		return 0, err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	n := 0
	for _, repo := range o.Repos {
		ids, err := old(ctx, db, strings.TrimSpace(repo), o)
		if err != nil {
			return n, err
		}
		for _, id := range ids {
			if err := drop(ctx, db, id); err != nil {
				return n, fmt.Errorf("실행 %d: %w", id, err)
			}
			n++
		}
	}
	return n, nil
}

func old(ctx context.Context, db *sql.DB, repo string, o Options) ([]int64, error) {
	rows, err := db.QueryContext(ctx, `SELECT p.id FROM pipelines p JOIN repos r ON r.id = p.repo_id
		WHERE r.full_name = ? AND p.event = 'cron' AND p.created < ?
		AND p.status IN ('success','failure','killed','canceled','error','declined','skipped')
		AND p.id NOT IN (SELECT q.id FROM pipelines q WHERE q.repo_id = r.id ORDER BY q.id DESC LIMIT ?)
		ORDER BY p.id`, repo, o.Now().Add(-o.Keep).Unix(), o.Min)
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

// 지우는 범위는 Woodpecker 3.21.0 의 deletePipeline(server/store/datastore/pipeline.go)과 같다.
var statements = []string{
	`DELETE FROM log_entries WHERE step_id IN (SELECT id FROM steps WHERE pipeline_id = ?1)`,
	`DELETE FROM steps WHERE pipeline_id = ?1`,
	`DELETE FROM workflows WHERE pipeline_id = ?1`,
	// 설정 파일은 내용이 같은 실행끼리 같이 쓴다. 이 실행만 쓰던 것만 지운다.
	`DELETE FROM configs WHERE id IN (SELECT config_id FROM pipeline_configs WHERE pipeline_id = ?1)
		AND id NOT IN (SELECT config_id FROM pipeline_configs WHERE pipeline_id <> ?1)`,
	`DELETE FROM pipeline_configs WHERE pipeline_id = ?1`,
	`DELETE FROM pipelines WHERE id = ?1`,
}

func drop(ctx context.Context, db *sql.DB, id int64) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, q := range statements {
		if _, err := tx.ExecContext(ctx, q, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}
