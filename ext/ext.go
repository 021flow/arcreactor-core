// Package ext 는 Woodpecker 의 설정 확장(config extension)이다. 실행을 만들 때 워크플로 파일을 받아
// 재사용 워크플로(uses)·수동 실행 입력(inputs)·끈 워크플로·일부만 재실행을 처리해 돌려준다.
//
// 이 처리가 실패해도 CI 는 돌아야 하므로, 예상 못 한 오류는 204(원본 그대로)로 답한다. 사용자가 고쳐야 하는
// 잘못(없는 재사용 워크플로, 빠진 필수 입력)만 오류로 알린다.
package ext

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path"
	"regexp"
	"slices"
	"strings"
	"sync"

	"go.yaml.in/yaml/v3"
)

type File struct {
	Name string `json:"name"`
	Data string `json:"data"`
}

type request struct {
	Repo struct {
		ID       int64  `json:"id"`
		FullName string `json:"full_name"`
	} `json:"repo"`
	Pipeline struct {
		ID     int64  `json:"id"`
		Number int64  `json:"number"`
		Event  string `json:"event"`
		Branch string `json:"branch"`
	} `json:"pipeline"`
	Restart       bool   `json:"restart"`
	Configuration []File `json:"configuration"`
}

// Failed 는 다시 돌릴 워크플로다. Axes 가 있으면 매트릭스에서 그 조합만 돌린다.
type Failed struct {
	Name string
	Axes []map[string]string
}

type Store interface {
	DisabledWorkflows(ctx context.Context, repo int64) (map[string]bool, error)
	SetInputs(ctx context.Context, repo int64, branch string, specs map[string]json.RawMessage) error
	SaveSources(ctx context.Context, pipelineID int64, files map[string]string) error
}

type Extension struct {
	Store   Store
	Library Library

	mu     sync.Mutex
	reruns map[[2]int64][]Failed
}

// Library 는 재사용 워크플로를 이름으로 찾는다.
type Library func(name string) ([]byte, error)

// Rerun 은 다음 재실행 요청에 적용할 대상을 걸어 두고, 해제 함수를 돌려준다.
func (e *Extension) Rerun(repo, number int64, only []Failed) (func(), error) {
	key := [2]int64{repo, number}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.reruns == nil {
		e.reruns = map[[2]int64][]Failed{}
	}
	if _, busy := e.reruns[key]; busy {
		return nil, errors.New("이 실행의 재실행 요청을 처리하는 중이다")
	}
	e.reruns[key] = only
	return func() { e.mu.Lock(); delete(e.reruns, key); e.mu.Unlock() }, nil
}

func (e *Extension) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 16<<20))
	var req request
	if err != nil || json.Unmarshal(body, &req) != nil {
		http.Error(w, "잘못된 요청", http.StatusBadRequest)
		return
	}
	files, changed, err := e.apply(r.Context(), req)
	var bad *UserError
	switch {
	case errors.As(err, &bad):
		http.Error(w, bad.Error(), http.StatusUnprocessableEntity)
	case err != nil:
		slog.Error("워크플로 처리 실패, 원본을 그대로 쓴다", "repo", req.Repo.FullName, "run", req.Pipeline.Number, "err", err)
		w.WriteHeader(http.StatusNoContent)
	case !changed:
		w.WriteHeader(http.StatusNoContent)
	default:
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"configs": files})
	}
}

// UserError 는 워크플로를 쓴 사람이 고칠 수 있는 잘못이다. 실행 화면에 그대로 보인다.
type UserError struct{ msg string }

func (e *UserError) Error() string { return e.msg }

func userErr(format string, a ...any) error { return &UserError{fmt.Sprintf(format, a...)} }

// Workflow 는 파일 이름에서 워크플로 이름을 얻는다(Woodpecker 의 SanitizePath 와 같은 규칙).
func Workflow(file string) string {
	n := path.Base(file)
	n = strings.TrimSuffix(n, ".yml")
	n = strings.TrimSuffix(n, ".yaml")
	return strings.TrimPrefix(n, ".")
}

func (e *Extension) apply(ctx context.Context, req request) ([]File, bool, error) {
	if req.Restart {
		e.mu.Lock()
		only, partial := e.reruns[[2]int64{req.Repo.ID, req.Pipeline.Number}]
		e.mu.Unlock()
		if !partial {
			return nil, false, nil // 저장된 설정에는 이미 처리가 끝난 내용이 들어 있다
		}
		files, err := pick(req.Configuration, only)
		return files, err == nil, err
	}

	off, err := e.Store.DisabledWorkflows(ctx, req.Repo.ID)
	if err != nil {
		return nil, false, err
	}
	var out []File
	specs := map[string]json.RawMessage{}
	originals := map[string]string{}
	gone := map[string]bool{}
	changed := false
	for _, f := range req.Configuration {
		name := Workflow(f.Name)
		data, inputs, touched, err := e.expand(f.Name, []byte(f.Data))
		if err != nil {
			return nil, false, err
		}
		if len(inputs) > 0 {
			spec, err := json.Marshal(inputs)
			if err != nil {
				return nil, false, err
			}
			specs[name] = spec
		}
		if off[name] {
			gone[name], changed = true, true
			continue
		}
		if touched {
			originals[name], changed = f.Data, true
		}
		out = append(out, File{f.Name, string(data)})
	}
	if len(gone) > 0 {
		// 꺼 둔 워크플로를 기다리는 것들이 같이 사라지지 않게 의존을 뺀다.
		for i := range out {
			data, err := dropDepends([]byte(out[i].Data), gone)
			if err != nil {
				return nil, false, err
			}
			out[i].Data = string(data)
		}
	}
	// 수동 실행 화면을 열 때 Woodpecker 가 manual 로 물어본다. PR 의 파일로 대상 브랜치의 정의를 덮지 않는다.
	if req.Pipeline.Event == "manual" {
		if err := e.Store.SetInputs(ctx, req.Repo.ID, req.Pipeline.Branch, specs); err != nil {
			return nil, false, err
		}
	}
	if req.Pipeline.ID > 0 && len(originals) > 0 {
		if err := e.Store.SaveSources(ctx, req.Pipeline.ID, originals); err != nil {
			return nil, false, err
		}
	}
	if out == nil {
		out = []File{}
	}
	return out, changed, nil
}

// ── YAML 다루기 ──────────────────────────────────────────

func parse(name string, data []byte) (*yaml.Node, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("%s: 최상위가 맵이 아니다", name)
	}
	return &doc, nil
}

func encode(doc *yaml.Node) ([]byte, error) {
	var b bytes.Buffer
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	return b.Bytes(), enc.Close()
}

func get(m *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

func remove(m *yaml.Node, key string) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content = slices.Delete(m.Content, i, i+2)
			return
		}
	}
}

func set(m *yaml.Node, key string, value *yaml.Node) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content[i+1] = value
			return
		}
	}
	m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, value)
}

// expand 는 uses 를 펼치고 inputs 를 떼어 낸다. 둘 다 없으면 원본 바이트를 그대로 돌려준다.
func (e *Extension) expand(name string, data []byte) ([]byte, []Input, bool, error) {
	// 대부분의 파일에는 둘 다 없다. 다시 쓰면서 모양이 바뀌지 않게 건드리지 않는다.
	if !regexp.MustCompile(`(?m)^(uses|inputs)\s*:`).Match(data) {
		return data, nil, false, nil
	}
	doc, err := parse(name, data)
	if err != nil {
		return data, nil, false, nil //nolint:nilerr // 문법 오류는 Woodpecker 가 더 자세히 알려 준다
	}
	root := doc.Content[0]
	var inputs []Input
	if n := get(root, "inputs"); n != nil {
		if inputs, err = parseInputs(name, n); err != nil {
			return nil, nil, false, err
		}
		remove(root, "inputs")
	}
	if n := get(root, "uses"); n != nil {
		root, err = e.reuse(name, n.Value, root)
		if err != nil {
			return nil, nil, false, err
		}
		doc.Content[0] = root
	}
	out, err := encode(doc)
	return out, inputs, true, err
}

// reuse 는 `uses: arc/<이름>` 과 `with:` 를 라이브러리의 워크플로로 바꾼다. 부른 쪽의 다른 최상위 키(when·labels·
// depends_on 등)는 라이브러리의 값을 덮어쓴다.
func (e *Extension) reuse(file, uses string, caller *yaml.Node) (*yaml.Node, error) {
	lib, ok := strings.CutPrefix(uses, "arc/")
	if !ok || !regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`).MatchString(lib) {
		return nil, userErr("%s: uses 는 arc/<이름> 이어야 한다: %q", file, uses)
	}
	if e.Library == nil {
		return nil, userErr("%s: 워크플로 라이브러리가 필요하다", file)
	}
	src, err := e.Library(lib)
	if err != nil {
		return nil, userErr("%s: 재사용 워크플로 arc/%s 가 없다", file, lib)
	}
	doc, err := parse("arc/"+lib, src)
	if err != nil {
		return nil, err
	}
	def := doc.Content[0]
	body := get(def, "workflow")
	if body == nil || body.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("arc/%s: workflow 가 없다", lib)
	}
	var inputs []Input
	if n := get(def, "inputs"); n != nil {
		if inputs, err = parseInputs("arc/"+lib, n); err != nil {
			return nil, err
		}
	}
	values := map[string]*yaml.Node{}
	known := map[string]bool{}
	for _, in := range inputs {
		known[in.Name] = true
		if in.node != nil {
			values[in.Name] = in.node
		}
	}
	if with := get(caller, "with"); with != nil {
		if with.Kind != yaml.MappingNode {
			return nil, userErr("%s: with 는 맵이어야 한다", file)
		}
		for i := 0; i+1 < len(with.Content); i += 2 {
			k := with.Content[i].Value
			if !known[k] {
				return nil, userErr("%s: arc/%s 에는 %q 입력이 없다", file, lib, k)
			}
			values[k] = with.Content[i+1]
		}
	}
	for _, in := range inputs {
		v := values[in.Name]
		if v == nil {
			if in.Required {
				return nil, userErr("%s: arc/%s 의 필수 입력 %q 가 빠졌다", file, lib, in.Name)
			}
			values[in.Name] = &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: ""}
		} else if len(in.Options) > 0 && !slices.Contains(in.Options, v.Value) {
			return nil, userErr("%s: %s 는 %s 중 하나여야 한다: %q", file, in.Name, strings.Join(in.Options, ", "), v.Value)
		}
	}
	if err := substitute(body, values); err != nil {
		return nil, userErr("%s: arc/%s: %s", file, lib, err)
	}
	for i := 0; i+1 < len(caller.Content); i += 2 {
		if k := caller.Content[i].Value; k != "uses" && k != "with" {
			set(body, k, caller.Content[i+1])
		}
	}
	return body, nil
}

var placeholder = regexp.MustCompile(`\{\{\s*inputs\.([A-Za-z0-9_-]+)\s*\}\}`)

// substitute 는 `{{ inputs.x }}` 를 값으로 바꾼다. 값 하나만 있는 자리에는 목록·맵도 그대로 들어간다.
// 목록 안에 목록을 넣으면 이어 붙이고, 빈 값이 들어간 목록 항목은 뺀다.
func substitute(n *yaml.Node, values map[string]*yaml.Node) error {
	if n.Kind == yaml.SequenceNode {
		var out []*yaml.Node
		for _, c := range n.Content {
			if c.Kind == yaml.ScalarNode {
				if m := placeholder.FindStringSubmatch(c.Value); m != nil && m[0] == strings.TrimSpace(c.Value) {
					v, ok := values[m[1]]
					if !ok {
						return fmt.Errorf("알 수 없는 입력 %q", m[1])
					}
					switch {
					case v.Kind == yaml.SequenceNode:
						out = append(out, v.Content...)
						continue
					case v.Kind == yaml.ScalarNode && v.Value == "":
						continue
					}
				}
			}
			out = append(out, c)
		}
		n.Content = out
	}
	if n.Kind == yaml.ScalarNode {
		m := placeholder.FindStringSubmatch(n.Value)
		if m == nil {
			return nil
		}
		if m[0] == strings.TrimSpace(n.Value) {
			v, ok := values[m[1]]
			if !ok {
				return fmt.Errorf("알 수 없는 입력 %q", m[1])
			}
			*n = *v
			return nil
		}
		var bad error
		n.Value = placeholder.ReplaceAllStringFunc(n.Value, func(s string) string {
			name := placeholder.FindStringSubmatch(s)[1]
			v, ok := values[name]
			if !ok || v.Kind != yaml.ScalarNode {
				bad = fmt.Errorf("%q 는 글자 사이에 넣을 수 없다", name)
				return s
			}
			return v.Value
		})
		n.Tag, n.Style = "!!str", n.Style&^yaml.TaggedStyle
		return bad
	}
	for i, c := range n.Content {
		if n.Kind == yaml.MappingNode && i%2 == 0 {
			continue // 키는 바꾸지 않는다
		}
		if err := substitute(c, values); err != nil {
			return err
		}
	}
	return nil
}

// Input 은 수동 실행 화면에 보여 줄 입력 하나다. 값은 같은 이름의 환경변수로 단계에 들어간다.
type Input struct {
	Name        string     `json:"name"`
	Type        string     `json:"type"` // string·boolean·number·choice
	Description string     `json:"description,omitempty"`
	Default     string     `json:"default"`
	Required    bool       `json:"required"`
	Options     []string   `json:"options,omitempty"`
	node        *yaml.Node // 기본값의 원래 모양(목록일 수 있다)
}

func parseInputs(file string, n *yaml.Node) ([]Input, error) {
	if n.Kind != yaml.MappingNode {
		return nil, userErr("%s: inputs 는 맵이어야 한다", file)
	}
	var out []Input
	for i := 0; i+1 < len(n.Content); i += 2 {
		in := Input{Name: n.Content[i].Value, Type: "string"}
		if !regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`).MatchString(in.Name) {
			return nil, userErr("%s: 입력 이름에 쓸 수 없는 글자가 있다: %q", file, in.Name)
		}
		if def := n.Content[i+1]; def.Kind == yaml.MappingNode {
			var spec struct {
				Type        string    `yaml:"type"`
				Description string    `yaml:"description"`
				Required    bool      `yaml:"required"`
				Options     []string  `yaml:"options"`
				Default     yaml.Node `yaml:"default"`
			}
			if err := def.Decode(&spec); err != nil {
				return nil, userErr("%s: 입력 %s: %s", file, in.Name, err)
			}
			in.Description, in.Required, in.Options = spec.Description, spec.Required, spec.Options
			if spec.Type != "" {
				in.Type = spec.Type
			} else if len(spec.Options) > 0 {
				in.Type = "choice"
			}
			if spec.Default.Kind != 0 {
				d := spec.Default
				in.node = &d
				if d.Kind == yaml.ScalarNode && d.Tag != "!!null" {
					in.Default = d.Value
				}
			}
		}
		if !slices.Contains([]string{"string", "boolean", "number", "choice", "list"}, in.Type) {
			return nil, userErr("%s: 입력 %s 의 type 을 알 수 없다: %q", file, in.Name, in.Type)
		}
		if in.Type == "choice" && len(in.Options) == 0 {
			return nil, userErr("%s: 입력 %s 에 options 가 필요하다", file, in.Name)
		}
		if in.Type == "choice" && in.Default == "" && !in.Required {
			in.Default = in.Options[0]
			in.node = &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: in.Default}
		}
		out = append(out, in)
	}
	return out, nil
}

// dropDepends 는 없어진 워크플로를 depends_on 에서 뺀다.
func dropDepends(data []byte, gone map[string]bool) ([]byte, error) {
	doc, err := parse("", data)
	if err != nil {
		return data, nil //nolint:nilerr // 문법 오류는 Woodpecker 가 알려 준다
	}
	root := doc.Content[0]
	deps := get(root, "depends_on")
	if deps == nil {
		return data, nil
	}
	name := func(n *yaml.Node) string {
		if n.Kind == yaml.MappingNode { // {name: x, optional: true}
			if v := get(n, "name"); v != nil {
				return v.Value
			}
		}
		return n.Value
	}
	if deps.Kind == yaml.ScalarNode {
		if !gone[name(deps)] {
			return data, nil
		}
		remove(root, "depends_on")
		return encode(doc)
	}
	before := len(deps.Content)
	deps.Content = slices.DeleteFunc(deps.Content, func(n *yaml.Node) bool { return gone[name(n)] })
	if len(deps.Content) == before {
		return data, nil
	}
	return encode(doc)
}

// pick 은 고른 워크플로만 남기고, 매트릭스는 고른 조합으로 좁힌다.
func pick(files []File, only []Failed) ([]File, error) {
	want := map[string]Failed{}
	for _, f := range only {
		want[f.Name] = f
	}
	gone := map[string]bool{}
	for _, f := range files {
		if _, ok := want[Workflow(f.Name)]; !ok {
			gone[Workflow(f.Name)] = true
		}
	}
	out := []File{}
	for _, f := range files {
		w, ok := want[Workflow(f.Name)]
		if !ok {
			continue
		}
		data, err := dropDepends([]byte(f.Data), gone)
		if err != nil {
			return nil, err
		}
		if len(w.Axes) > 0 {
			if data, err = narrow(data, w.Axes); err != nil {
				return nil, err
			}
		}
		out = append(out, File{f.Name, string(data)})
	}
	if len(out) == 0 {
		return nil, userErr("다시 돌릴 워크플로가 없다")
	}
	return out, nil
}

func narrow(data []byte, axes []map[string]string) ([]byte, error) {
	doc, err := parse("", data)
	if err != nil {
		return nil, err
	}
	if get(doc.Content[0], "matrix") == nil {
		return data, nil
	}
	var n yaml.Node
	if err := n.Encode(map[string]any{"include": axes}); err != nil {
		return nil, err
	}
	set(doc.Content[0], "matrix", &n)
	return encode(doc)
}

// Expand는 저장소나 HTTP 서버 없이 단일 파일의 재사용 참조와 수동 입력을 처리한다.
// 일반 파일 및 파싱할 수 없는 파일은 원문을 유지한다. YAML 검증용으로 쓰지 않는다.
func Expand(file File, library Library) (File, []Input, error) {
	data, inputs, _, err := (&Extension{Library: library}).expand(file.Name, []byte(file.Data))
	if err != nil {
		return File{}, nil, err
	}
	return File{Name: file.Name, Data: string(data)}, inputs, nil
}
