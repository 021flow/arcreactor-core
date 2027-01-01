// Command arc-expand renders a workflow from stdin for any YAML-based runner.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	arc "github.com/021flow/arcreactor-core"
	"github.com/021flow/arcreactor-core/ext"
)

func render(in io.Reader, out io.Writer, dir string) error {
	src, err := io.ReadAll(in)
	if err != nil {
		return err
	}
	library := arc.Builtin
	if dir != "" {
		library = func(name string) ([]byte, error) {
			return os.ReadFile(filepath.Join(dir, name+".yaml"))
		}
	}
	result, _, err := ext.Expand(ext.File{Name: "stdin.yaml", Data: string(src)}, library)
	if err != nil {
		return err
	}
	_, err = io.WriteString(out, result.Data)
	return err
}

func main() {
	dir := flag.String("library", "", "directory of workflow templates (defaults to built-ins)")
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := render(os.Stdin, os.Stdout, *dir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
