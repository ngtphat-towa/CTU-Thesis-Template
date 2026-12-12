# Task runner

Go Task (`Taskfile.yml`) is the single dev/CI entry point — local and CI
cannot drift because CI calls the same tasks.

| Task | Purpose |
|---|---|
| `task ci` | fmt-check + vet + tests + template verify (the gate) |
| `task test` / `task vet` / `task fmt` | Individual gates |
| `task template:verify` | Embedded assets + en/vi compiles |
| `task smoke` | Build binary, scaffold temp project, assert contents |
| `task coverage` | Coverage profile + total |
| `task docs:install` | Create docs venv, install pinned docs deps |
| `task docs:serve` | Local MkDocs dev server with reload |
| `task docs:build` | Strict MkDocs build into `site/` |
| `task docs:check` | Strict build + link/parity/base-path/llms checks |
| `task docs:deploy-check` | All deployment validation, publishes nothing |
| `task release:check` | Validate GoReleaser config (skips if absent) |
| `task release:snapshot` | Local snapshot release (no publishing) |

Students never install Task — only the `ctu-thesis` binary.
