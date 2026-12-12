# Release process

1. Land changes on `main` via `dev` promotion (green CI matrix required).
2. In `CHANGELOG.md` only, rename `[Unreleased]` to `[x.y.z] - YYYY-MM-DD`
   (newest first) and start a fresh `[Unreleased]`. `RELEASE.md` holds the
   ritual and asset table, not changelog entries; do not mirror entries into it.
3. Verify locally on a clean tree: `task ci`, `goreleaser check`, and
   `goreleaser release --snapshot --clean` (builds all targets plus
   `SHA256SUMS`, publishes nothing). `task release:check` wraps the config
   check but silently skips when GoReleaser is not installed; `task docs:check`
   is a useful extra for docs-touching releases.
4. Tag `vx.y.z` and push (nothing in code is bumped: GoReleaser stamps only
   the CLI version from the tag via ldflags; template/schema/ruleset versions
   are source constants). Alternatively dispatch `release.yml` with a version
   input: it validates `X.Y.Z`, refuses existing tags, and creates the tag.
   The workflow verifies via `task ci`, builds 6 platform archives, writes
   `SHA256SUMS`, and publishes the GitHub Release with label-grouped notes.
5. Verify the published assets: download `SHA256SUMS` and your platform
   archive, run `sha256sum --check SHA256SUMS` (or `shasum -a 256 --check`),
   and smoke-test the pinned installer (`CTU_THESIS_VERSION=X.Y.Z`);
   `ctu-thesis version` must equal the tag. Never hand-upload replacement
   assets to an existing release: delete release + tag and fix forward.
6. Documentation deploys via `docs.yml` only when the `main` commit touches
   docs paths (`docs/**`, `mkdocs.yml`, `requirements-docs.txt`, docs tools);
 otherwise dispatch it manually from `main` with `deploy=true`.

Never reuse a version number. Rollback = delete release + tag, fix forward.
