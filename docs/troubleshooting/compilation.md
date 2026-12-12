# Compilation problems

`ctu-thesis check` includes a compile step when Typst is present; failures
surface the first Typst errors with a `guide compilation-errors` pointer.

Common causes:

- **Typst missing or < 0.12.0** — `ctu-thesis doctor`, then
  [Environment setup](../getting-started/environment-setup.md).
- **Broken `#include`** — `structure.include.missing` in `check` names the file.
- **Missing image** — `resources.image.missing`; fix the relative path.
- **Unresolved citation** — compile may still succeed, but `check` flags
  `references.citation.missing`. See [References](references.md).
- **Font warnings** (`unknown font family`) are warnings, not failures.
  See [Fonts](fonts.md).

Raw debugging (advanced): `typst compile main.typ out.pdf` in the project root.
