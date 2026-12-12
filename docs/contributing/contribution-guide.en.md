# Contribution guide

Bug reports and feature requests use the issue templates in
`.github/ISSUE_TEMPLATE/`. Check existing issues first; include steps to
reproduce and screenshots/logs when relevant.

Before opening a PR:

- Branch from `dev` (`feature/<name>`).
- `task ci` green; typst template changes must also compile in English and
  Vietnamese (`task template:verify`, Typst ≥ 0.12.0); docs changes also
  pass `task docs:check`. Useful dev commands: `task smoke`, `task --list`.
- Conventional Commit messages (release notes are grouped from PR labels
  mapped from those prefixes; keep PR labels in sync).
- Update docs in the same PR as CLI/schema/academic changes.
- Conventional Commit messages (release notes are generated from them).

Full process: [Pull requests](pull-requests.md). Standards:
[Coding standards](coding-standards.md). The canonical
`CONTRIBUTING.md` lives at the repository root.
