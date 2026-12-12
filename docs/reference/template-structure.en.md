# Template structure

One canonical tree is embedded in the binary
(`internal/assets/templates/default/`). Generated projects copy it verbatim:

```
my-thesis/
├── thesis.toml          # YOUR metadata (ctu-thesis configure)
├── main.typ             # entry point — wiring, counters, bibliography
├── template/
│   ├── ctu-styles.typ   # page/text/heading/figure/table rules (maintainer-owned)
│   ├── i18n.typ         # en/vi dictionary + term()
│   └── config.typ       # toml() loader + locale synthesis (maintainer-owned)
├── frontmatter/         # covers, evaluation, acknowledgements,
│                        # abstracts (EN+VI), commitment, TOC/LOF/LOT, abbreviations
├── chapters/            # YOUR content (sample text to replace)
├── backmatter/          # bibliography.bib (IEEE/APA), appendices.typ
└── images/              # your figures (+ logo/CTU_logo.png)
```

Ownership rule: `template/` and `main.typ` wiring are maintainer-owned;
`thesis.toml`, `chapters/`, front-matter bodies, `bibliography.bib`, and
`images/` are student-owned. See [Template design](../explanation/template-design.md).
