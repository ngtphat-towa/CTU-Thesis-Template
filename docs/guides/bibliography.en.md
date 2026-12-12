# Bibliography

## bibliography

What: `backmatter/bibliography.bib` lists every source your thesis cites, one entry per source.
When: before citing a source for the first time.
How: add complete entries such as `@article{smith2020, author = {Smith, Anna and Jones, Bo}, title = {A Study}, journal = {Journal Name}, year = {2020}, volume = {10}, pages = {1--15}}`, then cite `@smith2020` (see the sample entries in the shipped bibliography for the fields each entry type carries, such as publisher/address for books).
Mistake: a misspelled key in the text versus the `.bib` entry, or a missing closing brace. Note that `ctu-thesis check` does not detect duplicated entries, so keep keys unique yourself.
Fix: make the key in the `.bib` entry match your `@key` exactly, then run `ctu-thesis check`.
