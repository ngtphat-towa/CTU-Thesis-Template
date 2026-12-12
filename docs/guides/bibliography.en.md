# Bibliography

## bibliography

What: `backmatter/bibliography.bib` lists every source your thesis cites, one entry per source.
When: before citing a source for the first time.
How: add entries like `@article{smith2020, author = {Smith, Anna}, title = {A Study}, year = {2020}}`, then cite `@smith2020`.
Mistake: a misspelled cite key, or an entry that is duplicated or missing a closing brace.
Fix: make the key in the `.bib` entry match your `@key` exactly, then run `ctu-thesis check`.
