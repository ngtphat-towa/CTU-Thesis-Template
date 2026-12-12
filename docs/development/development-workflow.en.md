# Development workflow

1. Branch from `dev`: `git checkout -b feature/<name> dev`.
2. Implement in small steps; run `task ci` before pushing.
3. Open a PR targeting `dev`. The CI jobs matching the changed paths must
   pass (docs-only PRs run only the Docs workflow on ubuntu; code PRs run
   the ubuntu/windows/macos matrix).
4. Maintainer review; merge to `dev` (no force-push, ever).
5. Promotion PRs `dev → main` carry validated changes to production:
   documentation deploys and release tags only ever come from `main`.

Label every PR (feat/fix/docs/…); release notes are grouped by those labels.
CLI changes must update CLI reference + guide content in the same PR;
schema changes must update the configuration reference.
