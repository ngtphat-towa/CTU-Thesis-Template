# CI/CD

| Workflow | Triggers | Jobs |
|---|---|---|
| `ci.yml` | PR → `main`/`dev`, push `dev`, dispatch | fmt/vet/test/template-compile on ubuntu/windows/macos; shellcheck + PowerShell parse |
| `docs.yml` | PRs touching docs (validate only), push `dev` (validate), push `main` (build + deploy), dispatch (deploy only from `main` when opted in) | Strict MkDocs build, `scripts/docs_check.py`, Pages artifact upload, deploy job (`pages: write`, `id-token: write`, `github-pages` environment) — **never on PRs** |
| `release.yml` | Tag `v*.*.*`, dispatch | Verify via `task ci`, GoReleaser matrix publish, `SHA256SUMS`, generated notes |
| `scheduled-checks.yml` | Weekly cron, dispatch | External link check (lychee), dependency freshness |

Publishing rules: documentation deploys only from validated `main`;
releases only from tags on `main`; no `gh-pages` branch involved —
Pages source must be **GitHub Actions**.
