# CTU Thesis Template

**CTU Thesis CLI** creates and manages your whole Can Tho University graduation
thesis powered by Typst.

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
- `thesis.toml` configuration with an interactive wizard, students never edit Typst config
- Validation of structure, configuration, citations, images, and compilation
- Live preview and one-command PDF builds on Windows, Linux, and macOS
- Self-update with checksum verification (`ctu-thesis update`, downgrade via `--version`)
- Bilingual (English/Vietnamese) writing and guidance

## Documentation

Start with [Installation](getting-started/installation.md), then
[Quick start](getting-started/quick-start.md). Command details live in the
[CLI reference](reference/cli-commands.md).

> Formatting presets follow CTU primary sources, but departments and advisors
> vary. Always verify the final format with your advisor, automated checks
> never guarantee university acceptance. See
> [CTU standard research](explanation/ctu-standard-research.md).
