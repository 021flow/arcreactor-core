# Arcreactor Core

Render reusable YAML workflows from Go or a shell. The built-in Node.js and Python checks target Woodpecker CI. Supply a template directory to generate native YAML for another CI system. Rendering runs offline and never executes workflow commands.

## Use the CLI with another CI system

```sh
go install ./cmd/arc-expand
# Ensure the Go installation bin directory is on PATH.
arc-expand -library examples/library < examples/github.yaml > checks.yml
```

The [caller](../examples/github.yaml) selects `arc/github-node` and sets Node.js to 22. The [template](../examples/library/github-node.yaml) defines a GitHub Actions job that runs `npm ci` and `npm test`. Review the generated file and commit it under `.github/workflows/` in a project with a package lock and a test script. Regenerate it after changing the template or caller.

For other providers, put their native YAML under the template's `workflow` key. Declare parameters under `inputs` and reference them with `{{ inputs.name }}`. The CLI resolves `uses: arc/name` to `<library>/name.yaml`. A custom directory replaces the built-ins. Caller keys outside `uses`, `with`, and `inputs` override top-level workflow keys.

Use trusted templates and callers. Plain YAML and files that fail parsing can pass through unchanged. Validate the result with the target CI system before running it.

## Use the Go library

Install from a consumer module.

```sh
go get github.com/021flow/arcreactor-core@main
```

```go
package main

import (
    "fmt"
    "log"

    arc "github.com/021flow/arcreactor-core"
)

func main() {
    yaml, inputs, err := arc.Expand("check.yaml", "uses: arc/node-check\nwith:\n  node: 24\n")
    if err != nil {
        log.Fatal(err)
    }
    log.Printf("%d manual inputs", len(inputs))
    fmt.Print(yaml)
}
```

The second return value describes manual inputs declared by the caller. Running the bundled workflows requires a Linux agent with the arc CLI and hub socket.

| Package | Purpose |
| --- | --- |
| Root | Expand built-in workflows with `Expand` and `Builtin` |
| `ext` | Pass a custom `Library` to `ext.Expand` or serve the Woodpecker HTTP extension |
| `junit` | Parse JUnit XML into individual test results with `Parse(reader, limit)` |
| `store` | Open SQLite and file storage with `Open(dir)` and call `Close` when done |

[Workflow authoring](workflows.md) · [Hub and web UI](hub.md)

## Development

```sh
go test ./...
go vet ./...
go build ./...
docker build -t arc-hub .
```

For the web UI, use Node.js 24 and the pnpm version specified in web/package.json. Run `pnpm install --frozen-lockfile` in web and follow the [web checks](../web/README.md).

This private development version has no public license for original code yet. Woodpecker-derived web code retains its [Apache 2.0 license](../web/LICENSE) and [notices](../web/NOTICE).
