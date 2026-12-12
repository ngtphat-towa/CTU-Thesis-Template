# Compilation problems

`ctu-thesis check` includes a compile step only when a `typst` binary is
found. Without one it reports `compilation.skipped` at INFO severity
(not a failure, even under `--strict`). The step never checks the Typst
version: an old Typst on PATH is attempted and fails at compile time with
the raw Typst output (truncated). The ≥ 0.12.0 gate lives in
`ctu-thesis doctor` / `setup` probing.

Common causes:

- **Typst missing or < 0.12.0**, run `ctu-thesis doctor` for the version
  verdict, then [Environment setup](../getting-started/environment-setup.md).
- **Broken `#include`**, `structure.include.missing` in `check` names the file.
- **Missing image**, `resources.image.missing`; fix the relative path.
- **Unresolved citation**, compile may still succeed, but `check` flags
  `references.citation.missing`. See [References](references.md).
- **Font warnings** (`unknown font family`) are warnings, not failures.
  See [Fonts](fonts.md).

Raw debugging (advanced): `typst compile main.typ out.pdf` in the project root.
