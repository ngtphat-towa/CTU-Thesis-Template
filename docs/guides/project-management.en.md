# Project management

How a CTU thesis project is organized and where everything lives.

## start

What: the first steps after creating a thesis project. Your name, title, and language live in `thesis.toml`, not in the template files.
When: right after `ctu-thesis new`, before writing any chapter.
How: run `ctu-thesis configure` to fill in your details, then `ctu-thesis preview` to see the document while you write.
Mistake: editing files under `template/` — those are shared style files, not your content.
Fix: undo such edits and put every personal detail through `ctu-thesis configure` instead.

## project-structure

What: the folders in your project: `chapters/` (your writing), `frontmatter/` (cover and abstract pages), `backmatter/` (the bibliography), `images/` (pictures), and `template/` (shared styles).
When: whenever you cannot find where a piece of content belongs.
How: write chapter text under `chapters/`, figures under `images/`, and references in `backmatter/bibliography.bib`.
Mistake: creating your own new folders or moving files — the template expects the existing layout.
Fix: put each item back in the folder listed above and keep the given file names.
