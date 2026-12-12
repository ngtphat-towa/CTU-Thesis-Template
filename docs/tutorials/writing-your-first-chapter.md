# Writing your first chapter

Chapters live in `chapters/`. The template ships a three-part structure
(introduction, main content, conclusion) with sample text you replace.

- Start from the files in `chapters/part1/` for the introduction.
- Use `=` for chapter headings, `==`/`===`/`====` below them — numbering
  (e.g. `1.1`, `2.1.1`) is automatic.
- Every figure/table needs a caption and a label (`<fig-…>`, `<tab-…>`),
  referenced in text as `@fig-…`. See [Figures](../guides/figures.md) and
  [Tables](../guides/tables.md).
- Cite sources with `@key` from `backmatter/bibliography.bib`.
  See [Citations](../guides/citations.md).

Keep `ctu-thesis preview` running while you write.
