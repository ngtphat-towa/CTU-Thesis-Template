# Writing your first chapter

Chapters live in `chapters/`. The template ships a three-part structure
(introduction, main content, conclusion) with sample text you replace.

- Start from the files in `chapters/part1/` for the introduction. Keep the
  heading levels already there: Part 1 sections start at `==`, while Part 2
  chapters are `= CHAPTER n: ...` titles written by hand in the samples
  (edit those titles in place). Numbering (e.g. `1.1`, `2.1.1`) is automatic
  in the main matter.
- A new leaf file only renders once its container `#include`s it
  (`chapters/part1-introduction.typ` for Part 1; the Part 2 chapter
  containers one level deeper).
- Every figure/table needs a caption and a label (`<fig-…>`, `<tab-…>`),
  referenced in text as `@fig-…` or `@tab-…`. See [Figures](../guides/figures.md) and
  [Tables](../guides/tables.md).
- Cite sources with `@key` from `backmatter/bibliography.bib`.
  See [Citations](../guides/citations.md).

Keep `ctu-thesis preview` running while you write.
