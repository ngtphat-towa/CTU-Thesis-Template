# Equations

## equations

What: equations show formulas; short math inline sits inside a sentence, and long formulas stand on their own line.
When: whenever your text needs a mathematical formula.
How: inline: `the area is $x^2$`; display: `$ x^2 + y^2 = z^2 $` (spaces inside the dollars make it a standalone block).
Mistake: writing plain text like `x^2` outside dollar signs, which prints literally instead of as math.
Fix: wrap formulas in `$ ... $`, with spaces just inside the dollars for a display equation. Note: this template does not number equations automatically and has no equation labeling, so display equations cannot be referenced as `@eq-...` unless you number them yourself.
