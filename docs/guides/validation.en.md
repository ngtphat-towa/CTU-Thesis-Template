# Validation

## validation

What: `ctu-thesis check` inspects your project and reports findings as PASS, WARN, FAIL, or INFO lines, with suggestions where applicable. Seven validator groups run: structure (including `#include` targets), config, content, references, resources, formatting, and compilation.
When: after configuring, after adding references or images, and always before building.
How: run `ctu-thesis check` (add `--strict` to treat warnings as errors, `--dir <path>` outside the project root, or `--no-compile` to skip the compile step). Without Typst on PATH the compile step reports INFO (not run) instead of failing.
Mistake: ignoring WARN lines because the PDF still builds.
Fix: follow each line's suggestion, fix the cause, and run `ctu-thesis check` again until it passes.

!!! warning
    Automated checks cannot guarantee university acceptance. Always verify the final format with your advisor; see the [Bibliography](../reference/references.en.md) for the sources behind the rules.
