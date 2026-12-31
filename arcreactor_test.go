package arcreactor_test

import (
	"fmt"
	arc "github.com/021flow/arcreactor_core"
	"github.com/021flow/arcreactor_core/ext"
	"strings"
	"testing"
)

func ExampleExpand() {
	yaml, _, err := arc.Expand("check.yaml", "uses: arc/node-check\nwith:\n  node: 24\n")
	fmt.Println(strings.Contains(yaml, "node:24-bookworm"), err)
	// Output: true <nil>
}
func TestExpand(t *testing.T) {
	for _, name := range []string{"python-check", "node-check"} {
		out, _, err := arc.Expand("check.yaml", "uses: arc/"+name+"\n")
		if err != nil || !strings.Contains(out, "steps:") {
			t.Fatal(name, err, out)
		}
	}
	const plain = "# comment\nsteps: []\n"
	if out, _, err := arc.Expand("check.yaml", plain); err != nil || out != plain {
		t.Fatal(out, err)
	}
	if _, _, err := ext.Expand(ext.File{Data: "uses: arc/missing"}, nil); err == nil {
		t.Fatal("missing library")
	}
}
