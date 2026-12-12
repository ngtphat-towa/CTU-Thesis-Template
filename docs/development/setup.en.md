# Development setup

Requirements: Go ≥ 1.26.0 (the `go.mod` floor), Git, Python 3.12 for the
docs toolchain, and Typst ≥ 0.12.0 only for template compile checks
(`template:verify` skips them with an explicit NOT RUN message when Typst
is absent).

```bash
git clone https://github.com/ngtphat-towa/CTU-Thesis-Template.git
cd CTU-Thesis-Template
go build ./...          # or: task ci
```

Dev task runner is Go Task, install it for development only
(`go install github.com/go-task/task/v3/cmd/task@latest`); students never
need it. Documentation tooling lives in a separate Python venv
(`task docs:install`).

Branch model: `feature/* → dev → main`. Documentation publishing is
enforced to `main` by workflow conditions; releases are a maintainer
convention: only tag releases from validated `main` commits (the release
workflow itself accepts any tag or dispatch ref).
