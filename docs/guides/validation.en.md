# Validation

## validation

What: `ctu-thesis check` inspects your project and reports problems as PASS, WARN, or FAIL lines with a fix hint for each.
When: after configuring, after adding references or images, and always before building.
How: run `ctu-thesis check` (add `--strict` to treat warnings as errors).
Mistake: ignoring WARN lines because the PDF still builds.
Fix: follow each line's suggestion, fix the cause, and run `ctu-thesis check` again until it passes.
