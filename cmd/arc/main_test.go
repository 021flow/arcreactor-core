package main

import (
	"archive/tar"
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestParse(t *testing.T) {
	o, err := parse([]string{"--key=a=b", "--path", "x", "--path", "y", "pos", "--", "npm", "--key", "z"}, "key", "path")
	if err != nil || o.one("key") != "a=b" || len(o.values["path"]) != 2 || !slices.Equal(o.rest, []string{"pos"}) || !slices.Equal(o.after, []string{"npm", "--key", "z"}) {
		t.Errorf("%+v %v", o, err)
	}
	for _, bad := range [][]string{{"--nope", "1"}, {"--key"}} {
		if _, err := parse(bad, "key"); err == nil {
			t.Errorf("%v 는 오류여야 한다", bad)
		}
	}
}

func TestExpandAndHash(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, f := range []string{"dist/a.js", "dist/sub/b.js", "dist/sub/c.map", "pkg/a/lock.yaml", "pkg/b/lock.yaml"} {
		write(t, f, f)
	}
	got, err := expand([]string{"dist", "!dist/**/*.map", "없는것"})
	if err != nil || !slices.Equal(got, []string{"dist/a.js", "dist/sub/b.js"}) {
		t.Errorf("%v %v", got, err)
	}
	if d := commonDir(got); d != "dist" {
		t.Errorf("공통 폴더 %s", d)
	}
	h1, err := hashFiles([]string{"pkg/**/lock.yaml"})
	if err != nil || len(h1) != 16 {
		t.Fatalf("%s %v", h1, err)
	}
	write(t, "pkg/b/lock.yaml", "바뀜")
	if h2, _ := hashFiles([]string{"pkg/**/lock.yaml"}); h1 == h2 {
		t.Error("내용이 바뀌면 해시도 바뀌어야 한다")
	}
	if _, err := hashFiles([]string{"none*"}); err == nil {
		t.Error("맞는 파일이 없으면 오류여야 한다")
	}
}

func TestTarRoundTrip(t *testing.T) {
	root := filepath.Join(t.TempDir(), "node_modules")
	write(t, root+"/a/index.js", "내용")
	if err := os.Chmod(root+"/a/index.js", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../a/index.js", root+"/link"); err != nil {
		t.Fatal(err)
	}
	old := time.Unix(1_000_000, 0)
	_ = os.Chtimes(root+"/a/index.js", old, old)
	_ = os.Chtimes(root+"/a", old, old)
	var b bytes.Buffer
	if err := writeTar(&b, []string{root, root + "-없음"}); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
	if err := untar(bytes.NewReader(b.Bytes()), []string{root}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(root + "/a/index.js")
	// 복원 시 파일 생성 권한에는 프로세스의 umask가 적용된다.
	probe := filepath.Join(t.TempDir(), "executable")
	if err := os.WriteFile(probe, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	expected, statErr := os.Stat(probe)
	if statErr != nil {
		t.Fatal(statErr)
	}
	if err != nil || info.Mode().Perm() != expected.Mode().Perm() || !info.ModTime().Equal(old) {
		t.Errorf("%v %v", info, err)
	}
	if d, _ := os.Stat(root + "/a"); !d.ModTime().Equal(old) {
		t.Error("폴더 시각이 되돌아오지 않았다")
	}
	if l, _ := os.Readlink(root + "/link"); l != "../a/index.js" {
		t.Errorf("링크 %q", l)
	}
	if err := writeTar(&b, []string{root + "-없음"}); err == nil {
		t.Error("담을 것이 없으면 저장하지 않아야 한다")
	}
}

func TestUntarStaysInside(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{dir + "/../evil", dir + "-옆", "/etc/x"} {
		var b bytes.Buffer
		w := tar.NewWriter(&b)
		_ = w.WriteHeader(&tar.Header{Name: name, Size: 1, Mode: 0o644, Typeflag: tar.TypeReg})
		_, _ = w.Write([]byte("x"))
		_ = w.Close()
		if err := untar(&b, []string{dir}); err == nil || !strings.Contains(err.Error(), "엉뚱한") {
			t.Errorf("%s: %v", name, err)
		}
	}
}
