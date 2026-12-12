# CTU Thesis Template

**CTU Thesis CLI** creates and manages your whole Can Tho University graduation
thesis with Typst doing the typesetting underneath.

```bash
ctu-thesis setup                 # one-time: check/install Typst
ctu-thesis new my-thesis         # create a project
cd my-thesis
ctu-thesis configure             # your details in thesis.toml
ctu-thesis check                 # validate everything
ctu-thesis preview               # write with live preview
ctu-thesis build                 # final PDF -> output/thesis.pdf
```

## Capabilities

- One canonical embedded template (Typst), no duplicated generators
- `thesis.toml` configuration with an interactive wizard, you need never hand-edit template configuration (chapters remain yours to write in Typst)
- Validation of structure, configuration, citations, images, and compilation (when Typst is present)
- Live preview and one-command PDF builds on Windows, Linux, and macOS
- Self-update with checksum verification (`ctu-thesis update` confirms first; `--check` only reports, `--version` downgrades)
- Also: `doctor`, `locale`, `guide`, `template status`, `version` (see the [CLI reference](reference/cli-commands.md))
- Bilingual (English/Vietnamese) writing and guidance

## Documentation

Start with [Installation](getting-started/installation.md), then
[Quick start](getting-started/quick-start.md). Command details live in the
[CLI reference](reference/cli-commands.md).

> Formatting presets follow the dominant pattern in CTU primary sources, but departments and advisors
> vary. Always verify the final format with your advisor, automated checks
> never guarantee university acceptance. See
> [CTU standard research](explanation/ctu-standard-research.md).
