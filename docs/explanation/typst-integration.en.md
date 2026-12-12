# Typst integration

- Students edit `thesis.toml`; Typst reads it with `toml("../thesis.toml")`
  from `template/config.typ` (verified on Typst 0.12.0: subdir loads,
  Vietnamese UTF-8, escaped quotes, unit conversion `x * 1cm`).
- `config.typ` synthesizes the legacy `info.en`/`info.vi` + `settings`
  contract with per-locale fallbacks, so existing template files keep
  working unchanged and a missing localized field degrades to a `check`
  warning instead of a compile error.
- The CLI never renders Typst source from Go strings. `build`/`preview`
  run Typst as a subprocess with a project-relative working directory;
  output lands in `output/` (default `output/thesis.pdf`).
- Minimum supported Typst: **0.12.0** (enforced by `doctor`/`setup`).

See [Configuration design](configuration-design.md) and
[Formatting rules](../reference/formatting-rules.md).
