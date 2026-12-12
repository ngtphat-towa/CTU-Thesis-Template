# Configuration

`thesis.toml` is the only file students edit for metadata. Prefer the wizard: `ctu-thesis configure`.

## configuration

What: `thesis.toml` at the project root holds your student name and ID, class, advisor, thesis title, academic year, university and faculty, language (`en` or `vi`), and format selections.
When: at the start, and again whenever any of those details change.
How: run `ctu-thesis configure` and answer the questions (the wizard covers identity, title, language, year, and advisor; preset and font choices are set with `configure` flags such as `--ruleset`, `--citation-style`, `--font-size`, `--leading-cm`, or directly in TOML); you may also edit `thesis.toml` by hand in a text editor.
Mistake: editing a student's name inside `template/` or chapter files, your next build will use `thesis.toml` instead.
Fix: change the value with `ctu-thesis configure`, save, then run `ctu-thesis check`.

Formatting preferences: `thesis.toml` `[format]` also accepts `font_size_pt` (9-16, default 13) and `leading_cm` (0-0.6, default 0.25) for body size and line spacing. Set them with `ctu-thesis configure --font-size 14 --leading-cm 0.3` or edit TOML directly. Note the `0` sentinel: the CLI treats `0` as unset (so `0` itself cannot be set via flags), and in TOML omit the key for the default instead of writing `0`, which Typst would read literally. Out-of-range values are blocked at three gates: `configure` refuses to save, `build` refuses to compile, and `check` reports them. Preset definitions (`ruleset`, `citation_style`, `running_title`) are maintainer-owned; selecting among them is yours (`--ruleset`/`--citation-style` flags or TOML; `running_title` is TOML-only).
