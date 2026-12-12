# Formatting: content

[Back to formatting rules overview](formatting-rules.en.md)

## 4. Front Matter

### 4.1 Cover Page (Outer)

**Required Elements** (in order, centered):

1. **University Header** (13pt, bold, uppercase):
   ```
   MINISTRY OF EDUCATION AND TRAINING
   CAN THO UNIVERSITY
   COLLEGE OF INFORMATION AND COMMUNICATION TECHNOLOGY
   DEPARTMENT OF SOFTWARE ENGINEERING
   ```

2. **University Logo** (3.5cm wide, centered)

3. **Thesis Type** (14pt, bold, uppercase):
   ```
   GRADUATION THESIS
   BACHELOR OF ENGINEERING IN
   INFORMATION TECHNOLOGY
   (High-Quality Program)
   ```

4. **Thesis Title** (18pt, bold, uppercase, max 2-3 lines)

5. **Student Information** (13pt, two-column layout):
   ```
   Student:          [Full Name]
   Student ID:       [B1234567]
   Class:            [Class Name]
   Advisor:          [Dr./Assoc. Prof. Name]
   ```

6. **Location and Date** (13pt):
   ```
   Can Tho, Month/Year
   ```

**Border**: 2pt blue border (#003399 - CTU Blue) with 1.5cm inset

### 4.2 Inner Cover Page

Same as outer cover but with:
- 3pt border
- 1cm inset
- Same logo size (3.5cm wide); title is 16pt instead of 18pt

### 4.3 Evaluation Page

**Title**: "EVALUATION OF ADVISOR" (centered, bold, uppercase)

**Content**:
- 20 blank lines for handwritten comments
- Signature section:
  ```
  Advisor: _______________
  
  [Signature space]
  
  Dr./Assoc. Prof. [Name]
  ```

### 4.4 Acknowledgements

**Title**: "ACKNOWLEDGEMENTS" (centered, bold, uppercase)

**Content** (1-2 pages):
- Thank advisor
- Thank university/department
- Thank family and friends
- Personal signature and date

**Format**:
- First-line indent: 1cm
- Justified text
- Signature: right-aligned

### 4.5 Abstract

**Title**: "ABSTRACT" (centered, bold, uppercase)

**Requirements**:
- **Length**: 200-350 words (warning-level check on the primary abstract only; fails validation only under `--strict`. The second-language abstract in `frontmatter/abstract-alt.typ` is not checked)
- **Structure**:
  1. Background and motivation (2-3 sentences)
  2. Objectives and methodology (3-4 sentences)
  3. Main results and findings (3-4 sentences)
  4. Conclusions and implications (2-3 sentences)

**Keywords**:
- **Count**: 3-5 keywords
- **Format**: `Keywords: keyword1, keyword2, keyword3`
- **Position**: After abstract, separated by 1cm space

A second-language abstract follows in `frontmatter/abstract-alt.typ` (same
200-350 word target, content you write in the other language), and the
commitment (cam đoan) page in `frontmatter/commitment.typ` closes the front
matter before the table of contents. See the structure tree in
[Formatting rules](formatting-rules.en.md).

### 4.6 List of Abbreviations

**Title**: "LIST OF ABBREVIATIONS" (centered, bold, uppercase)

**Format**: Two-column table

| Abbreviation | Description |
|--------------|-------------|
| API | Application Programming Interface |
| CTU | Can Tho University |
| HTTP | Hypertext Transfer Protocol |

**Order**: As listed in `thesis.toml` (the template does not sort; sort manually if you want alphabetical order)

---

## 5. Main Content

### 5.1 Part 1: Introduction

**Required Sections**:

1. **Context and Problem Statement** (2-3 pages)
   - Research background
   - Problem identification
   - Motivation for research

2. **Related Work** (3-4 pages)
   - Literature review
   - Existing solutions
   - Research gap identification

3. **Objectives and Scope** (1-2 pages)
   - Research objectives (numbered list)
   - Scope definition (in-scope/out-of-scope)
   - Expected outcomes

4. **Research Content** (2-3 pages)
   - Research methodology
   - Technical approach
   - Development phases

5. **Thesis Outline** (1 page)
   - Structure overview
   - Chapter summaries

### 5.2 Part 2: Thesis Content

**Structure**: 3 chapters minimum

**Typical Organization**:

**Chapter 1: Background and Related Work** (10-15 pages)
- Theoretical foundations
- Technology overview
- Related research
- Comparative analysis

**Chapter 2: Design and Implementation** (15-25 pages)
- System architecture
- Database design
- Algorithm design
- Implementation details
- User interface design

**Chapter 3: Testing and Evaluation** (8-12 pages)
- Testing methodology
- Test cases and results
- Performance evaluation
- Usability testing
- Results analysis

### 5.3 Part 3: Conclusion and Future Work

**I. Conclusion** (3-5 pages)
- Summary of achievements
- Research contributions
- Limitations
- Lessons learned

**II. Future Work** (2-3 pages)
- Potential improvements
- Future research directions
- Recommendations

---

## 6. Back Matter

### 6.1 References

**Style**: IEEE by default, APA selectable via `format.citation_style` (the training unit chooses)

**Format**:
```
[1] A. Author, "Article title," Journal Name, vol. X, no. Y, pp. 1-10, Year.
[2] B. Author, Book Title, Edition. City: Publisher, Year.
[3] C. Author, "Conference paper," in Proc. Conference Name, Year, pp. 1-5.
```

**Requirements** (external guidance, not enforced by the template or `check`):
- Minimum 15 references
- At least 5 from recent years (last 5 years)
- Mix of journals, books, and conferences
- Properly cited in text using [1], [2], etc.

**Sorting**: Order of appearance in text for IEEE; alphabetical for APA in most unit guides

### 6.2 Appendices

**Numbering**: Appendix headings use the `A.1` pattern (page numbering is off in appendices). The shipped sample keeps the English heading `APPENDICES` in both languages; rename it in `backmatter/appendices.typ` if your advisor expects the other language.

**Common Content**:
- Survey questionnaires
- Interview transcripts
- Source code samples
- Additional data tables
- User manuals
- System documentation

**Format**:
```
APPENDICES

APPENDIX A: SURVEY QUESTIONNAIRE
[Content]

APPENDIX B: SOURCE CODE SAMPLES
[Content]
```

---

