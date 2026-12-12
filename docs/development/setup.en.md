# Development setup

Requirements: Go (see `go.mod` for the floor version), Git, and Typst ≥ 0.12.0
for template compile checks.

```bash
git clone https://github.com/ngtphat-towa/CTU-Thesis-Template.git
cd CTU-Thesis-Template
go build ./...          # or: task ci
```

Dev task runner is Go Task — install it for development only
(`go install github.com/go-task/task/v3/cmd/task@latest`); students never
need it. Documentation tooling lives in a separate Python venv
(`task docs:install`).

Branch model: `feature/* → dev → main`. `main` is the only branch that can
publish documentation or releases.
