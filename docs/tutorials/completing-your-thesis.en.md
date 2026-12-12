# Completing your thesis

1. Replace the abstract placeholder (200–350 words) in
   `frontmatter/abstract.typ`, and the acknowledgement text.
2. Ensure every citation key exists in `backmatter/bibliography.bib`
   (`ctu-thesis check` flags missing keys as errors).
3. Run `ctu-thesis check --strict` — warnings fail in strict mode.
4. Run `ctu-thesis build` → `output/thesis.pdf`.
5. Verify the final format with your advisor — departments vary, and
   automated checks never guarantee acceptance.

See [PDF export and submission](../guides/pdf-export.md).
