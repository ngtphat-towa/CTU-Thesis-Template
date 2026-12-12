# Tables

## tables

What: a table presents rows and columns of data, with a caption above it.
When: for comparing numbers, features, or survey results.
How: write `#figure(table(columns: 2, [Item], [Value], [Coffee], [10]), caption: [Results])`.
Mistake: forgetting a comma or a closing bracket, or putting too few cells in a row.
Fix: count the cells in every row against the column count, then run `ctu-thesis check` again.
