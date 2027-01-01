// Package wptest 는 시험용 Woodpecker DB 를 만든다. 표 정의는 Woodpecker 3.21.0 의 실제 DB 에서 옮겼다.
package wptest

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/021flow/arcreactor-core/internal/wp"
)

const schema = "CREATE TABLE `agents` (`id` INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL, `created` INTEGER NULL, `updated` INTEGER NULL, `name` TEXT NULL, `owner_id` INTEGER NULL, `token` TEXT NULL, `token_hash` TEXT NULL, `last_contact` INTEGER NULL, `last_work` INTEGER NULL, `platform` TEXT NULL, `backend` TEXT NULL, `capacity` INTEGER NULL, `version` TEXT NULL, `no_schedule` INTEGER NULL, `custom_labels` TEXT NULL, `org_id` INTEGER NULL, `filters` TEXT NULL);" +
	"CREATE TABLE `pipelines` (`id` INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL, `repo_id` INTEGER NULL, `number` INTEGER NULL, `author` TEXT NULL, `parent` INTEGER NULL, `event` TEXT NULL, `event_reason` TEXT NULL, `status` TEXT NULL, `errors` TEXT NULL, `created` INTEGER DEFAULT 0 NOT NULL, `updated` INTEGER DEFAULT 0 NOT NULL, `started` INTEGER NULL, `finished` INTEGER NULL, `deploy` TEXT NULL, `deploy_task` TEXT NULL, `commit` TEXT NULL, `branch` TEXT NULL, `rerun_count` INTEGER NULL, `ref` TEXT NULL, `refspec` TEXT NULL, `avatar` TEXT NULL, `forge_url` TEXT NULL, `reviewer` TEXT NULL, `reviewed` INTEGER NULL, `cancel_info` TEXT NULL, `changed_files` TEXT NULL, `additional_variables` TEXT NULL, `pr_labels` TEXT NULL, `pr_milestone` TEXT NULL, `pr_draft` INTEGER NULL, `cron` TEXT NULL, `from_fork` INTEGER NULL, `selected_workflow` TEXT NULL, `version` TEXT NULL, `release` TEXT NULL, `tag_title` TEXT NULL, `title` TEXT NULL, `message` TEXT NULL, `timestamp` INTEGER NULL, `sender` TEXT NULL, `email` TEXT NULL);" +
	"CREATE TABLE `log_entries` (`id` INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL, `step_id` INTEGER NULL, `time` INTEGER NULL, `line` INTEGER NULL, `data` BLOB NULL, `created` INTEGER NULL, `type` INTEGER NULL);" +
	"CREATE TABLE `steps` (`id` INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL, `uuid` TEXT NULL, `pipeline_id` INTEGER NULL, `pid` INTEGER NULL, `ppid` INTEGER NULL, `name` TEXT NULL, `state` TEXT NULL, `error` TEXT NULL, `failure` TEXT NULL, `exit_code` INTEGER NULL, `started` INTEGER NULL, `finished` INTEGER NULL, `type` TEXT NULL, `depends_on` TEXT NULL);" +
	"CREATE TABLE `repos` (`id` INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL, `user_id` INTEGER NULL, `forge_id` INTEGER NULL, `org_id` INTEGER NULL, `owner` TEXT NULL, `name` TEXT NULL, `full_name` TEXT NULL, `forge_url` TEXT NULL, `branch` TEXT NULL, `active` INTEGER NULL);" +
	"CREATE TABLE `workflows` (`id` INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL, `pipeline_id` INTEGER NULL, `pid` INTEGER NULL, `name` TEXT NULL, `state` TEXT NULL, `error` TEXT NULL, `started` INTEGER NULL, `finished` INTEGER NULL, `agent_id` INTEGER NULL, `platform` TEXT NULL, `environ` TEXT NULL, `depends_on` TEXT NULL, `axis_id` INTEGER NULL);" +
	"CREATE TABLE `pipeline_configs` (`config_id` INTEGER NOT NULL, `pipeline_id` INTEGER NOT NULL);" +
	"CREATE TABLE `configs` (`id` INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL, `repo_id` INTEGER NULL, `hash` TEXT NULL, `name` TEXT NULL, `data` BLOB NULL);"

// New 는 빈 DB 에 rows 의 SQL 을 넣고, 읽기 전용으로 연 것을 돌려준다.
func New(t testing.TB, rows ...string) *wp.DB {
	t.Helper()
	db, _ := NewAt(t, rows...)
	return db
}

// NewAt 은 파일 경로도 돌려준다. Woodpecker 가 동시에 쓰는 상황을 만들 때 쓴다.
func NewAt(t testing.TB, rows ...string) (*wp.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "woodpecker.sqlite")
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range append([]string{schema}, rows...) {
		if _, err := raw.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	if err := raw.Close(); err != nil {
		t.Fatal(err)
	}
	db, err := wp.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db, path
}

// Fixture 는 저장소 하나와 실행 세 개다: 성공한 push, 실패한 PR(매트릭스 포함), 그 재실행.
var Fixture = []string{
	`INSERT INTO repos (id, owner, name, full_name, branch, forge_url, active) VALUES (1,'acme','app','acme/app','main','https://git.example/acme/app',1), (2,'acme','other','acme/other','main','',1), (3,'acme','open','acme/open','main','',1)`,
	`INSERT INTO agents (id, name, token, capacity, last_contact, custom_labels) VALUES (1,'linux','비밀토큰',2,100,'{"pool":"linux"}')`,
	`INSERT INTO pipelines (id, repo_id, number, author, event, status, created, started, finished, "commit", branch, ref, message, parent) VALUES
		(10,1,1,'kim','push','success',1000,1010,1110,'aaaa1111','main','refs/heads/main','첫 커밋 100%',0),
		(11,1,2,'lee','pull_request','failure',2000,2005,2305,'bbbb2222','main','refs/pull/83/head','fix_login 고침',0),
		(12,1,3,'lee','pull_request','running',3000,3005,0,'bbbb2222','main','refs/pull/83/head','fix_login 고침',2),
		(20,2,1,'kim','push','success',1500,1501,1502,'cccc','main','refs/heads/main','다른 저장소',0)`,
	`INSERT INTO workflows (id, pipeline_id, pid, name, state, started, finished, agent_id, environ, depends_on) VALUES
		(100,10,1,'check','success',1010,1110,1,'{}','null'),
		(110,11,1,'check','success',2005,2105,1,'{}','null'),
		(111,11,2,'test','success',2005,2205,1,'{"NODE":"20"}','null'),
		(112,11,3,'test','failure',2005,2305,1,'{"NODE":"22"}','null'),
		(113,11,4,'deploy','skipped',0,0,0,'{}','["test"]'),
		(120,12,1,'test','running',3005,0,1,'{"NODE":"22"}','null'),
		(200,20,1,'check','success',1501,1502,1,'{}','null')`,
	`INSERT INTO steps (id, uuid, pipeline_id, pid, ppid, name, state, exit_code, started, finished, type) VALUES
		(1000,'u-clone',10,2,1,'clone','success',0,1010,1012,'clone'),
		(1001,'u-lint',10,3,1,'lint','success',0,1012,1110,'commands'),
		(1100,'u-t20',11,5,2,'unit','success',0,2005,2205,'commands'),
		(1101,'u-t22',11,6,3,'unit','failure',1,2005,2305,'commands'),
		(1200,'u-live',12,2,1,'unit','running',0,3005,0,'commands')`,
	`INSERT INTO log_entries (step_id, line, time, data) VALUES
		(1101,0,0,'+ npm test'),
		(1101,1,1,'src/a.ts(3,7): error TS2304: Cannot find name ''x''.'),
		(1101,2,2,'::warning file=src/b.ts,line=9,title=느림::오래 걸린다')`,
}
