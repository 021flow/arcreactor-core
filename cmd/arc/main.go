// arc 는 CI 단계 안에서 쓰는 명령이다. 모든 단계 컨테이너의 /usr/local/bin/arc 에 들어 있다.
// 어떤 이미지에서도 돌아야 하므로 정적 바이너리 하나로 만들고 다른 프로그램을 부르지 않는다.
package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/klauspost/compress/zstd"
)

var version = "dev"

const usage = `arc — arcreactor CI 단계용 명령

  arc artifact upload <이름> <경로|글롭>...   파일을 실행에 올린다
      --retention <일>         보관 기간(기본 30일, 최대 90일)
      --if-none error|warn|ignore   파일이 없을 때(기본 warn)
  arc artifact download <이름> [폴더]         같은 실행의 다른 작업이 올린 것을 받는다
  arc artifact list

  arc cache run --key <키> [--restore-key <앞부분>]... --path <경로>... -- <명령...>
                                              되살리고 → 명령을 돌리고 → 성공하면 저장한다
  arc cache restore --key <키> [--restore-key <앞부분>]... --path <경로>...
  arc cache save    --key <키> --path <경로>...
  arc hash <글롭>...                          파일 내용으로 만든 짧은 해시(캐시 키용)

  arc summary [파일]                          실행 화면에 보여 줄 마크다운을 덧붙인다(없으면 표준 입력)
  arc annotate [--level error|warning|notice] [--file f] [--line n] [--title t] <내용>
  arc test <junit.xml|글롭>... [--name 이름]  테스트 결과를 올린다
  arc output set <키>=<값>...                 다른 작업에 넘길 값을 남긴다
  arc output get [<워크플로>/]<키>
  arc group <제목> | arc endgroup             로그를 접을 수 있는 묶음으로 나눈다
  arc whoami | arc version

캐시·요약·주석·테스트 결과는 올리지 못해도 단계를 실패시키지 않는다(경고만 남긴다).
`

func main() {
	err := run(os.Args[1:])
	var exit *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exit):
		os.Exit(exit.ExitCode())
	default:
		fmt.Fprintln(os.Stderr, "arc:", err)
		os.Exit(1)
	}
}

func warn(format string, a ...any) { fmt.Fprintf(os.Stderr, "arc: 경고: "+format+"\n", a...) }

func run(args []string) error {
	if len(args) == 0 {
		fmt.Print(usage)
		return nil
	}
	cmd, rest := args[0], args[1:]
	sub := func() (string, []string) {
		if len(rest) == 0 {
			return "", nil
		}
		return rest[0], rest[1:]
	}
	// soft 는 실패해도 단계를 멈추지 않는 일이다.
	soft := func(what string, err error) error {
		if err != nil {
			warn("%s: %s", what, err)
		}
		return nil
	}
	switch cmd {
	case "artifact":
		switch s, a := sub(); s {
		case "upload":
			return artifactUpload(a)
		case "download":
			return artifactDownload(a)
		case "list":
			return artifactList()
		}
	case "cache":
		switch s, a := sub(); s {
		case "run":
			return cacheRun(a)
		case "restore":
			o, err := parse(a, "key", "restore-key", "path")
			if err != nil {
				return err
			}
			_, err = cacheRestore(o)
			return soft("캐시를 되살리지 못했다", err)
		case "save":
			o, err := parse(a, "key", "path")
			if err != nil {
				return err
			}
			return soft("캐시를 저장하지 못했다", cacheSave(o))
		}
	case "hash":
		h, err := hashFiles(rest)
		if err == nil {
			fmt.Println(h)
		}
		return err
	case "summary":
		return soft("요약을 올리지 못했다", summary(rest))
	case "annotate":
		return soft("주석을 올리지 못했다", annotate(rest))
	case "test":
		return soft("테스트 결과를 올리지 못했다", tests(rest))
	case "output":
		switch s, a := sub(); s {
		case "set":
			return outputSet(a)
		case "get":
			return outputGet(a)
		}
	case "group":
		fmt.Println("::group::" + strings.Join(rest, " "))
		return nil
	case "endgroup":
		fmt.Println("::endgroup::")
		return nil
	case "whoami":
		return whoami()
	case "version":
		fmt.Println(version)
		return nil
	case "help", "-h", "--help":
		fmt.Print(usage)
		return nil
	}
	return fmt.Errorf("모르는 명령: %s (arc help)", strings.Join(args, " "))
}

// ── 옵션 ─────────────────────────────────────────────────

type options struct {
	values map[string][]string
	rest   []string
	after  []string // "--" 뒤
}

func (o options) one(name string) string {
	if v := o.values[name]; len(v) > 0 {
		return v[len(v)-1]
	}
	return ""
}

func parse(args []string, names ...string) (options, error) {
	o := options{values: map[string][]string{}}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			o.after = args[i+1:]
			break
		}
		if !strings.HasPrefix(a, "--") {
			o.rest = append(o.rest, a)
			continue
		}
		name, value, inline := strings.Cut(a[2:], "=")
		if !slices.Contains(names, name) {
			return o, fmt.Errorf("모르는 옵션: --%s", name)
		}
		if !inline {
			if i++; i >= len(args) {
				return o, fmt.Errorf("--%s 에 값이 필요하다", name)
			}
			value = args[i]
		}
		o.values[name] = append(o.values[name], value)
	}
	return o, nil
}

// ── hub 와의 통신 ────────────────────────────────────────

var mountID = regexp.MustCompile(`/containers/([0-9a-f]{64})/`)

func containerID() (string, error) {
	b, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return "", err
	}
	if m := mountID.FindSubmatch(b); m != nil {
		return string(m[1]), nil
	}
	return "", errors.New("CI 단계 컨테이너 안에서만 쓸 수 있다")
}

func socket() string {
	if s := os.Getenv("ARC_SOCKET"); s != "" {
		return s
	}
	return "/run/arc/hub.sock"
}

var client = &http.Client{Transport: &http.Transport{
	DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "unix", socket())
	},
	ResponseHeaderTimeout: 10 * time.Minute,
}}

func call(method, path string, q url.Values, body io.Reader) (*http.Response, error) {
	id, err := containerID()
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(method, "http://arc"+path+"?"+q.Encode(), body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Arc-Container", id)
	res, err := client.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return nil, fmt.Errorf("arc-hub 에 연결할 수 없다: %w", err)
	}
	if res.StatusCode >= 400 {
		defer res.Body.Close()
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 2000))
		return nil, errors.New(strings.TrimSpace(string(msg)))
	}
	return res, nil
}

func send(path string, q url.Values, body io.Reader, out any) error {
	res, err := call(http.MethodPost, path, q, body)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if out == nil {
		return nil
	}
	return json.NewDecoder(res.Body).Decode(out)
}

func human(n int64) string {
	v, i := float64(n), 0
	for ; v >= 1024 && i < 4; i++ {
		v /= 1024
	}
	return strconv.FormatFloat(v, 'f', min(i, 1), 64) + " " + []string{"B", "KB", "MB", "GB", "TB"}[i]
}

// ── 파일 고르기 ──────────────────────────────────────────

// expand 는 경로와 글롭을 파일 목록으로 바꾼다. "!" 로 시작하면 뺀다. 폴더는 안의 파일 전부다.
func expand(patterns []string) ([]string, error) {
	found := map[string]bool{}
	for _, p := range patterns {
		p, not := strings.CutPrefix(p, "!")
		p = filepath.ToSlash(filepath.Clean(p))
		matches := []string{p}
		if strings.ContainsAny(p, "*?[{") {
			var err error
			if matches, err = doublestar.FilepathGlob(p); err != nil {
				return nil, fmt.Errorf("글롭이 잘못됐다: %s", p)
			}
		}
		for _, m := range matches {
			err := filepath.WalkDir(m, func(path string, d fs.DirEntry, err error) error {
				if errors.Is(err, fs.ErrNotExist) {
					return nil
				}
				if err != nil {
					return err
				}
				if !d.IsDir() {
					found[path] = !not
				}
				return nil
			})
			if err != nil {
				return nil, err
			}
		}
	}
	var out []string
	for f, keep := range found {
		if keep {
			out = append(out, f)
		}
	}
	slices.Sort(out)
	return out, nil
}

// commonDir 은 모든 파일이 들어 있는 가장 깊은 폴더다. 아티팩트 안의 경로를 짧게 만든다.
func commonDir(files []string) string {
	dir := filepath.Dir(files[0])
	for _, f := range files[1:] {
		for dir != "." && dir != "/" && !strings.HasPrefix(f, dir+"/") {
			dir = filepath.Dir(dir)
		}
	}
	return dir
}

func hashFiles(patterns []string) (string, error) {
	files, err := expand(patterns)
	if err != nil {
		return "", err
	}
	if len(files) == 0 {
		return "", fmt.Errorf("맞는 파일이 없다: %s", strings.Join(patterns, " "))
	}
	h := sha256.New()
	for _, f := range files {
		one := sha256.New()
		r, err := os.Open(f)
		if err != nil {
			return "", err
		}
		_, err = io.Copy(one, r)
		r.Close()
		if err != nil {
			return "", err
		}
		h.Write(one.Sum(nil))
	}
	return hex.EncodeToString(h.Sum(nil))[:16], nil
}

// ── 아티팩트 ─────────────────────────────────────────────

func artifactUpload(args []string) error {
	o, err := parse(args, "retention", "if-none")
	if err != nil {
		return err
	}
	if len(o.rest) < 2 {
		return errors.New("arc artifact upload <이름> <경로>...")
	}
	name := o.rest[0]
	files, err := expand(o.rest[1:])
	if err != nil {
		return err
	}
	if len(files) == 0 {
		msg := fmt.Sprintf("올릴 파일이 없다: %s", strings.Join(o.rest[1:], " "))
		switch o.one("if-none") {
		case "error":
			return errors.New(msg)
		case "ignore":
		default:
			warn("%s", msg)
		}
		return nil
	}
	base := commonDir(files)
	pr, pw := io.Pipe()
	go func() { pw.CloseWithError(writeZip(pw, base, files)) }()
	q := url.Values{"name": {name}}
	if d := o.one("retention"); d != "" {
		q.Set("retention", d)
	}
	var res struct {
		Size  int64
		Files int
	}
	if err := send("/v1/artifacts", q, pr, &res); err != nil {
		return fmt.Errorf("아티팩트 %q 를 올리지 못했다: %w", name, err)
	}
	fmt.Printf("아티팩트 %q: 파일 %d개, %s\n", name, res.Files, human(res.Size))
	return nil
}

func writeZip(w io.Writer, base string, files []string) error {
	z := zip.NewWriter(w)
	for _, f := range files {
		info, err := os.Stat(f) // 링크는 가리키는 파일의 내용을 담는다
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			continue
		}
		rel, err := filepath.Rel(base, f)
		if err != nil {
			return err
		}
		h, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		h.Name, h.Method = filepath.ToSlash(rel), zip.Deflate
		out, err := z.CreateHeader(h)
		if err != nil {
			return err
		}
		if err := copyFile(out, f); err != nil {
			return err
		}
	}
	return z.Close()
}

func copyFile(w io.Writer, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(w, f)
	return err
}

func artifactDownload(args []string) error {
	o, err := parse(args)
	if err != nil {
		return err
	}
	if len(o.rest) == 0 || len(o.rest) > 2 {
		return errors.New("arc artifact download <이름> [폴더]")
	}
	dest := "."
	if len(o.rest) == 2 {
		dest = o.rest[1]
	}
	res, err := call(http.MethodGet, "/v1/artifacts/download", url.Values{"name": {o.rest[0]}}, nil)
	if err != nil {
		return fmt.Errorf("아티팩트 %q: %w", o.rest[0], err)
	}
	defer res.Body.Close()
	tmp, err := os.CreateTemp("", "arc-*.zip")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	size, err := io.Copy(tmp, res.Body)
	if err != nil {
		return err
	}
	z, err := zip.NewReader(tmp, size)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return err
	}
	// os.Root 가 폴더 밖으로 나가는 경로("../", 링크)를 막는다.
	root, err := os.OpenRoot(dest)
	if err != nil {
		return err
	}
	defer root.Close()
	for _, f := range z.File {
		if err := extract(root, f); err != nil {
			return fmt.Errorf("%s: %w", f.Name, err)
		}
	}
	fmt.Printf("아티팩트 %q: 파일 %d개를 %s 에 풀었다\n", o.rest[0], len(z.File), dest)
	return nil
}

func extract(root *os.Root, f *zip.File) error {
	name := filepath.FromSlash(f.Name)
	if strings.HasSuffix(f.Name, "/") {
		return root.MkdirAll(name, 0o755)
	}
	if err := root.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}
	in, err := f.Open()
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := root.OpenFile(name, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, f.Mode().Perm()|0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in) //nolint:gosec // 크기는 hub 가 받을 때 제한한다
	return errors.Join(err, out.Close())
}

func artifactList() error {
	res, err := call(http.MethodGet, "/v1/artifacts", nil, nil)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	var list []struct {
		Name, Workflow string
		Size           int64
		Files          int
	}
	if err := json.NewDecoder(res.Body).Decode(&list); err != nil {
		return err
	}
	for _, a := range list {
		fmt.Printf("%s\t%s\t%d개\t%s\n", a.Name, a.Workflow, a.Files, human(a.Size))
	}
	return nil
}

// ── 캐시 ─────────────────────────────────────────────────

func cacheArgs(o options) (url.Values, []string, error) {
	paths := o.values["path"]
	if o.one("key") == "" || len(paths) == 0 {
		return nil, nil, errors.New("--key 와 --path 가 필요하다")
	}
	abs := make([]string, len(paths))
	for i, p := range paths {
		if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(p, "~/") {
			p = filepath.Join(home, p[2:])
		}
		a, err := filepath.Abs(p)
		if err != nil {
			return nil, nil, err
		}
		abs[i] = a
	}
	slices.Sort(abs)
	// 경로가 다르면 같은 키라도 다른 캐시다.
	v := sha256.Sum256([]byte("1\x00" + strings.Join(abs, "\x00")))
	keys := append([]string{o.one("key")}, o.values["restore-key"]...)
	return url.Values{"key": keys, "version": {hex.EncodeToString(v[:8])}}, abs, nil
}

// cacheRestore 는 정확히 같은 키를 찾았는지 알려 준다.
func cacheRestore(o options) (bool, error) {
	q, paths, err := cacheArgs(o)
	if err != nil {
		return false, err
	}
	start := time.Now()
	res, err := call(http.MethodGet, "/v1/cache", q, nil)
	if err != nil {
		return false, err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNoContent {
		fmt.Printf("캐시 없음: %s\n", o.one("key"))
		return false, nil
	}
	z, err := zstd.NewReader(res.Body)
	if err != nil {
		return false, err
	}
	defer z.Close()
	if err := untar(z, paths); err != nil {
		return false, err
	}
	fmt.Printf("캐시 되살림: %s (%s, %s, %.1f초)\n", res.Header.Get("X-Arc-Key"), res.Header.Get("X-Arc-Scope"), human(res.ContentLength), time.Since(start).Seconds())
	return res.Header.Get("X-Arc-Exact") == "true", nil
}

func cacheSave(o options) error {
	q, paths, err := cacheArgs(o)
	if err != nil {
		return err
	}
	q["key"] = q["key"][:1]
	res, err := call(http.MethodHead, "/v1/cache", q, nil)
	if err != nil {
		return err
	}
	res.Body.Close()
	if res.StatusCode == http.StatusOK {
		fmt.Printf("캐시가 이미 있다: %s\n", o.one("key"))
		return nil
	}
	start := time.Now()
	pr, pw := io.Pipe()
	go func() {
		z, err := zstd.NewWriter(pw, zstd.WithEncoderLevel(zstd.SpeedDefault))
		if err == nil {
			err = errors.Join(writeTar(z, paths), z.Close())
		}
		pw.CloseWithError(err)
	}()
	var saved struct{ Size int64 }
	if err := send("/v1/cache", q, pr, &saved); err != nil {
		return err
	}
	fmt.Printf("캐시 저장: %s (%s, %.1f초)\n", o.one("key"), human(saved.Size), time.Since(start).Seconds())
	return nil
}

func cacheRun(args []string) error {
	o, err := parse(args, "key", "restore-key", "path")
	if err != nil {
		return err
	}
	if len(o.after) == 0 {
		return errors.New("arc cache run --key <키> --path <경로> -- <명령...>")
	}
	if _, _, err := cacheArgs(o); err != nil {
		return err
	}
	exact, err := cacheRestore(o)
	if err != nil {
		warn("캐시를 되살리지 못했다: %s", err)
	}
	cmd := exec.Command(o.after[0], o.after[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return err
	}
	if exact {
		return nil
	}
	if err := cacheSave(o); err != nil {
		warn("캐시를 저장하지 못했다: %s", err)
	}
	return nil
}

func writeTar(w io.Writer, paths []string) error {
	t := tar.NewWriter(w)
	any := false
	for _, root := range paths {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if errors.Is(err, fs.ErrNotExist) && path == root {
				return nil
			}
			if err != nil {
				return err
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			link := ""
			switch {
			case info.Mode()&fs.ModeSymlink != 0:
				if link, err = os.Readlink(path); err != nil {
					return err
				}
			case !info.Mode().IsRegular() && !info.IsDir():
				return nil // 소켓·장치 파일은 담지 않는다
			}
			h, err := tar.FileInfoHeader(info, link)
			if err != nil {
				return err
			}
			h.Name, h.Format = path, tar.FormatPAX
			h.Uname, h.Gname, h.AccessTime, h.ChangeTime = "", "", time.Time{}, time.Time{}
			if err := t.WriteHeader(h); err != nil {
				return err
			}
			any = true
			if info.Mode().IsRegular() {
				return copyFile(t, path)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	if !any {
		return errors.New("담을 파일이 없다")
	}
	return t.Close()
}

// untar 는 저장할 때와 같은 경로 안에만 푼다.
func untar(r io.Reader, paths []string) error {
	type dirTime struct {
		path string
		at   time.Time
	}
	var dirs []dirTime
	t := tar.NewReader(r)
	for {
		h, err := t.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		path := filepath.Clean(h.Name)
		if !slices.ContainsFunc(paths, func(p string) bool { return path == p || strings.HasPrefix(path, p+"/") }) {
			return fmt.Errorf("캐시에 엉뚱한 경로가 있다: %s", h.Name)
		}
		switch h.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(path, 0o755); err != nil {
				return err
			}
			_ = os.Chmod(path, h.FileInfo().Mode().Perm()|0o700)
			dirs = append(dirs, dirTime{path, h.ModTime})
		case tar.TypeSymlink:
			_ = os.MkdirAll(filepath.Dir(path), 0o755)
			_ = os.Remove(path)
			if err := os.Symlink(h.Linkname, path); err != nil {
				return err
			}
		case tar.TypeReg:
			_ = os.MkdirAll(filepath.Dir(path), 0o755)
			_ = os.Remove(path)
			f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, h.FileInfo().Mode().Perm())
			if err != nil {
				return err
			}
			_, err = io.Copy(f, t) //nolint:gosec // 크기는 hub 가 받을 때 제한한다
			if err := errors.Join(err, f.Close()); err != nil {
				return err
			}
			_ = os.Chtimes(path, h.ModTime, h.ModTime)
		}
	}
	for i := len(dirs) - 1; i >= 0; i-- { // 안쪽부터 시각을 되돌린다
		_ = os.Chtimes(dirs[i].path, dirs[i].at, dirs[i].at)
	}
	return nil
}

// ── 요약·주석·테스트·출력값 ──────────────────────────────

func summary(args []string) error {
	var in io.Reader = os.Stdin
	if len(args) > 0 && args[0] != "-" {
		f, err := os.Open(args[0])
		if err != nil {
			return err
		}
		defer f.Close()
		in = f
	}
	return send("/v1/summary", nil, in, nil)
}

func annotate(args []string) error {
	o, err := parse(args, "level", "file", "line", "col", "title")
	if err != nil {
		return err
	}
	level := o.one("level")
	if level == "" {
		level = "error"
	}
	line, _ := strconv.Atoi(o.one("line"))
	col, _ := strconv.Atoi(o.one("col"))
	b, err := json.Marshal([]map[string]any{{
		"level": level, "path": o.one("file"), "line": line, "col": col, "title": o.one("title"), "message": strings.Join(o.rest, " "),
	}})
	if err != nil {
		return err
	}
	return send("/v1/annotations", nil, bytes.NewReader(b), nil)
}

func tests(args []string) error {
	o, err := parse(args, "name")
	if err != nil {
		return err
	}
	files, err := expand(o.rest)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("테스트 결과 파일이 없다: %s", strings.Join(o.rest, " "))
	}
	for _, f := range files {
		name := o.one("name")
		if name == "" && len(files) > 1 {
			name = strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))
		}
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		var res struct{ Total, Failed, Skipped int }
		if err := send("/v1/tests", url.Values{"name": {name}}, bytes.NewReader(b), &res); err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
		fmt.Printf("테스트 결과 %s: 전체 %d, 실패 %d, 건너뜀 %d\n", f, res.Total, res.Failed, res.Skipped)
	}
	return nil
}

func outputSet(args []string) error {
	values := map[string]string{}
	for _, a := range args {
		k, v, ok := strings.Cut(a, "=")
		if !ok {
			return fmt.Errorf("<키>=<값> 이어야 한다: %q", a)
		}
		values[k] = v
	}
	if len(values) == 0 {
		return errors.New("arc output set <키>=<값>...")
	}
	b, err := json.Marshal(values)
	if err != nil {
		return err
	}
	return send("/v1/outputs", nil, bytes.NewReader(b), nil)
}

func outputGet(args []string) error {
	if len(args) != 1 {
		return errors.New("arc output get [<워크플로>/]<키>")
	}
	q := url.Values{"key": {args[0]}}
	if w, k, ok := strings.Cut(args[0], "/"); ok {
		q = url.Values{"workflow": {w}, "key": {k}}
	}
	res, err := call(http.MethodGet, "/v1/outputs", q, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", args[0], err)
	}
	defer res.Body.Close()
	_, err = io.Copy(os.Stdout, res.Body)
	fmt.Println()
	return err
}

func whoami() error {
	res, err := call(http.MethodGet, "/v1/whoami", nil, nil)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	_, err = io.Copy(os.Stdout, res.Body)
	return err
}
