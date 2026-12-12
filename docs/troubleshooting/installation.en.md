# Installation problems

- **`ctu-thesis: command not found`**, the install directory is not on PATH
  yet. The installer prints the exact line to add; open a new terminal after.
- **Checksum mismatch**, the installer refuses. Re-run once; if it persists,
  report upstream with the printed hashes. Never bypass verification.
- **Unsupported architecture**, only amd64/arm64 releases exist for
  Windows/Linux/macOS.
- **No version given / cannot resolve latest**, pass a version explicitly:
  shell `--version <x.y.z>`, PowerShell `-Version <x.y.z>`, or the
  environment variable `CTU_THESIS_VERSION` in both. Also check network
  access to github.com. (With a non-GitHub release base URL there is no
  "latest" lookup at all: a version is required.)
- **Update checks**: both installers support `--check`/`-Check`, exiting
  `0` when the installed version matches the target and `3` when an update
  (or a first install) is pending. That differs from
  `ctu-thesis update --check`, which always exits `0` and only prints the
  relation. Re-running an installer at the installed version is a no-op
  unless `--force` (or `CTU_THESIS_FORCE=1`) is given; directory overrides
  are `CTU_THESIS_INSTALL_DIR` (default `~/.local/bin`) and, on Windows,
  `%LOCALAPPDATA%\Programs\ctu-thesis`.
- **Still stuck**, run `ctu-thesis doctor` (if the binary works) and see
  [Common problems](common-problems.md).
