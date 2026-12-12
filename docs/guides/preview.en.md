# Preview

`ctu-thesis preview` starts `typst watch` for you: the PDF recompiles on
every save. Press Ctrl-C to stop.

- Only **one** preview may run per project (guarded by
  `.ctu-thesis/preview.lock`); a second start is refused with the running PID.
- Output defaults to `output/thesis.pdf` (`--output` to override).
- Missing Typst produces setup guidance instead of a raw error.

Pair it with `ctu-thesis check` before building the final PDF:
see [Validation](validation.md).
