---
description: "From an empty folder to a working thesis skeleton: your first CTU Thesis CLI commands."
---

# Quick start

From an empty folder to a working thesis skeleton in a few commands, then iterate with `check` and `preview` as you write:

```bash
ctu-thesis setup        # one-time environment check/install
ctu-thesis new my-thesis
cd my-thesis
ctu-thesis configure    # wizard: name, ID, class, title, language, academic year, advisor (already asked by interactive `new`; rerun only to edit)
ctu-thesis check        # structure/config/content/references/resources/formatting checks, plus compile when Typst is found
ctu-thesis preview      # live recompilation while writing
ctu-thesis build        # final PDF -> output/thesis.pdf
```

Non-interactive equivalent:

```bash
ctu-thesis new my-thesis --no-input --language en \
  --student-name "Nguyen Van A" --student-id B2026001 --title "My Thesis"
```

Omitted flags keep placeholder defaults (`Your Class`, `Dr. Advisor Name`, …),
which pass `check` today; run `ctu-thesis configure` afterwards to replace them.

Next: [Creating your first thesis](creating-your-first-thesis.md) and the
[tutorial](../tutorials/first-thesis.md).
