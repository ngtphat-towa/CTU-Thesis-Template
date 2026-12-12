# Environment setup

`ctu-thesis setup` prepares your writing environment:

1. Detects OS/architecture.
2. Checks Typst installation and version (≥ 0.12.0 required).
3. Checks for the Times New Roman font (warning only if missing).
4. Offers a **user-level** Typst install (into `~/.local/bin` on Linux/macOS,
   `~/bin` on Windows; no admin rights), only with your explicit
   confirmation on an interactive terminal. Nothing is downloaded silently.
   With `--no-input`, setup only checks, prints manual steps, and changes
   nothing (a not-ready environment exits non-zero). A missing font alone
   still counts as ready: only Typst presence and version gate readiness.

`ctu-thesis doctor` is the read-only diagnostic: it reports the same checks
and exits non-zero when Typst is missing or too old, without modifying
anything.

No local Typst? Use the [Typst web app](https://typst.app/) as an alternative
workflow. Font problems: see [Fonts](../troubleshooting/fonts.md).
