package ext

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

type fake struct {
	off     map[string]bool
	inputs  map[string]json.RawMessage
	sources map[string]string
	err     error
}

func (f *fake) DisabledWorkflows(context.Context, int64) (map[string]bool, error) {
	return f.off, f.err
}
func (f *fake) SetInputs(_ context.Context, _ int64, _ string, s map[string]json.RawMessage) error {
	f.inputs = s
	return nil
}
func (f *fake) SaveSources(_ context.Context, _ int64, s map[string]string) error {
	f.sources = s
	return nil
}

const nodeLib = `
inputs:
  node: {default: "22"}
  commands: {type: list, required: true}
  extra: {type: list, default: []}
  level: {options: [low, high]}
workflow:
  labels: {pool: linux}
  when:
    - event: [push, pull_request]
  steps:
    - name: check
      image: node:{{ inputs.node }}-bookworm
      environment: {LEVEL: "{{ inputs.level }}"}
      commands:
        - corepack enable
        - "{{ inputs.commands }}"
        - "{{ inputs.extra }}"
        - echo "${CI_COMMIT_SHA}"
`

func newExt(f *fake) *Extension {
	return &Extension{Store: f, Library: func(n string) ([]byte, error) {
		if n == "node-check" {
			return []byte(nodeLib), nil
		}
		return nil, errors.New("없다")
	}}
}

func ask(t *testing.T, e *Extension, restart bool, files ...File) (int, []File, string) {
	t.Helper()
	b, _ := json.Marshal(map[string]any{
		"repo": map[string]any{"id": 1, "full_name": "acme/app"}, "pipeline": map[string]any{"id": 7, "number": 2, "branch": "main", "event": "manual"},
		"restart": restart, "configuration": files,
	})
	w := httptest.NewRecorder()
	e.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(b)))
	var out struct{ Configs []File }
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out.Configs, w.Body.String()
}

func tree(t *testing.T, s string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := yaml.Unmarshal([]byte(s), &m); err != nil {
		t.Fatalf("%v\n%s", err, s)
	}
	return m
}

func TestPlainWorkflowIsUntouched(t *testing.T) {
	code, _, _ := ask(t, newExt(&fake{}), false, File{".woodpecker/check.yaml", "steps:\n  - name: a\n    image: x\n"})
	if code != http.StatusNoContent {
		t.Errorf("고칠 것이 없으면 204 여야 한다: %d", code)
	}
}

func TestReuse(t *testing.T) {
	f := &fake{}
	src := "uses: arc/node-check\nwith:\n  node: 24\n  commands: [npm ci, npm test]\nwhen:\n  - event: manual\ndepends_on: [lint]\n"
	code, files, body := ask(t, newExt(f), false, File{".woodpecker/check.yaml", src})
	if code != 200 || len(files) != 1 {
		t.Fatalf("%d %s", code, body)
	}
	m := tree(t, files[0].Data)
	step := m["steps"].([]any)[0].(map[string]any)
	if step["image"] != "node:24-bookworm" {
		t.Errorf("image %v", step["image"])
	}
	if got := strings.Join(strs(step["commands"]), "|"); got != `corepack enable|npm ci|npm test|echo "${CI_COMMIT_SHA}"` {
		t.Errorf("commands %s", got)
	}
	if step["environment"].(map[string]any)["LEVEL"] != "low" {
		t.Errorf("choice 의 기본값은 첫 항목이다: %v", step["environment"])
	}
	if m["when"].([]any)[0].(map[string]any)["event"] != "manual" || m["uses"] != nil || m["with"] != nil || m["labels"] == nil {
		t.Errorf("최상위 키 %v", m)
	}
	if f.sources["check"] != src {
		t.Errorf("원본이 남아야 한다: %q", f.sources)
	}
}

func strs(v any) (out []string) {
	for _, s := range v.([]any) {
		out = append(out, s.(string))
	}
	return out
}

func TestReuseErrorsReachTheUser(t *testing.T) {
	for name, src := range map[string]string{
		"없는 워크플로":  "uses: arc/none\n",
		"바깥 경로":    "uses: arc/../../etc/passwd\n",
		"다른 출처":    "uses: acme/x\n",
		"필수 입력 빠짐": "uses: arc/node-check\n",
		"모르는 입력":   "uses: arc/node-check\nwith: {commands: [a], nope: 1}\n",
		"선택지 밖":    "uses: arc/node-check\nwith: {commands: [a], level: mid}\n",
	} {
		code, _, body := ask(t, newExt(&fake{}), false, File{"check.yaml", src})
		if code != http.StatusUnprocessableEntity || !strings.Contains(body, "check.yaml") {
			t.Errorf("%s: %d %s", name, code, body)
		}
	}
}

func TestInputsAreRecordedAndRemoved(t *testing.T) {
	f := &fake{}
	code, files, body := ask(t, newExt(f), false, File{"deploy.yaml", "inputs:\n  TARGET:\n    description: 어디에\n    options: [staging, production]\n  DRY:\n    type: boolean\n    default: true\nsteps:\n  - name: a\n    image: x\n"})
	if code != 200 || strings.Contains(files[0].Data, "inputs") {
		t.Fatalf("%d %s", code, body)
	}
	var in []Input
	if err := json.Unmarshal(f.inputs["deploy"], &in); err != nil || len(in) != 2 {
		t.Fatalf("%s %v", f.inputs["deploy"], err)
	}
	if in[0].Type != "choice" || in[0].Default != "staging" || in[1].Type != "boolean" || in[1].Default != "true" {
		t.Errorf("%+v", in)
	}
}

func TestDisabledWorkflow(t *testing.T) {
	f := &fake{off: map[string]bool{"lint": true}}
	_, files, _ := ask(t, newExt(f), false, File{"lint.yaml", "steps: []\n"}, File{"test.yaml", "depends_on: [lint, build]\nsteps: []\n"}, File{"docs.yaml", "depends_on: [lint]\nsteps: []\n"})
	if len(files) != 2 || files[0].Name != "test.yaml" {
		t.Fatalf("%+v", files)
	}
	if d := strs(tree(t, files[0].Data)["depends_on"]); len(d) != 1 || d[0] != "build" {
		t.Errorf("depends_on %v", d)
	}
	code, files, _ := ask(t, newExt(&fake{off: map[string]bool{"only": true}}), false, File{"only.yaml", "steps: []\n"})
	if code != 200 || files == nil || len(files) != 0 {
		t.Errorf("모두 꺼지면 빈 목록이어야 한다: %d %v", code, files)
	}
}

func TestPartialRerun(t *testing.T) {
	e := newExt(&fake{})
	all := []File{
		{"build", "steps: []\n"},
		{"test", "depends_on: [build]\nmatrix:\n  NODE: [20, 22]\nsteps:\n  - name: a\n    image: node:${NODE}\n"},
		{"deploy", "depends_on:\n  - test\n  - name: build\n    optional: true\nsteps: []\n"},
	}
	if code, _, _ := ask(t, e, true, all...); code != http.StatusNoContent {
		t.Errorf("그냥 재실행은 저장된 설정을 그대로 쓴다: %d", code)
	}
	release, err := e.Rerun(1, 2, []Failed{{Name: "test", Axes: []map[string]string{{"NODE": "22"}}}, {Name: "deploy"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Rerun(1, 2, nil); err == nil {
		t.Error("같은 실행을 겹쳐 재실행할 수 없다")
	}
	_, files, body := ask(t, e, true, all...)
	if len(files) != 2 {
		t.Fatalf("%s", body)
	}
	m := tree(t, files[0].Data)
	if d := m["depends_on"].([]any); len(d) != 0 {
		t.Errorf("뺀 워크플로를 기다리면 안 된다: %v", d)
	}
	inc := m["matrix"].(map[string]any)["include"].([]any)
	if len(inc) != 1 || inc[0].(map[string]any)["NODE"] != "22" {
		t.Errorf("matrix %v", m["matrix"])
	}
	if d := tree(t, files[1].Data)["depends_on"].([]any); len(d) != 1 || d[0] != "test" {
		t.Errorf("deploy 의 depends_on %v", d)
	}
	release()
	if code, _, _ := ask(t, e, true, all...); code != http.StatusNoContent {
		t.Error("해제한 뒤에는 남아 있으면 안 된다")
	}
}

func TestInternalFailureKeepsCIRunning(t *testing.T) {
	code, _, _ := ask(t, newExt(&fake{err: errors.New("DB 고장")}), false, File{"a.yaml", "uses: arc/node-check\n"})
	if code != http.StatusNoContent {
		t.Errorf("내부 오류는 원본으로 넘어가야 한다: %d", code)
	}
}
