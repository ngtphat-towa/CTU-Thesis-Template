# Pull requests

1. Fork + branch from `dev`: `git checkout -b feature/<name> dev`.
2. Implement with `task ci` green at each step (docs: `task docs:check`).
3. Push and open a PR against `dev` with a summary, test evidence, and
   screenshots for UI/docs changes.
4. CI must pass on ubuntu/windows/macos. Docs PRs validate but **never deploy**.
5. Maintainer review → merge (no force-push). `dev → main` promotions are
   separate maintainer PRs; production docs/releases deploy only from `main`.
