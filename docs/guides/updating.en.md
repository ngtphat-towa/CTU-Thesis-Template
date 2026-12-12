# Updating the CLI

## updating

What: `ctu-thesis update` checks GitHub Releases and installs a newer binary over the current one, verifying SHA256SUMS before replacing anything.
When: when `ctu-thesis update --check` reports an update, or when you deliberately want a specific older version (downgrade).
How: run `ctu-thesis update --check` to see availability, then `ctu-thesis update` to install; add `--no-input` to skip confirmation, `--version 0.1.0` for a specific release, or `--force` to reinstall the same version.
Mistake: expecting an update to change your thesis files, it only replaces the ctu-thesis binary; project files are never touched by updates.
Fix: if a download fails its checksum the update aborts and the current binary stays in place; re-run when the network is stable.
