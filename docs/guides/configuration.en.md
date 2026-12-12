# Configuration

`thesis.toml` is the only file students edit for metadata. Prefer the wizard: `ctu-thesis configure`.

## configuration

What: `thesis.toml` at the project root holds your name, student ID, advisor, thesis title, and language (`en` or `vi`).
When: at the start, and again whenever any of those details change.
How: run `ctu-thesis configure` and answer the questions; you may also edit `thesis.toml` by hand in a text editor.
Mistake: editing a student's name inside `template/` or chapter files, your next build will use `thesis.toml` instead.
Fix: change the value with `ctu-thesis configure`, save, then run `ctu-thesis check`.

Formatting preferences: `thesis.toml` `[format]` also accepts `font_size_pt` (9-16, default 13) and `leading_cm` (0-0.6, default 0.25) for body size and line spacing. Set them with `ctu-thesis configure --font-size 14 --leading-cm 0.3` or edit TOML directly; out-of-range values are rejected by `ctu-thesis check`. Presets (`ruleset`, `citation_style`, `running_title`) stay maintainer-owned selections, not measurements.
