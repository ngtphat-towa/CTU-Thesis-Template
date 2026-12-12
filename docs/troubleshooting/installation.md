# Installation problems

- **`ctu-thesis: command not found`** — the install directory is not on PATH
  yet. The installer prints the exact line to add; open a new terminal after.
- **Checksum mismatch** — the installer refuses. Re-run once; if it persists,
  report upstream with the printed hashes. Never bypass verification.
- **Unsupported architecture** — only amd64/arm64 releases exist for
  Windows/Linux/macOS.
- **No version given / cannot resolve latest** — pass `-Version` /
  `CTU_THESIS_VERSION explicitly, or check network access to github.com.
- **Still stuck** — run `ctu-thesis doctor` (if the binary works) and see
  [Common problems](common-problems.md).
