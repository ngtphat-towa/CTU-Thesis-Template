# Template design

Ownership is split to protect academic rules from accidental edits:

| Area | Owner |
|---|---|
| `template/` (styles, i18n, config loader), `main.typ` wiring | Template maintainers |
| `thesis.toml`, `chapters/**`, the body texts inside `frontmatter/abstract*.typ` and `frontmatter/commitment.typ` (which you edit in place), `backmatter/bibliography.bib`, `images/**` | Student |

Preserved behaviors (do not "clean up" without recompiling and checking the
PDF outline):

- Hand-managed counters in `main.typ`: Roman front matter → Arabic main
  matter, `part-heading` mechanism, appendix `"A.1"` numbering.
- Front-matter order and page-break ownership.
- Per-chapter figure/table numbering via heading-scoped counter resets.

Formatting presets (`ctu-primary`, `ctu-legacy`) live in `config.typ`:
margins and ruleset are preset-selected only, while `font_size_pt` and
`leading_cm` are bounded student preferences (see
[Configuration schema](../reference/configuration-schema.md)). See
[CTU standard research](ctu-standard-research.md) for the evidence base,
including why the previously cited 4125/QĐ-ĐHCT could not be verified.
