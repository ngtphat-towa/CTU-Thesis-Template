# Completing your thesis

1. Replace both abstract placeholders (200–350 words each) in
   `frontmatter/abstract.typ` and `frontmatter/abstract-alt.typ` (the
   second-language abstract is not checked by `ctu-thesis check`, so it
   ships silently if forgotten), check the keywords in `thesis.toml`
   (`locales.*.keywords`, 3–5), and replace the acknowledgement body in
   `frontmatter/acknowledgements.typ` (its `[Date]`/`[Your Name]`
   placeholders included).
2. Ensure every citation key exists in `backmatter/bibliography.bib`
   (`ctu-thesis check` flags missing keys as errors).
3. Run `ctu-thesis check --strict`, warnings fail in strict mode.
4. Run `ctu-thesis build` → `output/thesis.pdf`.
5. Verify the final format with your advisor, departments vary, and
   automated checks never guarantee acceptance.

See [PDF export and submission](../guides/pdf-export.md).
