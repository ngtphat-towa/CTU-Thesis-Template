---
description: "How to cite in a CTU thesis: BibTeX keys, IEEE/APA styles, and Vietnamese-language references."
---

# Citations

## citations

What: a citation like `@smith2020` points from your sentence to a source in the bibliography.
When: whenever you use someone else's idea, data, or wording.
How: add the source to `backmatter/bibliography.bib` (see `bibliography`), then cite it by its key, e.g. `prior work @smith2020 shows ...`.
Mistake: assuming IEEE is always required, the template defaults to IEEE, but your training unit chooses APA or IEEE.
Fix: ask your advisor or department which style applies, set it with `ctu-thesis configure --citation-style apa` (or `ieee`) or `[format] citation_style` in TOML (the wizard has no style field), and cite uniformly.

Vietnamese-language references: BibTeX handles UTF-8 titles with full diacritics out of the box, for example `@nguyen2024thuongmai` in the sample bibliography. Keep the entry's author names in the order printed by the source (Vietnamese sources put the family name first), write titles exactly as published, and set `[thesis] language = "vi"` if Vietnamese is your primary language so captions and headings switch with it. Citation keys must stay ASCII (`ctu-thesis check` only recognizes ASCII letters, digits, `_`, `-` and `:` after `@`, so a diacritic key would be truncated and misreported); this keeps Typst labels and checks unambiguous.
