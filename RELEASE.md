# Releasing ctu-thesis

Manual release ritual for maintainers. Students never need this file.

## What a release is

A release is a git tag `vX.Y.Z`. The Release workflow (`.github/workflows/release.yml`)
builds six binaries with GoReleaser (`.goreleaser.yaml`), stamps the CLI version
from the tag via `-ldflags -X .../internal/version.CLI={{.Version}}`, publishes a
GitHub Release with label-grouped notes (`.github/release.yml`), and attaches
the archives plus `SHA256SUMS`. **No version is bumped in code**: `CLI` comes
from the tag; `Template`, `Schema`, and `Ruleset` in `internal/version` are
static defaults and only change when the template tree or config schema itself
changes (see spec §8 — four independent versions: CLI, template, config
`schema_version`, academic ruleset).

## Release assets

| Asset | Contents |
|---|---|
| `ctu-thesis_<version>_linux_amd64.tar.gz` | Linux x86-64 binary |
| `ctu-thesis_<version>_linux_arm64.tar.gz` | Linux ARM64 binary |
| `ctu-thesis_<version>_darwin_amd64.tar.gz` | macOS x86-64 binary |
| `ctu-thesis_<version>_darwin_arm64.tar.gz` | macOS ARM64 binary |
| `ctu-thesis_<version>_windows_amd64.zip` | Windows x86-64 binary |
| `ctu-thesis_<version>_windows_arm64.zip` | Windows ARM64 binary |
| `SHA256SUMS` | SHA-256 checksums for every archive above |

## Process

1. **Finish the changelog.** In `CHANGELOG.md`, rename the `[Unreleased]`
   section to the new versioned heading, newest release first:
   `## [X.Y.Z] - YYYY-MM-DD`. Keep headings in that exact
   `[x.y.z] - date` form. Mark the newest entry as the current release
   (the `Latest` marker on its heading/link reference at the bottom of the
   file) and start a fresh, empty `[Unreleased]` section above it. Do not
   reuse or edit a version that has already been tagged.
2. **Verify locally** on a clean tree:
   ```bash
   task ci
   goreleaser check
   goreleaser release --snapshot --clean   # builds all targets + SHA256SUMS, publishes nothing
   ```
3. **Tag and push.** The tag name is the release version — nothing else is bumped:
   ```bash
   git tag -a vX.Y.Z -m "Release vX.Y.Z"
   git push origin vX.Y.Z
   ```
   (Alternative: run the Release workflow manually via *workflow_dispatch*
   with the version input; it creates and pushes the tag for you.)
4. **Check the release.** The Release workflow runs `task ci`, then GoReleaser.
   Confirm on the GitHub Release page: it is published (not draft), notes are
   grouped by the categories in `.github/release.yml`, and all six archives
   plus `SHA256SUMS` are attached.
5. **Verify the assets.** Download `SHA256SUMS` and the archives for your
   platform to a scratch directory, then:
   ```bash
   sha256sum --check SHA256SUMS            # Linux / Git Bash
   shasum -a 256 --check SHA256SUMS        # macOS equivalent
   ```
   Every line must report `OK`. Then smoke-test the installer for your OS
   (`scripts/install.sh` or `scripts/install.ps1`, pinned with
   `CTU_THESIS_VERSION=X.Y.Z`) and run `ctu-thesis version` — the CLI version
   must equal the tag.

## If a release goes wrong

Never reuse a published version number. Delete the faulty GitHub Release and
its tag (`git tag -d vX.Y.Z`, `git push origin :refs/tags/vX.Y.Z`), fix forward,
and tag the next patch version. A bad `SHA256SUMS` or a wrong-version binary is
a hard stop: do not hand-upload replacement assets to an existing release.
