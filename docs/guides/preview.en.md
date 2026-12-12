# Preview

`ctu-thesis preview` recompiles on every save. See also [Validation](validation.en.md).

## preview

What: `ctu-thesis preview` runs Typst in watch mode, recompiling the PDF on every save.
When: while writing, so you see layout, numbering, and caption changes immediately.
How: run `ctu-thesis preview` in the project root (optional `--dir <path>` and `--output <path>`), edit files, and press Ctrl-C to stop. Only one preview runs per project (guarded by `.ctu-thesis/preview.lock`); stale locks are replaced automatically except on Windows, where a leftover lock must be deleted by hand.
Mistake: starting a second preview instead of looking at the running one, or assuming preview validates your configuration (it does not; that is `ctu-thesis check`).
Fix: stop the extra instance, and run `ctu-thesis check` before building the final PDF.
