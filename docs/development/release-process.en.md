# Release process

1. Land changes on `main` via `dev` promotion (green CI matrix required).
2. Move `CHANGELOG.md` `[Unreleased]` → `[x.y.z] - YYYY-MM-DD`; mirror the
   same content in `RELEASE.md` (newest first, `Latest` marker, assets table).
3. Verify locally: `task ci`, `task docs:check`, `task release:check`,
   `goreleaser release --snapshot --clean` (optional but recommended).
4. Tag `vx.y.z`; `release.yml` verifies, builds 6 platform archives,
   writes `SHA256SUMS`, and publishes the GitHub Release with generated notes.
5. Verify release assets + installer smoke run (`ctu-thesis version`).
6. Documentation deploys separately via `docs.yml` from the same `main` commit.

Never reuse a version number. Rollback = delete release + tag, fix forward.
