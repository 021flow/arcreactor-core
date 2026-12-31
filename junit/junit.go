// Package junit 은 JUnit XML 을 읽는다. jest·vitest·pytest·gradle·go-junit-report 등이 이 형식으로 낸다.
package junit

import (
	"encoding/xml"
	"errors"
	"io"
	"strconv"
	"strings"
)

// TestCase 는 한 테스트의 판정과 실행 시간, 실패 사유를 담는다.
type TestCase struct {
	Suite      string `json:"suite"`
	Name       string `json:"name"`
	File       string `json:"file,omitempty"`
	Status     string `json:"status"` // passed·failed·skipped
	DurationMS int64  `json:"duration_ms"`
	Message    string `json:"message,omitempty"`
}

type suite struct {
	Name   string  `xml:"name,attr"`
	File   string  `xml:"file,attr"`
	Suites []suite `xml:"testsuite"`
	Cases  []tcase `xml:"testcase"`
}

type tcase struct {
	Name      string  `xml:"name,attr"`
	ClassName string  `xml:"classname,attr"`
	File      string  `xml:"file,attr"`
	Time      string  `xml:"time,attr"`
	Failure   []fault `xml:"failure"`
	Error     []fault `xml:"error"`
	Skipped   *fault  `xml:"skipped"`
}

type fault struct {
	Message string `xml:"message,attr"`
	Text    string `xml:",chardata"`
}

const maxMessage = 8 << 10

// Parse 는 테스트 하나하나를 돌려준다. limit 개를 넘으면 오류다.
func Parse(r io.Reader, limit int) ([]TestCase, error) {
	dec := xml.NewDecoder(r)
	dec.CharsetReader = func(_ string, in io.Reader) (io.Reader, error) { return in, nil }
	var out []TestCase
	found := false
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		start, ok := tok.(xml.StartElement)
		if !ok || (start.Name.Local != "testsuites" && start.Name.Local != "testsuite") {
			continue
		}
		found = true
		var s suite
		if err := dec.DecodeElement(&s, &start); err != nil {
			return nil, err
		}
		if start.Name.Local == "testsuites" {
			s.Name = "" // 전체 묶음의 이름은 테스트를 구분하는 데 쓸모가 없다
		}
		if out = flatten(s, "", out); len(out) > limit {
			return nil, errors.New("테스트가 너무 많다")
		}
	}
	if !found {
		return nil, errors.New("JUnit XML 이 아니다")
	}
	return out, nil
}

func flatten(s suite, file string, out []TestCase) []TestCase {
	if s.File != "" {
		file = s.File
	}
	for _, c := range s.Cases {
		t := TestCase{Suite: s.Name, Name: c.Name, File: c.File, Status: "passed"}
		if t.File == "" {
			t.File = file
		}
		if c.ClassName != "" && c.ClassName != s.Name && !strings.Contains(c.Name, c.ClassName) {
			t.Suite = strings.TrimSpace(s.Name + " › " + c.ClassName)
			if s.Name == "" {
				t.Suite = c.ClassName
			}
		}
		if sec, err := strconv.ParseFloat(strings.ReplaceAll(c.Time, ",", ""), 64); err == nil && sec >= 0 && sec < 1e7 {
			t.DurationMS = int64(sec * 1000)
		}
		switch {
		case len(c.Failure)+len(c.Error) > 0:
			t.Status = "failed"
			for _, f := range append(c.Failure, c.Error...) {
				text := strings.TrimSpace(f.Text)
				if msg := strings.TrimSpace(f.Message); msg != "" && !strings.HasPrefix(text, msg) {
					text = strings.TrimSpace(msg + "\n" + text)
				}
				t.Message = strings.TrimSpace(t.Message + "\n" + text)
			}
			if len(t.Message) > maxMessage {
				t.Message = strings.ToValidUTF8(t.Message[:maxMessage], "") + "\n…"
			}
		case c.Skipped != nil:
			t.Status = "skipped"
		}
		out = append(out, t)
	}
	for _, sub := range s.Suites {
		out = flatten(sub, file, out)
	}
	return out
}
