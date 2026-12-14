---
description: "CTU Thesis CLI creates, configures, validates, previews and builds Can Tho University graduation theses with Typst, with full EN/VI documentation."
---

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

## Preview

![Vietnamese cover](https://phatngth-dev.github.io/CTU-Thesis-Template/assets/previews/cover-vi.png){ width="49%" }
![English cover](https://phatngth-dev.github.io/CTU-Thesis-Template/assets/previews/cover-en.png){ width="49%" }

Real snapshots from a compiled sample project. See the
[preview page](previews.en.md) and download the
[sample PDF](https://phatngth-dev.github.io/CTU-Thesis-Template/assets/sample-thesis-en.pdf).

## Documentation

Start with [Installation](getting-started/installation.md), then
[Quick start](getting-started/quick-start.md). Command details live in the
[CLI reference](reference/cli-commands.md).

> Formatting presets follow the dominant pattern in CTU primary sources, but departments and advisors
> vary. Always verify the final format with your advisor, automated checks
> never guarantee university acceptance. See
> [CTU standard research](explanation/ctu-standard-research.md).

<script type="application/ld+json">
{
  "@context": "https://schema.org",
  "@type": "SoftwareApplication",
  "name": "CTU Thesis CLI",
  "alternateName": "Can Tho University Typst Thesis Template",
  "applicationCategory": "EducationalApplication",
  "operatingSystem": "Windows, Linux, macOS",
  "url": "https://phatngth-dev.github.io/CTU-Thesis-Template/en/",
  "description": "Create, configure, validate, preview and build Can Tho University graduation theses with Typst.",
  "inLanguage": ["en", "vi"],
  "license": "https://opensource.org/licenses/MIT",
  "offers": {"@type": "Offer", "price": "0", "priceCurrency": "USD"}
}
</script>
