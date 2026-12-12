# Contributing to CTU Thesis Template

Thank you for your interest in contributing to the CTU Thesis Template! We welcome contributions from everyone.

## How to Contribute

### Reporting Bugs
If you find a bug, please create a new issue using the [Bug Report Template](.github/ISSUE_TEMPLATE/bug_report.md).
- **Check for existing issues** to avoid duplicates.
- **Describe the bug** clearly, including steps to reproduce.
- **Include screenshots** or error logs if applicable.

### Requesting Features
If you have an idea for a new feature, please use the [Feature Request Template](.github/ISSUE_TEMPLATE/feature_request.md).
- Explain **why** the feature is needed.
- Describe **how** it should work.

### Submitting Changes (Pull Requests)
1.  **Fork** the repository.
2.  **Clone** your fork locally.
3.  **Create a new branch** from `dev` for your feature or fix (`git checkout -b feature/my-new-feature dev`).
4.  **Make your changes** (see Style Guide).
5.  **Test your changes**: `task ci` must pass, and embedded-template changes must compile in English and Vietnamese (`task template:verify`, requires Typst ≥ 0.12.0).
6.  **Commit** your changes with [Conventional Commits](https://www.conventionalcommits.org/) messages (used for release notes).
7.  **Push** to your fork (`git push origin feature/my-new-feature`).
8.  **Open a Pull Request** targeting the `dev` branch of the original repository. Maintainers promote `dev` to `main` separately; never target `main` directly with feature work.

## Development

- **Task runner:** Go Task (`Taskfile.yml`), `task ci`, `task test`, `task smoke`, `task --list`. Task is a developer tool; students never need it.
- **Single source of truth:** all Typst template content lives in `internal/assets/templates/default/` and is embedded via Go `embed`. Never copy Typst source into Go strings or scripts.
- **Student config:** `thesis.toml` (schema v1, `internal/config`). Typst reads it via `template/config.typ` (`toml()`); invalid localized fields fall back instead of breaking the compile, `ctu-thesis check` reports them.
- **Academic rules:** do not invent formatting requirements. The evidence base and its limits are documented in `docs/explanation/ctu-standard-research.md`; department/advisor variance must stay visible in user-facing text.
- **Versioning:** CLI, template, config schema, and ruleset versions are independent (`internal/version`, `ctu-thesis version`). Template changes bump the template version and record changes in `CHANGELOG.md`.

## Style Guide
- Go: `gofmt` clean, `go vet` clean; one responsibility per file under `internal/`.
- Typst: keep `template/` (style system) maintainer-owned; comments for complex logic.
- Docs: user-facing text exists in English and Vietnamese (`internal/guide/`; the root `README.md` contains both languages, Vietnamese first).

## Documentation

- Documentation source lives in `docs/` (MkDocs, Diátaxis layout) and is published to GitHub Pages; the generated `site/` output is never edited or committed.
- English and Vietnamese pages must stay in parity: every `page.md` has a `page.vi.md` sibling (enforced in CI by the equivalent direct steps: strict MkDocs build plus the Go docs checker; locally via `task docs:check`).
- CLI changes update the CLI reference/guide in the same PR; config-schema changes update the configuration reference; academic formatting changes update the formatting/explanation pages (with primary-source evidence, never invented rules).
- Local workflow: `task docs:install`, `task docs:serve`, `task docs:build`, `task docs:check`, `task docs:deploy-check`. PRs validate docs but never deploy; only `main` deploys.

## Questions?
If you have any questions, feel free to open a [Discussion](https://github.com/ngtphat-towa/CTU-Thesis-Template/discussions) or an Issue.
