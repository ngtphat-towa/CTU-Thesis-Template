## start
What: the first steps after creating a thesis project. Your name, title, and language live in `thesis.toml`, not in the template files.
When: right after `ctu-thesis new`, before writing any chapter.
How: run `ctu-thesis configure` to fill in your details, then `ctu-thesis preview` to see the document while you write.
Mistake: editing files under `template/`, those are shared style files, not your content.
Fix: undo such edits and put every personal detail through `ctu-thesis configure` instead.

## project-structure
What: a generated project contains `thesis.toml` and `main.typ` at the root, plus `chapters/` (your writing), `frontmatter/` (cover and abstract pages), `backmatter/` (the bibliography), `images/` (pictures), `output/` (built PDFs), and `template/` (shared styles).
When: whenever you cannot find where a piece of content belongs.
How: write chapter text under `chapters/`, figures under `images/`, and references in `backmatter/bibliography.bib`.
Mistake: renaming or moving provided files that includes depend on, so references break.
Fix: keep provided file names and locations; adding your own image subfolders or chapter files is fine as long as new chapter files are `#include`d from their container (see `chapters`).

## configuration
What: `thesis.toml` at the project root holds your student name and ID, class, advisor, thesis title, academic year, university and faculty, language (`en` or `vi`), and format selections.
When: at the start, and again whenever any of those details change.
How: run `ctu-thesis configure` and answer the questions (the wizard covers identity, title, language, year, and advisor; preset and font choices are set with `configure` flags such as `--ruleset`, `--citation-style`, `--font-size`, `--leading-cm`, or directly in TOML); you may also edit `thesis.toml` by hand in a text editor.
Mistake: editing a student's name inside `template/` or chapter files, your next build will use `thesis.toml` instead.
Fix: change the value with `ctu-thesis configure`, save, then run `ctu-thesis check`.

Formatting preferences: `thesis.toml` `[format]` also accepts `font_size_pt` (9-16, default 13) and `leading_cm` (0-0.6, default 0.25) for body size and line spacing. Set them with `ctu-thesis configure --font-size 14 --leading-cm 0.3` or edit TOML directly. Note the `0` sentinel: the CLI treats `0` as unset (so `0` itself cannot be set via flags), and in TOML omit the key for the default instead of writing `0`, which Typst would read literally. Out-of-range values are blocked at three gates: `configure` refuses to save, `build` refuses to compile, and `check` reports them. Preset definitions (`ruleset`, `citation_style`, `running_title`) are maintainer-owned; selecting among them is yours (`--ruleset`/`--citation-style` flags or TOML; `running_title` is TOML-only).

## chapters
What: each chapter is a `.typ` file under `chapters/`; the `part*.typ` files only collect chapter files together.
When: when you write or replace the body text of the thesis.
How: open the chapter file for the part you are writing, delete the sample text, and write your own. Part files (`part1-introduction.typ` and friends) are containers that `#include` chapter files, and Part 2 containers include leaf files one level deeper; a new leaf file only appears in the PDF once its container includes it.
Mistake: leaving the sample e-commerce text in your submitted thesis.
Fix: search your chapters for the sample words and replace every leftover paragraph with your own writing.

## headings
What: headings divide your text into chapters, sections, and subsections, and the template numbers them for you.
When: at the start of every chapter and section.
How: type `= Introduction` for a chapter and `== Background` for a section; numbering is automatic in the main matter, do not type the numbers yourself. Keep the heading levels already in the shipped files: Part 1 sections start at `==`, while Part 2 chapters are `= CHAPTER n: ...` titles written by hand in the sample (edit those titles in place, including their hand-written chapter words, instead of stripping numbers blindly).
Mistake: typing numbers by hand (such as `= 1. Introduction`), numbering then appears twice.
Fix: remove numbers you added yourself and keep only the `=` signs and the title; leave the sample chapters' existing title text and levels as they are unless you intend to restructure.

## paragraphs
What: a paragraph is a block of text separated from the next block by a blank line; the template handles indentation and spacing.
When: for all ordinary body text.
How: write one block of sentences, leave one empty line, then write the next block.
Mistake: pressing Space many times to indent, or adding extra blank lines to space text out.
Fix: delete manual spaces and extra lines; the formatting preset controls spacing for you.

## figures
What: a figure is an image with a caption, placed where your text discusses it.
When: for diagrams, screenshots, charts, and photos in your thesis.
How: copy the image into `images/`, then write `#figure(image("../../../images/my-chart.png", width: 80%), caption: [My chart]) <fig-my-chart>` from a leaf file such as `chapters/part2/chapter1/01-background-intro.typ` (image paths resolve relative to the file containing them, so adjust the `../` depth to your location), and reference it in text as `@fig-my-chart`.
Mistake: a wrong file path, which stops the build, or an image with no caption or label.
Fix: check the file name and relative depth match exactly, and give every figure a caption and a `<fig-...>` label.

## tables
What: a table presents rows and columns of data, with a caption above it.
When: for comparing numbers, features, or survey results.
How: write `#figure(table(columns: 2, [*Item*], [*Value*], [Coffee], [10]), caption: [Results]) <tab-my-table>` and reference it in text as `@tab-my-table` (bold header cells follow the sample tables' convention).
Mistake: forgetting a comma or a closing bracket, or a total cell count that is not a multiple of `columns` (Typst tables are a flat cell stream with no row syntax, only the final row may be short).
Fix: recount the total cells against the column count, then run `ctu-thesis check` again.

## equations
What: equations show formulas; short math inline sits inside a sentence, and long formulas stand on their own line.
When: whenever your text needs a mathematical formula.
How: inline: `the area is $x^2$`; display: `$ x^2 + y^2 = z^2 $` (spaces inside the dollars make it a standalone block).
Mistake: writing plain text like `x^2` outside dollar signs, which prints literally instead of as math.
Fix: wrap formulas in `$ ... $`, with spaces just inside the dollars for a display equation. Note: this template does not number equations automatically and has no equation labeling, so display equations cannot be referenced as `@eq-...` unless you number them yourself.

## citations
What: a citation like `@smith2020` points from your sentence to a source in the bibliography.
When: whenever you use someone else's idea, data, or wording.
How: add the source to `backmatter/bibliography.bib` (see `bibliography`), then cite it by its key, e.g. `prior work @smith2020 shows ...`.
Mistake: assuming IEEE is always required, the template defaults to IEEE, but your training unit chooses APA or IEEE.
Fix: ask your advisor or department which style applies, set it with `ctu-thesis configure --citation-style apa` (or `ieee`) or `[format] citation_style` in TOML (the wizard has no style field), and cite uniformly.

Vietnamese-language references: BibTeX handles UTF-8 titles with full diacritics out of the box, for example `@nguyen2024thuongmai` in the sample bibliography. Keep the entry's author names in the order printed by the source (Vietnamese sources put the family name first), write titles exactly as published, and set `[thesis] language = "vi"` if Vietnamese is your primary language so captions and headings switch with it. Citation keys must stay ASCII (`ctu-thesis check` only recognizes ASCII letters, digits, `_`, `-` and `:` after `@`, so a diacritic key would be truncated and misreported); this keeps Typst labels and checks unambiguous.

## bibliography
What: `backmatter/bibliography.bib` lists every source your thesis cites, one entry per source.
When: before citing a source for the first time.
How: add complete entries such as `@article{smith2020, author = {Smith, Anna and Jones, Bo}, title = {A Study}, journal = {Journal Name}, year = {2020}, volume = {10}, pages = {1--15}}`, then cite `@smith2020` (see the sample entries in the shipped bibliography for the fields each entry type carries, such as publisher/address for books).
Mistake: a misspelled key in the text versus the `.bib` entry, or a missing closing brace. Note that `ctu-thesis check` does not detect duplicated entries, so keep keys unique yourself.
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
What: `ctu-thesis check` inspects your project and reports findings as PASS, WARN, FAIL, or INFO lines, with suggestions where applicable. Seven validator groups run: structure (including `#include` targets), config, content, references, resources, formatting, and compilation.
When: after configuring, after adding references or images, and always before building.
How: run `ctu-thesis check` (add `--strict` to treat warnings as errors, `--dir <path>` outside the project root, or `--no-compile` to skip the compile step). Without Typst on PATH the compile step reports INFO (not run) instead of failing.
Mistake: ignoring WARN lines because the PDF still builds.
Fix: follow each line's suggestion, fix the cause, and run `ctu-thesis check` again until it passes.

## export
What: exporting means producing the final PDF file you hand in.
When: once `ctu-thesis check` passes and your advisor is satisfied with the content.
How: run `ctu-thesis build` (flags: `--dir`, `--output`); the finished document appears as `output/thesis.pdf`. Note that `build` only re-validates configuration and compiles; it does not enforce a passing full `ctu-thesis check`, so run `check` (ideally `--strict`) first.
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
How: run `ctu-thesis update --check` to see availability, then `ctu-thesis update` to install (it asks for confirmation on an interactive terminal; `--no-input` skips that, and `--check` never installs anything). Use `--version <released-version>` for a specific published release, or `--force` to reinstall the same version.
Mistake: expecting an update to change your thesis files, it only replaces the ctu-thesis binary, never your project files. Binaries older than v0.3.0 have no `update` command at all; upgrade those by rerunning the install command, which detects the installed version. Template upgrades are not yet available (`ctu-thesis template upgrade` refuses and changes nothing; use `template status` to see your version), and Typst itself is managed separately by `setup`/`doctor`.
Fix: if a download fails its checksum the update aborts and the current binary stays in place; re-run when the network is stable.

## localization
What: the project language lives in `thesis.toml` (`thesis.language`, "en" or "vi") and drives captions, headings, and front matter at build time.
When: when you switch between writing in English and Vietnamese, or hand a project to a collaborator working in the other language.
How: run `ctu-thesis locale` to see the current setting, `ctu-thesis locale set vi` (or `en`, add `--dir <path>` outside the project root) to change it atomically in thesis.toml, then rebuild with `ctu-thesis build`. Only template-generated strings (captions, front-matter labels) switch language; headings and chapter text you wrote stay as written.
Mistake: editing Typst files directly to change language, instead of the one setting in thesis.toml.
Fix: set the language with the locale command; empty localized fields fall back to the primary locale at render (a field empty in the primary locale stays empty), and `ctu-thesis check` reports primary-locale gaps (degree, major, short title length, keyword count).

## preview
What: `ctu-thesis preview` runs Typst in watch mode, recompiling the PDF on every save.
When: while writing, so you see layout, numbering, and caption changes immediately.
How: run `ctu-thesis preview` in the project root (optional `--dir <path>` and `--output <path>`), edit files, and press Ctrl-C to stop. Only one preview runs per project (guarded by `.ctu-thesis/preview.lock`); stale locks are replaced automatically except on Windows, where a leftover lock must be deleted by hand.
Mistake: starting a second preview instead of looking at the running one, or assuming preview validates your configuration (it does not; that is `ctu-thesis check`).
Fix: stop the extra instance, and run `ctu-thesis check` before building the final PDF.
