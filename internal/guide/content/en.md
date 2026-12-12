## start
What: the first steps after creating a thesis project. Your name, title, and language live in `thesis.toml`, not in the template files.
When: right after `ctu-thesis new`, before writing any chapter.
How: run `ctu-thesis configure` to fill in your details, then `ctu-thesis preview` to see the document while you write.
Mistake: editing files under `template/`, those are shared style files, not your content.
Fix: undo such edits and put every personal detail through `ctu-thesis configure` instead.

## project-structure
What: the folders in your project: `chapters/` (your writing), `frontmatter/` (cover and abstract pages), `backmatter/` (the bibliography), `images/` (pictures), and `template/` (shared styles).
When: whenever you cannot find where a piece of content belongs.
How: write chapter text under `chapters/`, figures under `images/`, and references in `backmatter/bibliography.bib`.
Mistake: creating your own new folders or moving files, the template expects the existing layout.
Fix: put each item back in the folder listed above and keep the given file names.

## configuration
What: `thesis.toml` at the project root holds your name, student ID, advisor, thesis title, and language (`en` or `vi`).
When: at the start, and again whenever any of those details change.
How: run `ctu-thesis configure` and answer the questions; you may also edit `thesis.toml` by hand in a text editor.
Mistake: editing a student's name inside `template/` or chapter files, your next build will use `thesis.toml` instead.
Fix: change the value with `ctu-thesis configure`, save, then run `ctu-thesis check`.

Formatting preferences: `thesis.toml` `[format]` also accepts `font_size_pt` (9-16, default 13) and `leading_cm` (0-0.6, default 0.25) for body size and line spacing. Set them with `ctu-thesis configure --font-size 14 --leading-cm 0.3` or edit TOML directly; out-of-range values are rejected by `ctu-thesis check`. Presets (`ruleset`, `citation_style`, `running_title`) stay maintainer-owned selections, not measurements.

## chapters
What: each chapter is a `.typ` file under `chapters/`; the `part*.typ` files only collect chapter files together.
When: when you write or replace the body text of the thesis.
How: open the chapter file for the part you are writing, delete the sample text, and write your own.
Mistake: leaving the sample e-commerce text in your submitted thesis.
Fix: search your chapters for the sample words and replace every leftover paragraph with your own writing.

## headings
What: headings divide your text into chapters, sections, and subsections, and the template numbers them for you.
When: at the start of every chapter and section.
How: type `= Introduction` for a chapter and `== Background` for a section; do not type the numbers yourself.
Mistake: typing numbers by hand (such as `= 1. Introduction`), numbering then appears twice.
Fix: remove the numbers you typed and keep only the `=` signs and the title.

## paragraphs
What: a paragraph is a block of text separated from the next block by a blank line; the template handles indentation and spacing.
When: for all ordinary body text.
How: write one block of sentences, leave one empty line, then write the next block.
Mistake: pressing Space many times to indent, or adding extra blank lines to space text out.
Fix: delete manual spaces and extra lines; the formatting preset controls spacing for you.

## figures
What: a figure is an image with a caption, placed where your text discusses it.
When: for diagrams, screenshots, charts, and photos in your thesis.
How: copy the image into `images/`, then write `#figure(image("images/my-chart.png", width: 80%), caption: [My chart])`.
Mistake: a wrong file path, which stops the build, or an image with no caption.
Fix: check the file name and folder match exactly, and give every figure a caption.

## tables
What: a table presents rows and columns of data, with a caption above it.
When: for comparing numbers, features, or survey results.
How: write `#figure(table(columns: 2, [Item], [Value], [Coffee], [10]), caption: [Results])`.
Mistake: forgetting a comma or a closing bracket, or putting too few cells in a row.
Fix: count the cells in every row against the column count, then run `ctu-thesis check` again.

## equations
What: equations show formulas; short math inline sits inside a sentence, and long formulas stand on their own line.
When: whenever your text needs a mathematical formula.
How: inline: `the area is $x^2$`; display: `$ x^2 + y^2 = z^2 $` (spaces inside the dollars make it a standalone block).
Mistake: writing plain text like `x^2` outside dollar signs, which prints literally instead of as math.
Fix: wrap formulas in `$ ... $`, with spaces just inside the dollars for a display equation.

## citations
What: a citation like `@smith2020` points from your sentence to a source in the bibliography.
When: whenever you use someone else's idea, data, or wording.
How: add the source to `backmatter/bibliography.bib` (see `bibliography`), then cite it by its key, e.g. `prior work @smith2020 shows ...`.
Mistake: assuming IEEE is always required, the template defaults to IEEE, but your training unit chooses APA or IEEE.
Fix: ask your advisor or department which style applies, set it with `ctu-thesis configure`, and cite uniformly.

Vietnamese-language references: BibTeX handles UTF-8 titles with full diacritics out of the box, for example `@nguyen2024thuongmai` in the sample bibliography. Keep the entry's author names in the order printed by the source (Vietnamese sources put the family name first), write titles exactly as published, and set `language = "vi"` if Vietnamese is your primary language so captions and headings switch with it. Citation keys themselves stay ASCII (e.g. `nguyen2024thuongmai`), which keeps Typst labels and `ctu-thesis check` unambiguous.

## bibliography
What: `backmatter/bibliography.bib` lists every source your thesis cites, one entry per source.
When: before citing a source for the first time.
How: add entries like `@article{smith2020, author = {Smith, Anna}, title = {A Study}, year = {2020}}`, then cite `@smith2020`.
Mistake: a misspelled cite key, or an entry that is duplicated or missing a closing brace.
Fix: make the key in the `.bib` entry match your `@key` exactly, then run `ctu-thesis check`.

## appendices
What: appendices hold supporting material that is too detailed for the main chapters, such as questionnaires or large tables.
When: after the main chapters, when extra material would interrupt your argument.
How: write appendix content in the appendix files provided by the template; numbering switches to letters (A.1, A.2, ...) automatically.
Mistake: numbering appendix sections by hand, or hiding essential results only in an appendix.
Fix: remove hand-typed numbers and place your main results in the chapters themselves.

## formatting
What: the preset `ctu-primary` controls the look: margins L3/R2/T2/B2 cm, Times New Roman 13pt, spacing 1.2.
When: before you judge how the pages look; the preset applies to the whole document at once.
How: pick the preset through `ctu-thesis configure`; never edit measurements inside `template/`.
Mistake: changing margins or fonts in chapter files, or assuming one preset fits every department.
Fix: requirements vary by department and advisor, verify the final format with your advisor; passing `ctu-thesis check` never guarantees acceptance.

## validation
What: `ctu-thesis check` inspects your project and reports problems as PASS, WARN, or FAIL lines with a fix hint for each.
When: after configuring, after adding references or images, and always before building.
How: run `ctu-thesis check` (add `--strict` to treat warnings as errors).
Mistake: ignoring WARN lines because the PDF still builds.
Fix: follow each line's suggestion, fix the cause, and run `ctu-thesis check` again until it passes.

## export
What: exporting means producing the final PDF file you hand in.
When: once `ctu-thesis check` passes and your advisor is satisfied with the content.
How: run `ctu-thesis build`; the finished document appears as `output/thesis.pdf`.
Mistake: submitting an old PDF from an earlier build, or a file you renamed by hand.
Fix: rebuild with `ctu-thesis build` and open `output/thesis.pdf` to confirm it is the latest version.

## submission
What: submission is handing in the finished PDF in the way your department requires.
When: at the very end, after your advisor approves the final version.
How: run `ctu-thesis check`, then `ctu-thesis build`, and submit the resulting `output/thesis.pdf` as instructed.
Mistake: assuming the default preset matches your department, rules vary by department and advisor.
Fix: confirm the required format and file name with your advisor first; validation never guarantees acceptance.

## compilation-errors
What: a compilation error means Typst could not turn your files into a PDF, usually because of a syntax slip.
When: when `ctu-thesis build` or `ctu-thesis preview` stops with an error message.
How: run `ctu-thesis check`, read the first error and its file and line, fix that spot, and build again.
Mistake: reading only the last error, later errors are often knock-on effects of the first one.
Fix: correct the first reported location (often a missing comma, bracket, or quote), then rebuild.

## fonts
What: if Times New Roman is missing on your computer, Typst substitutes another font and only prints a warning, the PDF still builds.
When: when you see font warnings during `ctu-thesis build` or `ctu-thesis preview`.
How: install Times New Roman legally (for example with your operating system or a licensed office suite) and rebuild.
Mistake: downloading proprietary fonts from unofficial sites, do not do that.
Fix: install fonts through legal channels, run `ctu-thesis doctor` to check, or open the project in the Typst web app instead.

## missing-references
What: a missing reference is a citation whose key has no matching entry in `backmatter/bibliography.bib`, shown as a placeholder in the PDF.
When: after adding a citation such as `@smith2020` that is not yet in the bibliography.
How: run `ctu-thesis check`; it lists every cited key that has no entry.
Mistake: a typo, `@smiht2020` in the text versus `smith2020` in the `.bib` file.
Fix: add the missing entry to `backmatter/bibliography.bib` or correct the `@key`, then run `ctu-thesis check` again.

## updating
What: `ctu-thesis update` checks GitHub Releases and installs a newer binary over the current one, verifying SHA256SUMS before replacing anything.
When: when `ctu-thesis update --check` reports an update, or when you deliberately want a specific older version (downgrade).
How: run `ctu-thesis update --check` to see availability, then `ctu-thesis update` to install; add `--no-input` to skip confirmation, `--version 0.1.0` for a specific release, or `--force` to reinstall the same version.
Mistake: expecting an update to change your thesis files, it only replaces the ctu-thesis binary; project files are never touched by updates.
Fix: if a download fails its checksum the update aborts and the current binary stays in place; re-run when the network is stable.

## localization
What: the project language lives in `thesis.toml` (`thesis.language`, "en" or "vi") and drives captions, headings, and front matter at build time.
When: when you switch between writing in English and Vietnamese, or hand a project to a collaborator working in the other language.
How: run `ctu-thesis locale` to see the current setting, `ctu-thesis locale set vi` (or `en`) to change it atomically in thesis.toml, then rebuild with `ctu-thesis build`.
Mistake: editing Typst files directly to change language, instead of the one setting in thesis.toml.
Fix: set the language with the locale command; empty localized fields fall back to the other locale instead of breaking the compile, and `ctu-thesis check` reports gaps.
