# Formatting: citations and submission

[Back to formatting rules overview](formatting-rules.en.md)

## 7. Citations and References

### 7.1 In-Text Citations

**Citation style**: IEEE by default (numbered); APA is selectable via
`format.citation_style` in `thesis.toml`. The training unit chooses.

- Single reference: `According to Smith [1], the system...`
- Multiple references: `Several studies [1], [3], [5] have shown...`
- Sequential references: `Recent work [1]-[4] demonstrates...`

### 7.2 Reference List Format

**Journal Article**:
```
[1] J. Smith and M. Johnson, "Machine learning in e-commerce," 
    IEEE Trans. Software Eng., vol. 45, no. 3, pp. 123-135, Mar. 2023.
```

**Book**:
```
[2] D. Brown, Software Engineering Principles, 3rd ed. 
    New York, NY, USA: McGraw-Hill, 2024.
```

**Conference Paper**:
```
[3] A. Lee, "Microservices architecture," in Proc. Int. Conf. 
    Software Eng., May 2023, pp. 45-52.
```

**Website** (use sparingly):
```
[4] "React Documentation," Meta Platforms, 2024. [Online]. 
    Available: https://react.dev. [Accessed: Jan. 1, 2026].
```

---

## 8. Figures and Tables

### 8.1 Figure Requirements

**Numbering**: Per-chapter (Figure 1.1, 1.2, 2.1...). The figure counter resets at every level-1 heading and captions prefix the current heading-counter chapter component, so verify rendered numbers after structural changes

**Caption Format**:
```
Figure 1.1. System Architecture Diagram
```

**Placement**:
- Centered on page
- Caption below figure
- 0.3cm space between figure and caption
- 0.6cm space after the caption (no extra space before the figure beyond surrounding paragraph spacing)

**Quality**:
- Minimum 300 DPI for images
- Vector graphics preferred (SVG, PDF)
- Clear, readable text in diagrams
- Professional appearance

**Referencing**: `As shown in Figure 1.1, the system...`

### 8.2 Table Requirements

**Numbering**: Per-chapter (Table 1.1, 1.2, 2.1...), same counter mechanics as figures

**Caption Format**:
```
Table 2.1. Performance Comparison Results
```

**Placement**:
- Table body centered on page, caption above and left-aligned (full width)
- 0.3cm space between caption and table
- 0.6cm space before and after the table block

**Formatting** (author responsibility; the template only styles the caption wrapper):
- Simple borders (no heavy lines)
- Header row in bold
- Left-align text, right-align numbers
- Consistent column widths

**Referencing**: `Table 2.1 shows the performance metrics...`

### 8.3 Equations

**Numbering**: Not implemented by the template (no equation numbering rule in `ctu-styles.typ`, so equations cannot be auto-numbered or `@eq-...`-referenced). Number manually if your advisor requires it.

**Format**:
```
    E = mc²                                    (1.1)
```

**Placement**:
- Centered (manual layout)
- Equation number right-aligned in parentheses

---

## 9. Code and Technical Content

### 9.1 Code Listings

**Format**:
- **Font**: Courier New, 10pt
- **Background**: Light gray (#F5F5F5)
- **Border**: None (fill, inset, and radius only)
- **Padding**: 0.3cm all sides
- **Line Spacing**: Single (0.15cm leading)

**Syntax Highlighting**: Recommended but not required

**Example**:
```python
def calculate_total(items):
    """Calculate total price of items."""
    return sum(item.price for item in items)
```

**Caption**: Block code has no automatic number or caption in the template. If you need listing numbers, wrap the code in a figure with a caption yourself.

### 9.2 Algorithms

Content advice only: the template has no algorithm environment, so format
pseudocode yourself (indented raw block or a table).

**Format**: Pseudocode or structured text

**Example**:
```
Algorithm 1: Binary Search
Input: Sorted array A, target value x
Output: Index of x in A, or -1 if not found

1: left ← 0
2: right ← length(A) - 1
3: while left ≤ right do
4:     mid ← ⌊(left + right) / 2⌋
5:     if A[mid] = x then
6:         return mid
7:     else if A[mid] < x then
8:         left ← mid + 1
9:     else
10:        right ← mid - 1
11: end while
12: return -1
```

### 9.3 Technical Diagrams

**Types**:
- System architecture diagrams
- UML diagrams (class, sequence, use case)
- Entity-relationship diagrams (ERD)
- Flowcharts
- Network diagrams

**Tools**: Draw.io, Lucidchart, PlantUML, Microsoft Visio

**Requirements**:
- Clear labels
- Consistent notation
- Professional appearance
- High resolution

---

## 10. Submission Requirements

> External guidance only. The template builds a plain Typst PDF; it does not
> produce PDF/A, check file size or naming, or enforce binding requirements.
> Confirm submission details with your department.

### 10.1 Digital Submission

**Format**: PDF/A (archival format)

**File Naming**: `[StudentID]_[LastName]_Thesis_[Year].pdf`

**Example**: `B2026001_Doe_Thesis_2026.pdf`

**File Size**: Maximum 50 MB

### 10.2 Printed Submission

**Copies Required**:
- 3 bound copies (hard cover)
- 1 spiral-bound copy (for advisor)

**Binding**:
- Hard cover: Blue (#003399 - CTU Blue)
- Gold lettering on spine:
  ```
  [STUDENT NAME] | [YEAR] | CTU
  ```

### 10.3 Supplementary Materials

**CD/DVD** (if applicable):
- Source code
- Database files
- Demo videos
- User manuals

**Label Format**:
```
[Student Name] - [Student ID]
Graduation Thesis - [Year]
Can Tho University
```

### 10.4 Submission Checklist

Items are a mix of template-enforced checks (`check`: abstract placeholder/word count warning, keywords warning, citation existence) and external requirements (page count, binding, file size) that neither the template nor `check` enforces. Confirm the external items with your department.

- [ ] Cover page with correct information
- [ ] All front matter sections complete
- [ ] Page numbering correct (Roman → Arabic)
- [ ] All figures and tables numbered and captioned
- [ ] All references cited in text
- [ ] References in IEEE format
- [ ] Minimum page count met (50+ pages)
- [ ] Abstract within word limit (200-350 words)
- [ ] 3-5 keywords provided
- [ ] Acknowledgements included
- [ ] Advisor signature on evaluation page
- [ ] PDF file size under 50 MB
- [ ] Printed copies properly bound

---

## 11. Common Mistakes to Avoid

### 11.1 Formatting Errors

❌ **Wrong**: Using Arial or Calibri font  
✅ **Correct**: Times New Roman 13pt

❌ **Wrong**: Guessing margins without checking your preset/department rule  
✅ **Correct**: Use your ruleset preset (`ctu-primary`: left 3cm, others 2cm) and confirm with your advisor

❌ **Wrong**: Double spacing (2.0)  
✅ **Correct**: 1.2 line spacing for main text

❌ **Wrong**: No first-line indent  
✅ **Correct**: 1cm first-line indent for paragraphs

### 11.2 Content Errors

❌ **Wrong**: Abstract over 400 words  
✅ **Correct**: Abstract 200-350 words

❌ **Wrong**: Only 2 keywords  
✅ **Correct**: 3-5 keywords

❌ **Wrong**: Fewer than 15 references  
✅ **Correct**: Minimum 15 references, preferably 20+

❌ **Wrong**: All references from websites  
✅ **Correct**: Mix of journals, books, conferences

### 11.3 Citation Errors

❌ **Wrong**: APA or MLA citation style without checking your unit's choice  
✅ **Correct**: IEEE (template default) or APA, as set in `format.citation_style`

❌ **Wrong**: Unreferenced figures or tables  
✅ **Correct**: All figures/tables referenced in text

❌ **Wrong**: Missing figure captions  
✅ **Correct**: All figures have descriptive captions

---

## 12. Useful Resources

### 12.1 Official Documents

- CTU Thesis Guidelines (Vietnamese): [College of ICT, Can Tho University](https://cit.ctu.edu.vn/)
- IEEE Citation Guide: https://ieee-dataport.org/sites/default/files/analysis/27/IEEE%20Citation%20Guidelines.pdf

### 12.2 Recommended Tools

**Writing**:
- Microsoft Word (with CTU template)
- LaTeX (for technical theses)
- Typst (modern alternative)

**Reference Management**:
- Zotero (free, open-source)
- Mendeley (free)
- EndNote (paid)

**Diagrams**:
- Draw.io (free, online)
- Lucidchart (free tier available)
- PlantUML (free, text-based)

**Grammar Checking**:
- Grammarly
- LanguageTool
- Microsoft Editor

### 12.3 Contact Information

**Department Office**:
- College of Information and Communication Technology
- Can Tho University
- Campus II, 3/2 Street, Ninh Kieu District, Can Tho City

**Email**: see the [College of ICT site](https://cit.ctu.edu.vn/) for current faculty contacts

**Office Hours**: Monday-Friday, 7:30 AM - 4:30 PM

---

## 13. Timeline and Milestones

### Typical Thesis Timeline (6 months)

| Month | Milestone | Deliverable |
|-------|-----------|-------------|
| 1 | Topic selection and proposal | Proposal document (5-10 pages) |
| 2 | Literature review | Chapter 1 draft |
| 3-4 | Design and implementation | Chapters 2-3 draft |
| 5 | Testing and evaluation | Complete draft |
| 6 | Revision and submission | Final thesis |

### Defense Preparation

**Timeline**: 2-3 weeks before defense

**Requirements**:
- PowerPoint presentation (15-20 slides)
- Demo video (5-10 minutes)
- Handouts for committee (optional)

**Defense Duration**: 30-45 minutes
- Presentation: 15-20 minutes
- Q&A: 15-25 minutes

---

## Appendix: Quick Reference

### Page Setup Summary

```
Paper: A4
Margins: L:3cm, R:2cm, T:2cm, B:2cm
Font: Times New Roman, 13pt
Line Spacing: 1.2
Paragraph Indent: 1cm
```

### Heading Styles

```
Part:        14pt, Bold, Uppercase, Centered
Chapter:     14pt, Bold, Uppercase, Centered
Section:     13pt, Bold, Uppercase, Left
Subsection:  13pt, Bold, Sentence case, Left
```

### Numbering

```
Front Matter: i, ii, iii, iv...
Main Content: 1, 2, 3, 4...
Chapters:     CHAPTER 1, CHAPTER 2...
Sections:     1.1, 1.2, 2.1, 2.2...
Figures:      Figure 1.1, Figure 2.1...
Tables:       Table 1.1, Table 2.1...
```

---

**Template preset version**: see `ctu-thesis version`  
**Prepared by**: Phat Nguyen Th.

**Note**: These pages summarize the template's `ctu-primary` preset (with `ctu-legacy` retained) against the dominant pattern in CTU primary sources; see [CTU standard research](../explanation/ctu-standard-research.en.md). Always verify with your advisor/department.

---

## 14. Official References

These guidelines are based on the following official documents and resources from Can Tho University (CTU):

1.  **General Regulations (2024)**:
    *   *Document*: Quy định về hình thức trình bày báo cáo khoa học (Kèm theo Quyết định số 4125/QĐ-ĐHCT ngày 06/08/2024).
    *   *Scope*: University-wide standard for theses and dissertations.

2.  **College of ICT Guidelines**:
    *   *Source*: [College of ICT Website - Graduation Thesis](https://cict.ctu.edu.vn/)
    *   *Details*: Specific requirements for structure, source code submission, and evaluation criteria.

3.  **Library Resources**:
    *   *Source*: [CTU Learning Resource Center (LRC)](http://lrc.ctu.edu.vn/)
    *   *Usage*: Reference for binding styles, cover page colors, and archival formats.

4.  **Citation Standards**:
    *   *Standard*: IEEE Editorial Style.
    *   *Manual*: [IEEE Editorial Style Manual](https://journals.ieeeauthorcenter.ieee.org/your-role-in-article-production/ieee-editorial-style-manual/).
