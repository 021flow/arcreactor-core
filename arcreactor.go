// Package arcreactor는 기본 워크플로를 내장해 별도 설정 없이 YAML을 변환한다.
package arcreactor

import (
	"embed"
	"github.com/021flow/arcreactor-core/ext"
)

//go:embed workflows/*.yaml
var defaults embed.FS

// Builtin은 node-check와 python-check를 제공하는 ext.Library 구현이다.
func Builtin(name string) ([]byte, error) {
	return defaults.ReadFile("workflows/" + name + ".yaml")
}

// Expand는 기본 라이브러리로 파일을 변환한다. 사용자 라이브러리는 ext.Expand로 지정한다.
func Expand(name, source string) (string, []ext.Input, error) {
	file, inputs, err := ext.Expand(ext.File{Name: name, Data: source}, Builtin)
	return file.Data, inputs, err
}
