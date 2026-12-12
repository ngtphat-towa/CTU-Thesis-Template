# Chapters, headings and paragraphs

Writing content with the template's chapter structure and heading levels.

## chapters

What: each chapter is a `.typ` file under `chapters/`; the `part*.typ` files only collect chapter files together.
When: when you write or replace the body text of the thesis.
How: open the chapter file for the part you are writing, delete the sample text, and write your own. Part files (`part1-introduction.typ` and friends) are containers that `#include` chapter files, and Part 2 containers include leaf files one level deeper; a new leaf file only appears in the PDF once its container includes it.
Mistake: leaving the sample e-commerce text in your submitted thesis.
Fix: search your chapters for the sample words and replace every leftover paragraph with your own writing.

## headings

What: headings divide your text into chapters, sections, and subsections, and the template numbers them for you.
When: at the start of every chapter and section.
How: type `= Introduction` for a chapter and `== Background` for a section; numbering is automatic in the main matter, do not type the numbers yourself. Keep the heading levels already in the shipped files: Part 1 sections start at `==`, while Part 2 chapters are `= CHAPTER n: ...` titles written by hand in the sample (edit those titles in place, including their hand-written chapter words, instead of stripping numbers blindly).
Mistake: typing numbers by hand (such as `= 1. Introduction`), numbering then appears twice.
Fix: remove numbers you added yourself and keep only the `=` signs and the title; leave the sample chapters' existing title text and levels as they are unless you intend to restructure.

## paragraphs

What: a paragraph is a block of text separated from the next block by a blank line; the template handles indentation and spacing.
When: for all ordinary body text.
How: write one block of sentences, leave one empty line, then write the next block.
Mistake: pressing Space many times to indent, or adding extra blank lines to space text out.
Fix: delete manual spaces and extra lines; the formatting preset controls spacing for you.
