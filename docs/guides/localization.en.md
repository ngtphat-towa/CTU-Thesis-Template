# Localization: switching project language

## localization

What: the project language lives in `thesis.toml` (`thesis.language`, "en" or "vi") and drives captions, headings, and front matter at build time.
When: when you switch between writing in English and Vietnamese, or hand a project to a collaborator working in the other language.
How: run `ctu-thesis locale` to see the current setting, `ctu-thesis locale set vi` (or `en`) to change it atomically in thesis.toml, then rebuild with `ctu-thesis build`.
Mistake: editing Typst files directly to change language, instead of the one setting in thesis.toml.
Fix: set the language with the locale command; empty localized fields fall back to the other locale instead of breaking the compile, and `ctu-thesis check` reports gaps.
