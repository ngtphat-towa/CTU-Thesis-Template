# Typst integration

- Students edit `thesis.toml`; Typst reads it with `toml("../thesis.toml")`
  from `template/config.typ` (verified on Typst 0.12.0: subdir loads,
  Vietnamese UTF-8, escaped quotes, unit conversion `x * 1cm`) [7].
- `config.typ` synthesizes the legacy `info.en`/`info.vi` + `settings`
  contract with per-locale fallbacks for the enumerated localized fields,
  so existing template files keep working unchanged. Core identity fields
  (student name/ID, advisor, thesis title) remain hard requirements. Go
  `check` warns only on four primary-locale conditions (empty
  degree/major, short title over 50 chars, keyword count outside 3-5);
  non-primary gaps fall back silently instead of warning.
- The CLI never renders Typst source from Go strings. `build` validates
  the configuration first, then runs Typst as a subprocess in the project
  directory. `preview` instead runs `typst watch` behind a PID lockfile
  (single instance, no config gate). Both write to `output/thesis.pdf` by
  default, overridable with `--output` (absolute paths allowed).
- Minimum supported Typst: **0.12.0**, enforced by `doctor`/`setup`.
  `build`, `preview`, and the `check` compile step only test that Typst
  is present; an older Typst on PATH is attempted and fails at compile time.

!!! note
    The version gate lives in diagnostics (`doctor`/`setup`), not in the
    build path. If a build fails with a Typst version error, run
    `ctu-thesis doctor` first. See also the [Bibliography](../reference/references.en.md).

See [Configuration design](configuration-design.md) and
[Formatting rules](../reference/formatting-rules.md).
