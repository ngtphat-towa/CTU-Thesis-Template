# Formatting rules (template preset)

**How the CTU Thesis template formats your thesis**  
**College of Information and Communication Technology**

---

!!! warning "Disclaimer & Community Contributions"

    This page summarizes the template's `ctu-primary` preset and the dominant
    pattern in CTU primary sources [1], [3], [4] (see
    [CTU standard research](../explanation/ctu-standard-research.en.md)); it is
    not a university mandate. Errors may occur.

    1. **Always verify** the latest requirements with your **Advisor** and
       **Department**, as specific rules may change.
    2. If you find any discrepancies or errors, please **[open an issue](https://github.com/ngtphat-towa/CTU-Thesis-Template/issues/new?template=bug_report.md)**
       or submit a **Pull Request**. Your contributions help the entire CTU
       student community!

    Full sources: [Bibliography](references.en.md).

---

## 1. General Requirements

### 1.1 Document Type
- **Thesis Type**: Graduation Thesis (Luận văn tốt nghiệp)
- **Degree**: Bachelor of Engineering in Information Technology
- **Language**: English or Vietnamese (specify primary language)

### 1.2 Page Setup

| Element | Specification |
|---------|--------------|
| **Paper Size** | A4 (210mm × 297mm) |
| **Orientation** | Portrait |
| **Margins** | Left: 3.0 cm<br>Right: 2.0 cm<br>Top: 2.0 cm<br>Bottom: 2.0 cm |
| **Binding Edge** | Left side (3cm margin for binding) |

The `ctu-legacy` preset uses left 4cm and 2.5cm elsewhere. Select with `format.ruleset` in `thesis.toml`; confirm with your advisor.

### 1.3 Typography

| Element | Specification |
|---------|--------------|
| **Font Family** | Times New Roman |
| **Font Size** | 13 pt (main text, preset default; `format.font_size_pt` 9-16) |
| **Line Spacing** | 1.2 equivalent (main text, via `format.leading_cm`, default 0.25cm)<br>Single spacing in figure/table captions and code blocks (0.15cm leading) |
| **Paragraph** | First-line indent: 1.0 cm<br>Justified alignment |
| **Language** | English or Vietnamese |

---

## 2. Document Structure

### 2.1 Complete Thesis Structure

```
GRADUATION THESIS
├── FRONT MATTER (Roman numerals: i, ii, iii...)
│   ├── Cover Page (outer)
│   ├── Inner Cover Page
│   ├── Evaluation Page (for advisor comments)
│   ├── Acknowledgements
│   ├── Abstract (200-350 words, primary language)
│   ├── Abstract (200-350 words, second language)
│   ├── Commitment page
│   ├── Table of Contents
│   ├── List of Figures
│   ├── List of Tables
│   └── List of Abbreviations
│
├── MAIN CONTENT (Arabic numerals: 1, 2, 3...)
│   ├── PART 1: INTRODUCTION
│   │   ├── 1. Context and Problem Statement
│   │   ├── 2. Related Work
│   │   ├── 3. Objectives and Scope
│   │   ├── 4. Research Content
│   │   └── 5. Thesis Outline
│   │
│   ├── PART 2: THESIS CONTENT
│   │   ├── CHAPTER 1: Background and Related Work
│   │   ├── CHAPTER 2: Design and Implementation
│   │   └── CHAPTER 3: Testing and Evaluation
│   │
│   └── PART 3: CONCLUSION AND FUTURE WORK
│       ├── I. Conclusion
│       └── II. Future Work
│
└── BACK MATTER
    ├── References (IEEE default, APA selectable)
    └── Appendices (optional)
```

### 2.2 Minimum Page Requirements

Guidance only: the template and `ctu-thesis check` do not enforce page counts.

| Section | Minimum Pages |
|---------|--------------|
| Introduction (Part 1) | 8-12 pages |
| Main Content (Part 2) | 30-50 pages |
| Conclusion (Part 3) | 5-8 pages |
| **Total Main Content** | **50-80 pages** |

---

## 3. Formatting Standards

### 3.1 Headings

#### Part Headings
- **Format**: Centered, bold, uppercase, 14pt (level-1 heading style)
- **Spacing**: Part headings add 2cm before via `part-heading` in `main.typ`; the level-1 rule itself adds 12pt after
- **Numbering**: None (visual separator only; automatic number suppressed)
- **Example**: `PART 1: INTRODUCTION`

#### Chapter Headings (Level 1)
- **Format**: Centered, bold, uppercase, 14pt
- **Spacing**: 12pt after (no extra space before; page break handling in `main.typ`)
- **Numbering**: Automatic prefix from heading counter (`1.1.1.1` pattern); the sample chapters also write `CHAPTER 1:` etc. literally into the heading text, so edit those titles in place rather than adding a number yourself
- **Example**: `CHAPTER 1: BACKGROUND AND RELATED WORK`

#### Section Headings (Level 2)
- **Format**: Left-aligned, bold, uppercase, 13pt
- **Spacing**: 0.6cm after
- **Numbering**: `1.1`, `1.2`, etc.
- **Example**: `1.1 RESEARCH MOTIVATION`

#### Subsection Headings (Level 3)
- **Format**: Left-aligned, bold, sentence case, 13pt
- **Spacing**: 0.3cm above and below
- **Numbering**: `1.1.1`, `1.1.2`, etc.
- **Example**: `1.1.1 Problem Statement`

#### Sub-subsection Headings (Level 4)
- **Format**: No dedicated level-4 rule in the template; inherits body text style with automatic numbering
- **Numbering**: `1.1.1.1`, `1.1.1.2`, etc. (from the `1.1.1.1` heading pattern)
- **Example**: `1.1.1.1 Technical Challenges`

### 3.2 Page Numbering

#### Front Matter
- **Style**: Lowercase Roman numerals (i, ii, iii, iv...)
- **Position**: Bottom center
- **Start**: Numbering style is set at the first front-matter page; cover pages suppress the displayed number, so the first visible Roman number may not be `i`
- **Exclude**: Cover pages (number hidden)

#### Main Content
- **Style**: Arabic numerals (1, 2, 3, 4...)
- **Position**: Bottom center
- **Start**: From Part 1 Introduction (page 1)
- **Header**: None by default. Opt in with `format.running_title = true` for a short-title header (italic, 9pt, max 50 chars recommended)

### 3.3 Headers and Footers

#### Header (opt-in, main content only)
```
Short Thesis Title (max 50 characters, italic, 9pt)
_______________________________________________ (0.5pt line)
```

#### Footer (numbered pages only; covers and appendices suppress it)
```
_______________________________________________ (0.5pt line)
                    Page Number
```

---

