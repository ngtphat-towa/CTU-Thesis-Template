# Pull requests

1. Fork + branch from `dev`: `git checkout -b feature/<name> dev`.
2. Implement with `task ci` green at each step (template changes:
   `task template:verify` for en/vi compiles; docs: `task docs:check`).
   Commit with Conventional Commits and label the PR accordingly.
3. Push and open a PR against `dev` with a summary, test evidence, and
   screenshots for UI/docs changes.
4. CI must pass on ubuntu/windows/macos. Docs PRs validate but **never deploy**.
5. Maintainer review → merge (no force-push). `dev → main` promotions are
   separate maintainer PRs; production docs/releases deploy only from `main`.
