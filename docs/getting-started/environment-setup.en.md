# Environment setup

`ctu-thesis setup` prepares your writing environment:

1. Detects OS/architecture.
2. Checks Typst installation and version (≥ 0.12.0 required).
3. Checks for the Times New Roman font (warning only if missing).
4. Offers a **user-level** Typst install (into `~/.local/bin`, no admin
   rights) — only with your explicit confirmation. Nothing is downloaded
   silently. With `--no-input`, setup only checks and prints manual steps.

`ctu-thesis doctor` is the read-only version: diagnostics, no modifications.

No local Typst? Use the [Typst web app](https://typst.app/) as an alternative
workflow. Font problems: see [Fonts](../troubleshooting/fonts.md).
