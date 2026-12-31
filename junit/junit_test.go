package junit

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	got, err := Parse(strings.NewReader(`<?xml version="1.0" encoding="UTF-8"?>
<testsuites name="vitest">
  <testsuite name="src/a.test.ts" file="src/a.test.ts">
    <testcase classname="src/a.test.ts" name="더하기" time="0.012"/>
    <testcase classname="묶음" name="빼기" time="1.5"><failure message="1 != 2">at a.ts:3</failure></testcase>
    <testsuite name="안쪽"><testcase name="곱하기"><skipped/></testcase></testsuite>
  </testsuite>
  <testsuite name="b"><testcase name="오류"><error>터졌다</error></testcase></testsuite>
</testsuites>`), 10)
	if err != nil || len(got) != 4 {
		t.Fatalf("%+v %v", got, err)
	}
	if got[0].Status != "passed" || got[0].DurationMS != 12 || got[0].Suite != "src/a.test.ts" {
		t.Errorf("%+v", got[0])
	}
	if got[1].Status != "failed" || got[1].Message != "1 != 2\nat a.ts:3" || got[1].Suite != "src/a.test.ts › 묶음" {
		t.Errorf("%+v", got[1])
	}
	if got[2].Status != "failed" && got[3].Status != "failed" {
		t.Errorf("error 도 실패다: %+v", got[2:])
	}
}

func TestParseRejects(t *testing.T) {
	for _, s := range []string{"", "<html/>", "<testsuite><testcase></testsuite>"} {
		if _, err := Parse(strings.NewReader(s), 10); err == nil {
			t.Errorf("%q 는 오류여야 한다", s)
		}
	}
	if _, err := Parse(strings.NewReader(`<testsuite><testcase name="a"/><testcase name="b"/></testsuite>`), 1); err == nil {
		t.Error("개수 상한을 넘으면 오류여야 한다")
	}
}
