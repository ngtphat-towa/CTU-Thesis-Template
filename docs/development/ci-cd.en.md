# CI/CD

| Workflow | Triggers | Jobs |
|---|---|---|
| `ci.yml` | PR → `main`/`dev`, push `dev`, dispatch | fmt/vet/test/template-compile on ubuntu/windows/macos; shellcheck + PowerShell parse |
| `docs.yml` | PRs touching docs (validate only), push `dev` (validate), push `main` (build + deploy), dispatch (deploy only from `main` when opted in) | Strict MkDocs build, `tools/docscheck` + `tools/genllms`, Pages artifact upload, deploy job (`pages: write`, `id-token: write`, `github-pages` environment) — **never on PRs** |
| `release.yml` | Tag `v*.*.*`, dispatch | Verify via `task ci`, GoReleaser matrix publish, `SHA256SUMS`, generated notes |
| `scheduled-checks.yml` | Weekly cron, dispatch | External link check (lychee), dependency freshness |

Publishing rules: documentation deploys only from validated `main`;
releases only from tags on `main`; no `gh-pages` branch involved —
Pages source must be **GitHub Actions**.

## Enabling GitHub Pages (one-time, repository admin)

The `phatngth-dev` maintainer account has write (not admin) access, and the
Pages API returns 404 for non-admins. A repository **admin** must do this once
(**completed 2026-12-12**; verified via API: `build_type=workflow`):

1. Repository **Settings → Pages**.
2. Under **Build and deployment → Source**, choose **GitHub Actions**.
3. Save. (No branch/folder source — do not select "Deploy from a branch".)

After that, merging the `dev → main` promotion PR (or dispatching
`docs.yml` from `main` with `deploy=true`) publishes
<https://ngtphat-towa.github.io/CTU-Thesis-Template/>. Until Pages is
enabled, the deploy job fails by design — that failure means "waiting for
the admin step", not a docs build problem (build/validate stays green).
