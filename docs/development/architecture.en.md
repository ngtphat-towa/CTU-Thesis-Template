# Development architecture

```
cmd/ctu-thesis/main.go        entry point; maps errors to exit codes 0/1/2
internal/cli/                 Cobra commands (presentation only)
internal/project/             temp-dir-then-move project generation, init
internal/config/              thesis.toml schema/load/save/validate
internal/environment/         Typst/font detection, consent-gated install
internal/validation/          coded validators (structure/config/content/…)
internal/document/            Typst subprocess build
internal/template/            version status (report-only)
internal/guide/               embedded EN/VI guide content
internal/update/              self-update (download, checksum, replace)
internal/assets/              go:embed canonical template + integrity tests
internal/version/             CLI/template/schema/ruleset versions
tests/integration/            golden workflow: create → check → build
tools/genllms, tools/docscheck   llms.txt generation, docs checks (Go)
tools/coveragegate/           coverage thresholds for task ci
docs/                         this documentation site (MkDocs source)
```

Rules: CLI parses and renders; services validate and return coded errors.
Writers are injected (`cmd.SetOut/SetErr`) so commands are testable
in-process. Template content is never duplicated into Go strings.
