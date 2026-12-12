# PDF export and submission

Build the final PDF and prepare submission copies.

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
