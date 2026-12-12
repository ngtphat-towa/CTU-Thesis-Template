# Coding standards

- **Go:** `gofmt` clean, `go vet` clean; one responsibility per file;
  CLI is presentation-only, services return coded errors.
- **Typst:** the embedded tree under `internal/assets/templates/default/`
  is the single source of truth, never copy Typst into Go strings or scripts.
- **Config:** students edit `thesis.toml` only; academic rules live in
  maintainer presets, never invented measurements.
- **i18n:** every user-facing string exists in English and Vietnamese;
  `term()` keys are added to both dictionaries.
- **Docs:** Diátaxis placement (tutorial/guide/reference/explanation);
  `llms.txt` is generated at build time (never hand-edited), while the CLI
  reference is a maintained snapshot of `--help` output, updated in the
  same PR as CLI changes.
- **Commits:** Conventional Commits; no force-push; preserve history.
