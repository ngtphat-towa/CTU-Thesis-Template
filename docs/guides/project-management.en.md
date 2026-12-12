# Project management

How a CTU thesis project is organized and where everything lives.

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
