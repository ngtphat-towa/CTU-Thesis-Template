# Reference problems

- **`references.citation.missing`**, a `@key` in your chapters has no entry
  in `backmatter/bibliography.bib`. Add the BibTeX entry (mind the exact
  key spelling) or fix the citation. Typst label references (`@fig-…`,
  `@tab-…`) are **not** bibliography citations and are not flagged.
- **`references.bibliography.unused`** (info), an entry is never cited;
  cite it or remove it.
- **Duplicates**, keep keys unique yourself: `ctu-thesis check` does not
  detect duplicate BibTeX keys, so a duplicated entry passes unnoticed.
- **Style**, IEEE is the default; APA is selectable in `thesis.toml`
  (`format.citation_style = "apa"`, lowercase exactly; the training unit
  chooses. See
  [Citations](../guides/citations.md) and [Bibliography](../guides/bibliography.md).
