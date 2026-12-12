# CI/CD

| Workflow | Triggers | Jobs |
|---|---|---|
| `ci.yml` | PR → `main`/`dev`, push `main`/`dev`, dispatch | fmt/vet/test/template-compile/coverage gate on ubuntu/windows/macos; shellcheck + PowerShell parse |
| `docs.yml` | PRs touching docs (validate only), push `dev` (validate), push `main` (build + deploy), dispatch (deploy only from `main` when opted in) | Strict MkDocs build, `tools/docscheck` + `tools/genllms`, Pages artifact upload, deploy job (`pages: write`, `id-token: write`, `github-pages` environment), **never on PRs** |
| `release.yml` | Tag `v*.*.*`, dispatch | Verify via `task ci`, GoReleaser matrix publish, `SHA256SUMS`, generated notes |
| `scheduled-checks.yml` | Weekly cron (Mondays 06:00 UTC), dispatch | External link check (lychee) |

Path filters keep pipelines focused: `ci.yml` runs only for Go code, go.mod/sum,
Taskfile, embedded template assets, tools, tests, installer scripts, and the
CI/release workflows themselves; `docs.yml` runs only for `docs/**`,
`mkdocs.yml`, `requirements-docs.txt`, the Go docs tools, and its own workflow.
Docs-only changes skip the Go matrix; code-only changes skip the docs build.

Publishing rules: documentation deploys only from validated `main`;
releases only from tags on `main`; no `gh-pages` branch involved,
Pages source must be **GitHub Actions** [16], [17] (releases via GoReleaser [14]).

## Enabling GitHub Pages (one-time, repository admin)

The `phatngth-dev` maintainer account has write (not admin) access, and the
Pages API returns 404 for non-admins. A repository **admin** must do this once
(**completed 2026-12-12**; verified via API: `build_type=workflow`):

1. Repository **Settings → Pages**.
2. Under **Build and deployment → Source**, choose **GitHub Actions**.
3. Save. (No branch/folder source, do not select "Deploy from a branch".)

After that, merging the `dev → main` promotion PR (or dispatching
`docs.yml` from `main` with `deploy=true`) publishes
<https://ngtphat-towa.github.io/CTU-Thesis-Template/>. (Before this was
enabled on 2026-12-12, the deploy job failed by design while waiting for
the admin step; build/validate stayed green throughout.)

Permissions and concurrency: CI and Docs run with top-level
`contents: read`; the deploy job alone gets `pages: write` +
`id-token: write` in the `github-pages` environment. CI cancels superseded
runs; Docs deploys never cancel in progress. The release workflow checks
out with full history (`fetch-depth: 0`) under `contents: write`. A
README-only change triggers neither CI nor Docs (external links are
covered by the weekly scheduled check).
