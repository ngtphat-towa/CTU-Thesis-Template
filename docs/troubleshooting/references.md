# Reference problems

- **`references.citation.missing`** — a `@key` in your chapters has no entry
  in `backmatter/bibliography.bib`. Add the BibTeX entry (mind the exact
  key spelling) or fix the citation. Typst label references (`@fig-…`,
  `@tab-…`) are **not** bibliography citations and are not flagged.
- **`references.bibliography.unused`** (info) — an entry is never cited;
  cite it or remove it.
- **Duplicates/shadowing** — keep keys unique; Typst uses the first match
  semantics of your .bib ordering.
- **Style** — IEEE is the default; APA is selectable in `thesis.toml`
  (`format.citation_style`). The training unit chooses — see
  [Citations](../guides/citations.md) and [Bibliography](../guides/bibliography.md).
