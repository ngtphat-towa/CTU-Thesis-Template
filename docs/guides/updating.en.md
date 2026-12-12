# Updating the CLI

## updating

What: `ctu-thesis update` checks GitHub Releases and installs a newer binary over the current one, verifying SHA256SUMS before replacing anything.
When: when `ctu-thesis update --check` reports an update, or when you deliberately want a specific older version (downgrade).
How: run `ctu-thesis update --check` to see availability, then `ctu-thesis update` to install (it asks for confirmation on an interactive terminal; `--no-input` skips that, and `--check` never installs anything). Use `--version <released-version>` for a specific published release, or `--force` to reinstall the same version.
Mistake: expecting an update to change your thesis files, it only replaces the ctu-thesis binary, never your project files. Binaries older than v0.3.0 have no `update` command at all; upgrade those by rerunning the install command, which detects the installed version. Template upgrades are not yet available (`ctu-thesis template upgrade` refuses and changes nothing; use `template status` to see your version), and Typst itself is managed separately by `setup`/`doctor`.
Fix: if a download fails its checksum the update aborts and the current binary stays in place; re-run when the network is stable.
