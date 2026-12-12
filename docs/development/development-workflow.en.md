# Development workflow

1. Branch from `dev`: `git checkout -b feature/<name> dev`.
2. Implement in small steps; run `task ci` before pushing.
3. Open a PR targeting `dev`. CI (fmt/vet/test/template-compile) must pass
   on ubuntu/windows/macos.
4. Maintainer review; merge to `dev` (no force-push, ever).
5. Promotion PRs `dev → main` carry validated changes to production:
   documentation deploys and release tags only ever come from `main`.

Conventional Commits are required (release notes are generated from them).
CLI changes must update CLI reference + guide content in the same PR;
schema changes must update the configuration reference.
