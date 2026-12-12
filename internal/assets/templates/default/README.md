# CTU Graduation Thesis (Typst)

Created with the CTU Thesis CLI. You do **not** need to know Typst commands —
the CLI creates, checks, previews, and builds your thesis.

## Everyday commands

```bash
ctu-thesis configure   # edit your details in thesis.toml (wizard)
ctu-thesis check       # validate structure, config, references
ctu-thesis preview     # live-recompile while you write
ctu-thesis build       # final PDF at output/thesis.pdf
ctu-thesis guide       # student guide topics (also: guide figures, guide citations, ...)
ctu-thesis doctor      # diagnose Typst/fonts environment
```

## Editing your thesis

- **Your details** (name, title, advisor, language): run `ctu-thesis configure`,
  or edit `thesis.toml` directly. Never edit `template/` — that is the
  university formatting system maintained by the template authors.
- **Your writing**: chapters in `chapters/`, front matter in `frontmatter/`,
  references in `backmatter/bibliography.bib` (cite as `@key`).
- **Images**: put files in `images/` and reference them with relative paths.

## Requirements

- `ctu-thesis` binary (see https://github.com/ngtphat-towa/CTU-Thesis-Template)
- Typst ≥ 0.12.0 for local builds — run `ctu-thesis setup` to check/install,
  or use the Typst web app.

> Formatting presets follow CTU primary sources, but departments/advisors may
> vary. Always verify the final format with your advisor; passing
> `ctu-thesis check` does not guarantee university acceptance.
