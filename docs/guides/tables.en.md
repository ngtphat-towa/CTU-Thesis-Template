# Tables

## tables

What: a table presents rows and columns of data, with a caption above it.
When: for comparing numbers, features, or survey results.
How: write `#figure(table(columns: 2, [*Item*], [*Value*], [Coffee], [10]), caption: [Results]) <tab-my-table>` and reference it in text as `@tab-my-table` (bold header cells follow the sample tables' convention).
Mistake: forgetting a comma or a closing bracket, or a total cell count that is not a multiple of `columns` (Typst tables are a flat cell stream with no row syntax, only the final row may be short).
Fix: recount the total cells against the column count, then run `ctu-thesis check` again.
