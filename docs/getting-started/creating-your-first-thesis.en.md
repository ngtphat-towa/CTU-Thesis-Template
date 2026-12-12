# Creating your first thesis

1. **Install** the CLI and run `ctu-thesis setup` (see
   [Installation](installation.md) and [Environment setup](environment-setup.md)).
2. **Create** the project: `ctu-thesis new my-thesis` (wizard) or with flags.
3. **Configure** metadata: `ctu-thesis configure` writes `thesis.toml`,
   the only file you need for name, student ID, class, title, language,
   academic year, and advisor.
4. **Verify skeleton:** on a fresh skeleton `ctu-thesis check` should pass
   except an abstract-placeholder warning (other warnings appear if you
   clear required-ish fields such as the advisor or primary-locale degree).
5. **Write** in `chapters/` (replace the sample text), add figures to
   `images/`, references to `backmatter/bibliography.bib`.
6. **Preview + build:** `ctu-thesis preview` while writing,
   `ctu-thesis build` for the final PDF in `output/`.

Full walkthrough: [Your first thesis](../tutorials/first-thesis.md).
