# CTU Thesis-Format Standard, Latest-Version Research (December 2026)

**Scope.** Find the newest official Can Tho University (CTU / Đại học Cần Thơ) standard for
thesis presentation format as of December 2026, from **primary sources only** (official
`*.ctu.edu.vn` documents and indexes), determine whether Quyết định số 4125/QĐ-ĐHCT
(06/08/2024), cited by this repo, was superseded by a 2025/2026 issuance, whether the
College of ICT (CICT) issued its own newer guideline, and compare the result against this
repo's docs and code.

**Method / accessed.** All web sources below were fetched and, for PDFs, text-extracted
directly in December 2026: *"accessed December 2026"* applies to every URL cited.
Repo files were read in the repository working tree.
No secondary write-up is relied on; where a search engine snippet was the only trace of a
document, that is stated.

---

> **Status since this research (Template v1.1.0, Dec 2026):** section 0's
> external findings and section 1's ranking stand as written. Sections 5-7
> describe the pre-CLI repository and are kept as a dated snapshot.
> Resolved since: default margins are now `ctu-primary` L3/R2/T2/B2
> (`ctu-legacy` retained), the running short-title header is opt-in and off
> by default, table captions are left-aligned, figure/table numbering is
> per-chapter, the commitment page and bilingual abstracts exist, the
> inner-cover date comes from config, and citation style is selectable
> (`ieee` default, `apa` available). Still open: the template's Part tier,
> council acceptance page, and equation numbering/styling.

## 0. Headline findings

1. **No 2025 or 2026 university-wide CTU decision on thesis *presentation format* could be
   verified.** CTU's own official document index (`Văn bản`, https://www.ctu.edu.vn/van-ban.html,
   accessed December 2026) lists every university-level decision it publishes for 2025–2026;
   none concerns hình thức trình bày luận văn/báo cáo khoa học (see §2.3 and the search log in §3).
2. **"4125/QĐ-ĐHCT ngày 06/08/2024" could not be verified against any primary source, and the
   number/date pairing is inconsistent with CTU's sequential decision numbering** (§3).
   The only primary formatting decision dated 06/08/2024 found anywhere on `ctu.edu.vn` is
   Trường Kinh tế's **Quyết định số 263/TKT ngày 6/8/2024**, a *faculty-level* issuance (§2.4.1).
3. **The newest verifiable formatting documents are faculty-specific undergraduate rules**:
   Khoa Luật **248/HD-KL (22/10/2025)**, Khoa Sư phạm Ngữ văn quy định áp dụng 2025–2026
   (PDF created 16/12/2025), Trường Kinh tế **263/TKT (06/08/2024)**. None governs ICT students.
4. **University-wide, the current layers are**: QĐ 3266/QĐ-ĐHCT (15/08/2024) for undergraduate
   academic affairs, which regulates thesis *organisation* and delegates conditions to training
   units, with **no typographic format specs** (§2.2), and QĐ 1799/QĐ-ĐHCT (18/06/2021) for
   master's/PhD presentation format, still listed as current by the Graduate School index in
   January 2026 (§2.1).
5. **No College-of-ICT-specific formatting regulation (2025–2026 or otherwise) is published** on
   CICT's current portals checked (§2.5). What governs an ICT graduation thesis *in practice* is
   therefore QĐ 3266/2024 + QĐ 3493/2024 (academic integrity) at university level, plus whatever
   the college/department/advisor instructs, exactly the caveat in this repo's README disclaimer
   ("requirements may vary by department. Always verify the final format with your advisor",
   `README.md:18-23`).
6. **Top repo discrepancy, margins.** Every primary formatting source retrieved specifies
   left 3.0 cm / right, top, bottom 2.0 cm as the dominant pattern (faculty variants exist, §2.4).
   The repo's *code* uses left 4 cm / others 2.5 cm (`starter-template/info.typ:102-107`), which
   matches **no** primary source found; the repo's English doc says L3/R2/T2/B2
   (`docs/CTU_THESIS_GUIDELINES.md:44`) and is internally self-contradictory at §11.1 (`:638-639`).

---

## 1. Candidate documents ranked by issuing authority (dates shown)

| # | Date | Document | Issuer / authority | Governs ICT theses? |
|---|------|----------|--------------------|---------------------|
| 1 | 27/07/2026 (latest row in index) | QĐ 4040/QĐ-ĐHCT, Quy định về hoạt động kiểm tra của ĐHCT | University (CTU) | No, audit/inspection, not thesis format |
| 2 | 08/05/2026 | QĐ 2074/QĐ-ĐHCT ban hành Quy chế đào tạo ĐH hình thức đào tạo từ xa; replaces QĐ 3486/QĐ-ĐHCT (23/08/2024) | University | No, distance-learning training regulation; contains no presentation-format specs (full text checked) |
| 3 | 22/10/2025, applies HK1 2025–2026 | Số 248/HD-KL, *Hướng dẫn về thể thức và kỹ thuật trình bày LVTN, KLTN, TLTN Cử nhân Luật*; replaces 110/HD-KL & 111/HD-KL (17/08/2022) | Khoa Luật (Law faculty) | No, Law undergraduates only |
| 4 | Applied from 2025–2026 (PDF created 16/12/2025) | *QUY ĐỊNH V/v THỰC HIỆN LUẬN VĂN VÀ TIỂU LUẬN TỐT NGHIỆP* | Khoa Sư phạm Ngữ văn | No, that faculty only; defers to university học vụ regulation |
| 5 | 26/09/2025 | QĐ 4638/QĐ-ĐHCT ban hành Sổ tay sinh viên | University | No format specs found in text search of the PDF |
| 6 | 26/08/2024 | QĐ 3493/QĐ-ĐHCT ban hành Quy định Liêm chính học thuật | University | Indirectly, academic-integrity rules all CTU theses must follow (Law guideline explicitly requires compliance) |
| 7 | 15/08/2024, effective HK2 2024–2025 | QĐ 3266/QĐ-ĐHCT ban hành Quy định công tác học vụ SV đại học chính quy; replaces QĐ 1813/QĐ-ĐHCT (18/06/2021) | University | Yes, as framework, Điều 31 regulates LVTN organisation and delegates conditions to training units; **no margins/font/spacing specs** |
| 8 | 06/08/2024 | QĐ 263/TKT, *Quy định hình thức trình bày chuyên đề, tiểu luận, luận văn đại học và đề án tốt nghiệp cao học* | Trường Kinh tế (College of Economics) | No, that college only |
| 9 | 05/12/2024 | Số 138/KPTNT, *Hướng dẫn thực hiện LVTN, TLTN đại học* (based on QĐ 3266/2024) | Khoa Phát triển Nông thôn | No, that faculty only |
| 10 | 18/06/2021 | QĐ 1799/QĐ-ĐHCT, *Hướng dẫn viết và trình bày luận văn thạc sĩ và luận án tiến sĩ* | University (drafted by Khoa Sau đại học) | Graduate level only (master's/PhD), still the listed current graduate formatting guide in Jan 2026 |
|, | (undated; PDF created 05/08/2021) | *Quy định trình bày LVTN & TLTN* | Bộ môn Kỹ thuật điện (College of Engineering, `coe.ctu.edu.vn`) | No, department of electrical engineering only |
|, | (undated) | *Hướng dẫn trình bày tiểu luận – luận văn tốt nghiệp đại học ngành Công nghệ sinh học* | Viện NC&PT Công nghệ Sinh học (`ifb.ctu.edu.vn`) | No, biotechnology only |
|, | **claimed 06/08/2024** | **"Quyết định số 4125/QĐ-ĐHCT", *Quy định về hình thức trình bày báo cáo khoa học*** | **Claimed: University** | **UNVERIFIED**, no primary copy found; see §3 |

Sources for rows 1, 2, 5, 6, 7, 8, 10: official CTU index and PDFs in §2. Row 3: Law PDF (§2.4.2).
Row 4: Ngữ văn PDF (§2.4.3). Row 9: CRD PDF (§2.4.4).

**Which single standard is "the latest" for ICT graduation theses?** There is no single
ICT-specific formatting standard published by CICT that could be verified (December 2026).
The authoritative university-wide layer is **QĐ 3266/QĐ-ĐHCT (15/08/2024)** for organisation
plus unit-level format instructions. For typography, the closest primary analogues
(Kinh tế 263/TKT/2024 for undergraduates; QĐ 1799/2021 for graduates) agree with each other
and disagree with this repo's code on margins and running headers (§5).

---

## 2. What the primary sources actually say

### 2.1 University-wide formatting (graduate): QĐ 1799/QĐ-ĐHCT, 18/06/2021

*Hướng dẫn viết và trình bày luận văn thạc sĩ và luận án tiến sĩ*, issued kèm theo
Quyết định số 1799 ngày 18/6/2021 của Hiệu trưởng Trường Đại học Cần Thơ, drafted by
Khoa Sau đại học. Fetched: https://gs.ctu.edu.vn/images/upload/vanban-bieumau/HuongdanviettrinhbayLVThS_LATSA5_CTU-Q1799-SH.pdf
(accessed December 2026); identical copy at `lrd.ctu.edu.vn/images/doc/2021_Huong_dan_trinh_bay_LATS_LV_ThS.pdf`.

The Graduate School's official regulation index
(https://gs.ctu.edu.vn/quy-dinh/quy-dinh-cua-truong.html, accessed December 2026) still lists
exactly this document (row "1799/QĐ-ĐHCT | 18/06/2021") among current graduate regulations,
with newer entries running to 299/ĐHCT-KSĐH (23/01/2026), i.e. **no successor formatting
guide had been published by January 2026** on that index.

Key specs (master's thesis, Ch.1; PhD Ch.2 is near-identical):

- Paper A4 (210×297 mm), portrait; **Times New Roman 13**, line spacing **1.2**; footnotes and
  table notes 10pt; table/figure names 12pt (§1.2.1).
- **Margins: left 3.0 cm, all others 2.0 cm; tab 1.0 cm; header/footer 1.0 cm** (§1.2.2).
- Line spacing 1.2, except references, tables, figures, appendices, table notes = 1.0;
  paragraph spacing before 6pt/after 0; **first-line indent 1.0 cm** (§1.2.3).
- Page numbers centred at bottom, same font/size; front matter in lowercase roman (i, ii, …),
  covers unnumbered; arabic from Chapter 1 through the references (§1.2.4). **No running
  title/author header is specified.**
- Headings numbered in up to 4 digits by chapter (e.g. 2.1.1.1); at least two sub-items per
  item; no full stop/colon after headings; headings not stranded at page foot (§1.2.5, §1.2.7).
- Table captions **above** the table, left-aligned; figure captions **below**, centred;
  not bold/italic; numbered by chapter (Bảng/Hình 1.1, 2.1…); placed immediately after first
  mention; no vertical rules / per-row horizontal rules except header and final rows (§1.2.6).
- Citations: CTU uses **APA or IEEE, the training unit chooses**; pick one consistently
  (§1.2.9). This is the *only* primary basis found for an IEEE choice at CTU, and it is
  explicitly unit-determined, not university-mandated.
- Abstract (master's): one A4 page, **200–350 words**, plus keywords, **"không quá 6 từ"**
  (no more than 6 keywords), avoiding "của"/"và"; avoid tables/figures/citations in abstract
  (§1.3.1.3). PhD abstract: 300–500 words (§2.3.1.2).
- Front-matter order (§1.3): main cover, inner cover, council acceptance page, acknowledgements,
  Vietnamese abstract, English abstract, research-commitment page (trang cam đoan), table of
  contents, list of tables, list of figures, abbreviations; then main chapters; then references,
  appendices, list of publications. **Both a Vietnamese and an English abstract, and a
  commitment/integrity page, are standard elements.**
- Chapter titles centred at top of page; equations numbered by chapter, size 12, right-aligned
  (§1.2.7–1.2.8).

### 2.2 University-wide undergraduate framework: QĐ 3266/QĐ-ĐHCT, 15/08/2024

*Quyết định ban hành Quy định công tác học vụ dành cho sinh viên trình độ đại học hình thức
chính quy*, Số 3266/QĐ-ĐHCT, Cần Thơ, 15/8/2024, Hiệu trưởng Trần Trung Tính; effective from
Học kỳ 2, 2024–2025; replaces QĐ 1813/QĐ-ĐHCT (18/06/2021). Fetched (scanned-image PDF,
read page by page): https://tansinhvien.ctu.edu.vn/images/upload/Tansinhvien_K50/Quychehocvu/QD3266_Quy_dinh_cong_tac_hoc_vu_danh_cho_SV_trinh_do_dai_hoc_hinh_thuc_chinh_quy_V3.pdf
(accessed December 2026); same document linked from the CTU index (§2.3) and from CICT's
student portal (§2.5).

- **Điều 31 (Luận văn, tiểu luận tốt nghiệp…)** regulates only organisation: LVTN defended
  before a 3-member council (including the advisor, equal weights, council appointed by the
  training unit; online defence allowed per Điều 21.4); TLTN marked by advisor + one other,
  no defence; alternative credit accumulation. Students must "thỏa mãn các điều kiện do đơn vị
  đào tạo quy định", **conditions are set by the training unit**.
- The full 35-article regulation contains **no typographic presentation specifications**
  (no margins, font, spacing, caption or abstract rules), verified by reading the complete
  scan. Formatting is therefore *delegated below university level*, which is why faculties
  issue their own guides (§2.4).

### 2.3 CTU's official document index, the 2025/2026 negative evidence

https://www.ctu.edu.vn/van-ban.html (accessed December 2026) is CTU's "Văn bản cấp Trường"
index with direct PDF links (`/images/upload/vbdh/vbct/…`). Its 2025–2026 decision rows
(extracted in full) are, in order: 16/QĐ (02/01/2025), 207/QĐ, 301/ĐHCT-TCCB, 1168/ĐHCT-TC,
4638/QĐ Sổ tay sinh viên (26/09/2025), 6291/QĐ V-SAT, 6421/QĐ Cố vấn học tập (24/11/2025),
7488/QĐ ủy quyền ký (24/11/2025); 2026: 140/QĐ kế hoạch, 170/QĐ, 904/QĐ quy chế tuyển sinh
chính quy, 1554/QĐ quy trình xây dựng văn bản nội bộ, 2040–2041/QĐ, 2074/QĐ quy chế đào tạo
từ xa (08/05/2026), 2505/QĐ quy chế tuyển sinh thường xuyên, 2568–2628/QĐ (appointments),
2962/QĐ quy chế văn bằng chứng chỉ, 3595/QĐ lưu trữ hồ sơ thi (06/07/2026),
4040/QĐ hoạt động kiểm tra (27/07/2026). **None concerns thesis presentation format.**
A text search of the whole fetched index page returns **no occurrence of "4125"** and no
title containing "hình thức trình bày" or "báo cáo khoa học".

QĐ 2074/QĐ-ĐHCT (08/05/2026) full text (https://ctc.ctu.edu.vn/images/upload/TX/quychedaotao/DTTX-QUY-CHE-DAO-TAO-DAI-HOC.pdf,
accessed December 2026) replaces QĐ 3486/QĐ-ĐHCT (23/08/2024) for distance-learning training
organisation; it likewise contains no presentation-format rules. (Issuing authority note:
post-July-2025 documents still run under the "QĐ-ĐHCT" series signed by the Hiệu trưởng,
e.g. QĐ 2074 signed "HIỆU TRƯỞNG … Trần Trung Tính", following QĐ 1531/QĐ-TTg 15/07/2025
converting Trường ĐHCT into Đại học Cần Thơ.)

### 2.4 Faculty undergraduate formatting guides (the operative typographic layer)

#### 2.4.1 Trường Kinh tế, QĐ 263/TKT, 06/08/2024

*QUY ĐỊNH HÌNH THỨC TRÌNH BÀY CHUYÊN ĐỀ, TIỂU LUẬN, LUẬN VĂN ĐẠI HỌC VÀ ĐỀ ÁN TỐT NGHIỆP
CAO HỌC (Ban hành theo Quyết định số 263/TKT ngày 6/8/2024 của Hiệu trưởng Trường Kinh tế)*.
Fetched: https://ctc.ctu.edu.vn/images/upload/VLVH/thoikhoabieu/2024_2025_1/263_QD-Trinh-Bay-CD-TL-LV-DA_CSE_2024.pdf
(accessed December 2026). (The "CSE_2024" filename is misleading; the issuing body in the
document header is Trường Kinh tế. The PDF metadata creation date is also 06/08/2024.)

- Language: Vietnamese only, except high-quality-programme undergraduate theses (§1.1).
- **Times New Roman 13; footnotes/table notes 11; table/figure names and content 12** (§1.2).
- **A4; margins left 3.0 cm, right/top/bottom 2.0 cm; header/footer distance 1.0 cm;
  "Không ghi tên đề tài, tên học viên, cán bộ hướng dẫn ở đầu trang và cuối trang"**, do not
  put thesis title, student or advisor name in headers/footers (§1.3).
- Line spacing 1.2 (references, tables, figures, appendices, table notes = 1.0);
  paragraph spacing before 6pt/after 0 (§1.4).
- Chapters start on a new page; "Chương" + arabic number centred, chapter name uppercase
  bold 14; sub-items up to 4 digits, first digit = chapter (§1.5).
- Page numbering: centred; lowercase roman from after the inner cover until Chapter 1
  (main/inner covers unnumbered); arabic 1… from Chapter 1 **through references and appendices** (§1.6).
- Figures: numbered by chapter ("Hình 1.2"), caption **below**, centred, 12pt; tables:
  numbered by chapter ("Bảng …"), caption **above, left-aligned**, 12pt; table notes 11pt,
  left, italic (§1.7–1.8). Equations numbered by chapter, parenthesised, right (§1.9).
- Citations/references: **APA** for foreign-language sources (with Vietnamese-name adaptation),
  alphabetical reference list (§1.11–1.12), a faculty choice, unlike this repo's IEEE.
- Structure order (§2.1): VN cover, EN cover (undergraduate theses), [council page, graduate],
  acknowledgements, VN abstract, EN abstract, commitment page (trang cam kết), internship-unit
  comment page, contents, list of tables, list of figures, abbreviations, main chapters,
  references, appendices. Cover colours by type (undergraduate thesis: green; tiểu luận: dark
  blue; chuyên đề: yellow) (§2.1.1). Abstract contents listed, keywords required, no figures/
  tables/citations in abstract, **no word count stated** (§2.1.2). Undergraduate thesis minimum
  **40 pages** excluding appendices, typically 4–6 chapters (§2.3).

#### 2.4.2 Khoa Luật, Số 248/HD-KL, 22/10/2025 (newest faculty format doc verified)

*HƯỚNG DẪN Về thể thức và kỹ thuật trình bày Luận văn tốt nghiệp, Khóa luận tốt nghiệp và
Tiểu luận tốt nghiệp Cử nhân Luật*, Số 248/HD-KL, Cần Thơ, 22/10/2025, Trưởng Khoa Phan Trung
Hiền. Fetched: https://sl.ctu.edu.vn/images/upload/sinh-vien-can-biet/quidinh-lam-luanvan/Final-Huong-dan-luan-van-27-7-2026.pdf
(identical text to the `_10.2025.signed…pdf` in the same folder; accessed December 2026, the
"27-7-2026" in the filename is not the document date). Closing clause verified verbatim:
applies from Học kỳ 1 năm học 2025–2026 and replaces Hướng dẫn 110/HD-KL and 111/HD-KL, both
17/08/2022.

- **Line spacing 1.3** (not 1.2); paragraph spacing 0pt; **margins left 3 cm, right 2 cm,
  top 2 cm, bottom 2 cm**; Times New Roman 13; A4, single-sided (§2.2–2.4).
- Minimum length: thesis/khoá luận 35 pages, tiểu luận 25 pages, arabic numbering from the
  first page of Phần mở đầu to the end of Kết luận (§2.4–2.5).
- Structure (§1): hard cover, duplicate cover, council approval slip, acknowledgements (optional),
  commitment page (tờ cam đoan), contents (usually 2 levels), abbreviations, list of tables,
  list of figures/charts, mở đầu, 2–4 chapters, conclusion, references, appendices.
- Its own citation/reference rules for legal sources (§3); students must also comply with
  CTU's academic-integrity regulation, i.e. QĐ 3493/2024 (§2.3/closing note). **No university-wide
  presentation standard is invoked as its basis**; it is a Law-faculty implementation under the
  QĐ 3266 framework.
- Abstract specimen (mẫu 04): 1–2 paragraphs, **200–350 words**, keywords **4–6** (§3/mẫu).

#### 2.4.3 Khoa Sư phạm Ngữ văn, quy định áp dụng từ năm học 2025–2026

*QUY ĐỊNH V/v THỰC HIỆN LUẬN VĂN VÀ TIỂU LUẬN TỐT NGHIỆP (Áp dụng từ năm học 2025–2026)*,
Khoa Sư phạm Ngữ văn; PDF created 16/12/2025. Fetched:
https://se.ctu.edu.vn/images/upload/bmnv/2026Quydinhtrinhbayluanvanvatieuluantotnghiep
(accessed December 2026). It explicitly defers to "văn bản Quy định về một Luận văn, Tiểu luận
(trên website của Trường Sư phạm) và Quy định về công tác học vụ của Trường Đại học Cần Thơ",
further evidence of the delegation pattern in §2.2.

- Margins **top/bottom 2.5 cm, inside/left 3 cm, outside/right 2 cm**; Times New Roman 13;
  header/footer 1.0 cm (§3). Chapter titles 14pt bold uppercase centred; section (1.1) 14pt;
  subsection (1.1.1) 13pt italic (§3). Structure includes advisor-confirmation page,
  acknowledgements (optional), **bilingual (VN+EN) abstract**, contents, separate
  list-of-tables and list-of-figures pages; front matter roman, arabic from "MỞ ĐẦU";
  length 50–100 pages for LVTN excluding appendices (§3.1).

#### 2.4.4 Khoa Phát triển Nông thôn, Số 138/KPTNT, 05/12/2024

*HƯỚNG DẪN THỰC HIỆN LUẬN VĂN, TIỂU LUẬN TỐT NGHIỆP ĐẠI HỌC*, Số 138/KPTNT, Hậu Giang,
05/12/2024, explicitly based on "Quyết định 3266/QĐ-ĐHCT ngày 15/8/2024".
Fetched: https://crd.ctu.edu.vn/images/upload/thongtinchung/138_-_2024_-_Quy_dinh_Huong_dan_de_cuong_va_luan_van_tu_2025signed.pdf
(accessed December 2026). It regulates process/conditions (quotas, advisor registration,
proposal) for its three programmes under the QĐ 3266 framework, another instance of
unit-level implementation, not a university format standard.

#### 2.4.5 Bộ môn Kỹ thuật điện (College of Engineering), undated department doc

*QUY ĐỊNH TRÌNH BÀY LVTN & TLTN*, Bộ môn Kỹ thuật điện; PDF created 05/08/2021; no issuance
date/number in text. Fetched: https://coe.ctu.edu.vn/ktd/images/upload/bieumau/Quy-dinh-trinh-bay-LVTNTLTN.pdf
(accessed December 2026).

- Times New Roman 13, black; **margins left 3.5 cm, right 2 cm, top/bottom 3 cm**;
  line spacing 1.2; paragraph before/after 0pt; **first-line indent 1.27 cm** (§1.2).
- Front matter includes advisor comment and two reviewer comment pages, acknowledgements,
  lời nói đầu, lists; main text 50–100 pages (§1.4). Page number at bottom-right (§1.5, cf.
  centred elsewhere, faculty variance is real).

#### 2.4.6 Viện NC&PT Công nghệ Sinh học, undated institute guide

*HƯỚNG DẪN TRÌNH BÀY TIỂU LUẬN – LUẬN VĂN TỐT NGHIỆP ĐẠI HỌC NGÀNH CÔNG NGHỆ SINH HỌC*.
Fetched: https://ifb.ctu.edu.vn/images/upload/vanban-bieumau/QuyDinhTrinhBay-TL-LVTN-DaiHoc.pdf
(accessed December 2026).

- Times New Roman 13; **line spacing 1.5**; paragraph 3pt/3pt; **margins top 2.0, bottom 2.0,
  left 3.0, right 2.0 cm; header/footer 1.0 cm** (§2).
- Roman numerals for tóm lược/mục lục/lists/abbreviations; arabic for chapters + references;
  **appendices unnumbered** (matches this repo's appendix choice), appendix figures/tables
  numbered continuously from the results chapter (§2), note this conflicts with Kinh tế §1.6.
- Running header "Luận văn tốt nghiệp đại học Khóa xx − 20xx" (9pt) and footer
  "Ngành Công nghệ Sinh học (9pt) … Viện NC&PT Công nghệ Sinh học" (§2), i.e. some units *do*
  use running headers, but with unit-fixed text, not the thesis short title.
- First-line indent 1 tab = 1 cm (§4). Structure order §3 (16 items) ends: references, appendices.

### 2.5 College of ICT (CICT), no public formatting regulation found

CICT's current site is **`cit.ctu.edu.vn`** (the repo's `cict.ctu.edu.vn` link is the older
domain; the homepage there now presents CICT, Trường CNTT&TT). Checked December 2026:

- Student portal https://cit.ctu.edu.vn/cong-thong-tin-sinh-vien/, its "quy trình làm Luận văn
  tốt nghiệp" pointer resolves to (a) the university **QĐ 3266/2024 học vụ regulation PDF**
  (§2.2) and (b) a student-affairs handbook page (`dsa.ctu.edu.vn`). **No CICT formatting
  regulation is linked.**
- Defence-schedule announcements for 2025–2026 exist (e.g. *Lịch bảo vệ luận văn tốt nghiệp
  học kỳ 1, năm học 2025–2026*, `cit.ctu.edu.vn`) with council-appointment decisions per
  department, process documents, not format rules.
- Department sub-sites checked: Khoa Công nghệ phần mềm `se.cit.ctu.edu.vn/news` (JS app;
  announcements of defence schedules Aug 2026; no format guideline surfaced), Khoa Khoa học
  máy tính `csd.ctu.edu.vn` (defence news Dec 2025; no format guideline), Khoa Hệ thống thông
  tin `fis.ctu.edu.vn` (no format guideline surfaced in search). The only ICT-hosted format
  guidance surfaced is on a lecturer's personal page (`cit.ctu.edu.vn/~tcde/LVTN/`), whose
  indexed opening states it applies only to students supervised by that lecturer, personal,
  not college-issued.
- Course syllabi for LVTN modules (e.g. CT591/CT595 on `cit.ctu.edu.vn/decuong/`) assess
  "trình bày đúng quy định" (presentation per regulations) by reference, again pointing back
  to advisor/unit instruction rather than a published CICT format code.

**Determination:** as of December 2026 there is **no verifiable CICT-issued formatting
regulation** (2025–2026 or earlier) on CICT's public portals. ICT graduation theses are
governed at university level by QĐ 3266/2024 (organisation, delegated conditions) and
QĐ 3493/QĐ-ĐHCT 26/08/2024 (liêm chính học thuật, listed in the CTU index, §2.3), with
typography set by college/department/advisor practice that is not published as a citable
regulation. This is precisely why this repo's README disclaimer matters (§0.5).

---

## 3. The "4125/QĐ-ĐHCT (06/08/2024)" problem, proving the negative

This repo cites, in `docs/CTU_THESIS_GUIDELINES.md:790`, `docs/CTU_THESIS_GUIDELINES_VI.md:789`,
and `README.md:187`, the document *"Quy định về hình thức trình bày báo cáo khoa học (Kèm theo
Quyết định số 4125/QĐ-ĐHCT ngày 06/08/2024)"* as its university-wide basis. Findings:

1. **No primary copy exists in any official index checked.** Full-text extraction of CTU's
   official Văn bản index (§2.3) contains **zero occurrences of "4125"** and zero titles about
   presentation format. The Graduate School index (§2.1) likewise has none.
2. **Web search across `ctu.edu.vn` finds no such decision.** `site:ctu.edu.vn "4125"` returned
   only unrelated journal-article IDs and spreadsheets; `"4125/QĐ-ĐHCT"` returned only
   third-party GitHub projects (this repo and a derivative CLI, `qingfa-dev/ctu-thesis-cli`),
   which themselves cite this repo, a circular, non-primary trail. Secondary projects citing
   4125 also claim margins L4/others 2.5 cm, matching this repo's *code*, not any primary (§5).
3. **The number/date pairing contradicts CTU's sequential numbering**, as documented in the
   official index (§2.3), where QĐ-ĐHCT numbers increase monotonically with date:
   2616 (01/07/2024) → 3266 (15/08/2024) → 3324 (16/08/2024) → 3486 (23/08/2024) →
   3493 (26/08/2024) → 5633 (20/11/2024) → 6175 (10/12/2024) → 6880 (31/12/2024);
   likewise 2025 (16 → 4638 → 7488) and 2026 (140 → 2074 → 4040, 27/07/2026).
   A decision numbered **4125 cannot have been issued on 06/08/2024**, when the sequence stood
   below 3266. Either the number or the date (or both) in the repo's citation is wrong.
4. **The same date, 06/08/2024, belongs to a real but different decision**: Trường Kinh tế's
   QĐ 263/TKT (§2.4.1), whose PDF was created that day. It is a college-level issuance in its
   own "TKT" series, specifies L3/R2/T2/B2 (not L4/2.5), APA (not IEEE), and a structure with
   bilingual abstracts and a commitment page, i.e. the repo's citation appears to conflate
   this faculty document's date with an unverifiable university decision number, while
   encoding different specs from both.

*Caveat (honest limit):* the CTU Văn bản index is selective (it omits e.g. routine individual
appointments), so absence from the index alone is not a mathematical proof that no QĐ 4125
was ever signed. But combined with (2) zero hits on any `ctu.edu.vn` subdomain and (3) the
numbering impossibility, the citation **4125/QĐ-ĐHCT ngày 06/08/2024 as a university-wide
presentation regulation is not verifiable and should be treated as erroneous** until a primary
PDF surfaces. No 2025/2026 decision superseding it could be found either (§2.3): there is
simply no university-wide *format* decision in the 2025–2026 index at all.

**Search log (December 2026), for reproducibility:** site-restricted searches on
`ctu.edu.vn`, `cict.ctu.edu.vn`, `cit.ctu.edu.vn`, `gs.ctu.edu.vn`, `coe.ctu.edu.vn`,
`sl.ctu.edu.vn`, `se.ctu.edu.vn` (×2 senses), `csd.ctu.edu.vn`, `fis.ctu.edu.vn`,
`ctc.ctu.edu.vn`, `crd.ctu.edu.vn`, `ifb.ctu.edu.vn`, `tansinhvien.ctu.edu.vn`,
with Vietnamese terms: "quy định hình thức trình bày luận văn", "quyết định 2025/2026 quy định
đào tạo trình bày báo cáo khoa học", "4125/QĐ-ĐHCT", "lề trái 3 cm Times New Roman 13";
plus full extraction of https://www.ctu.edu.vn/van-ban.html and
https://gs.ctu.edu.vn/quy-dinh/quy-dinh-cua-truong.html, and CICT's student portal and
department news pages (§2.5).

---

## 4. What this repo's docs claim

`docs/CTU_THESIS_GUIDELINES.md` (EN, "2025–2026", based-on QĐ 4125/2024 at `:10`, `:789-791`)
and `docs/CTU_THESIS_GUIDELINES_VI.md` (VI twin). Salient claims, with the primary verdict:

| Repo-doc claim | Location | Primary-source status |
|---|---|---|
| Margins L3.0/R2.0/T2.0/B2.0 cm, binding edge left | EN `:44`; VI appendix `:748` | **Matches** Kinh tế 263/TKT (§2.4.1), QĐ 1799 (§2.1), Law 248 (§2.4.2), IFB (§2.4.6) |
| Margins L4.0/R2.5/T2.5/B2.5 cm | VI `:44`; VI §11.1 `:637-638` | **Matches nothing found**; contradicts the same doc's appendix |
| EN §11.1: "Wrong: Left margin 3cm / Correct: Left margin 3cm" | EN `:638-639` | Self-contradictory typo |
| Times New Roman 13pt, spacing 1.2 (1.0 for tables/figures/references), indent 1 cm, justified | EN `:51-54` | Matches Kinh tế & QĐ 1799; Law uses 1.3, IFB 1.5, Ngữ văn 1.0, no single CTU-wide spacing exists |
| Front matter roman from TOC page i; covers excluded | EN `:145-149` | Primaries start roman earlier (after inner cover, Kinh tế §1.6; opening pages, QĐ 1799 §1.2.4) |
| Running header: short title (italic 9pt, max 50 chars) + 0.5pt line, main content only | EN `:155-163` | **Contradicted** by Kinh tế §1.3 (explicit prohibition) and absent in QĐ 1799; IFB uses fixed unit header text instead |
| Part/Chapter 14pt centred bold uppercase; L2 13pt uppercase; L3/L4 13pt sentence case; numbering 1.1 / 1.1.1 / 1.1.1.1 | EN `:113-141` | Chapter tier matches Kinh tế/QĐ 1799; the unnumbered **Part tier has no primary counterpart** (primaries structure by chương only) |
| Abstract 200–350 words "strictly enforced"; keywords 3–5 | EN `:256-266` | Word count matches QĐ 1799 (master's) and Law mẫu; keyword count differs (QĐ 1799 ≤6, Law 4–6); Kinh tế states no count |
| IEEE mandatory; ≥15 references, ≥5 recent | EN `:359-374`, `:407` | QĐ 1799: APA *or* IEEE **chosen by the training unit**; Kinh tế mandates APA. "Mandatory IEEE" overstates |
| Figures "Figure 1.1." below, 12pt context; tables caption above; per-chapter numbering | EN `:443-485` | Placement/numbering match primaries; but docs don't state table-caption alignment (primaries: left) |
| Cover borders: outer 2pt #003399 1.5 cm inset, logo 3 cm; inner 3pt, 1 cm, logo 3.5 cm | EN `:187-219` | No primary counterpart found (Kinh tế cover *colours* differ by type, §2.4.1) |
| Structure: Part 1 (8–12 pp) + Part 2 (30–50 pp) + Part 3 (5–8 pp) = 50–80 pp; ≥3 chapters | EN `:98-105`, `:316` | No primary counterpart (Kinh tế: ≥40 pp, 4–6 ch.; Law: ≥35 pp; Ngữ văn: 50–100 pp) |
| Submission: PDF/A ≤50 MB, 3 hard copies + 1 spiral, CD/DVD label, file naming | EN `:575-627` | No primary counterpart found in any document retrieved |
| Front matter order: cover, inner cover, evaluation, acknowledgements, TOC, LOF, LOT, abbreviations, abstract | EN `:63-75` | Order differs from all primaries (abstract-last; no cam đoan, no bilingual abstract, no council page), §5 |

The VI guideline is **internally split**: §1.2 (`:44`) and §11.1 (`:637-638`) say L4/R2.5/T2.5/B2.5,
while its quick-reference appendix (`:747-748`) says L3/R2/T2/B2. The EN guideline's main tables
say L3/R2/T2/B2 throughout except the garbled §11.1 pair (since fixed when the guidelines were split into modules). `AGENTS.md` already flags the
docs-vs-code margin conflict.

## 5. What this repo's code actually implements

- `starter-template/info.typ:98-110`, `settings.format`: Times New Roman 13pt, line_spacing
  (declared) 1.2, **margins left 4 cm, right/top/bottom 2.5 cm**, paragraph_indent 1 cm,
  abstract_words (200, 350); keywords default 5 per language (`:26-32`, `:65-71`).
- `starter-template/template/ctu-styles.typ`, A4 with those margins (`:21-23`); header with
  uppercased short title, italic 9pt + 0.5pt line **only when `page.numbering == "1"`**
  (`:26-37`); footer line + centred page number (`:40-47`); justified text, leading 0.25 cm
  (≈1.2) and 1 cm first-line indent applied globally (`:57-62`); L1 headings 14pt bold
  uppercase centred, L2 13pt bold uppercase, L3 13pt bold (`:64-89`); figure captions below
  centred 12pt (`:92-100`), table captions above **centred** 12pt (`:102-112`); code blocks
  Courier New 10pt on #f5f5f5 (`:114-125`). **No per-chapter figure/table numbering is set**
  (`#set figure(numbering: …)` absent anywhere in `starter-template/`), so captions number
  continuously, not "Figure 1.1" style.
- `starter-template/main.typ`, roman front matter from page 1 (`:27-28`), arabic main matter
  (`:58-60`) with heading numbering `"1.1.1.1"`; unnumbered level-1 "PART" headings with manual
  counter hacks (`:62-81`); IEEE bibliography (`:89`); appendices switch to `"A.1"` headings
  with **page numbering off** (`:93-96`). Front-matter order (`:31-53`): cover, inner cover,
  evaluation, acknowledgements, TOC, LOF, LOT, abbreviations, abstract.
- `starter-template/frontmatter/cover.typ:9,14-18` / `inner-cover.typ:8,13-17`, cover pages
  override margins to L3/R3/T2/B2 with bordered rects (outer +2pt/1.5 cm inset, inner +3pt/1 cm
  inset); logo 3.5 cm on both (docs claim outer 3 cm). Inner cover date is hard-coded `01/2026`
  (`inner-cover.typ:67`), unlike the outer cover's configured date.
- `starter-template/frontmatter/abstract.typ:12-27`, single-language abstract with keywords
  line; 200–350 words only as an instructional comment/placeholder, not enforced.

## 6. Discrepancies and gaps worth fixing (findings only, no edits made)

1. **Margins (highest priority).** Code L4/R2.5/T2.5/B2.5 matches no primary source found.
   Dominant primary pattern: **L3.0/R2.0/T2.0/B2.0** (QĐ 1799/2021; Kinh tế 263/TKT/2024;
   Law 248/HD-KL/2025; IFB). Documented faculty variants: COE-ĐT L3.5/R2/T3/B3 (§2.4.5);
   Ngữ văn inside 3/outside 2/T/B 2.5 (§2.4.3). There is no primary basis for left 4 cm /
   others 2.5 cm in the code, and the EN doc already disagrees with the code.
2. **The 4125/QĐ-ĐHCT citation is unverifiable and its number/date pairing is impossible**
   under CTU's sequential numbering (§3). The repo should stop presenting it as the verified
   basis (docs EN `:790`, VI `:789`, README `:187`), or label it unverified pending a
   primary PDF. The same-date Kinh tế decision (263/TKT) indicates how the error likely arose.
3. **EN guideline §11.1 is self-contradictory** ("Wrong: 3 cm / Correct: 3 cm", EN `:638-639`),
   and the **VI guideline contradicts itself** on margins (§1.2 L4/2.5 vs appendix L3/2).
4. **Running header with thesis short title** (code `ctu-styles.typ:26-37`; docs EN §3.3)
   contradicts Kinh tế 263/TKT §1.3's explicit prohibition and is absent from QĐ 1799.
   Page numbers in primaries are centred at the bottom with no title header.
5. **Table caption alignment**: code centres table captions (`ctu-styles.typ:104-108`);
   Kinh tế §1.8 and QĐ 1799 §1.2.6 specify left-aligned (above, at left margin).
6. **Per-chapter figure/table/equation numbering** is required by the repo docs and all
   primaries (Hình 1.1, Bảng 2.1, eq. (1.1)), but the code never sets figure numbering,
   captions render continuously. Equation styling is absent from `ctu-styles.typ` entirely.
7. **"Part" tier**: repo template structures the thesis as Part 1/2/3 with unnumbered
   level-1 part headings (`main.typ:62-81`); no primary source uses a Part tier, chapters
   (chương) are the top level, with bilingual covers/abstracts and a commitment page.
8. **Front-matter order/content gaps vs every primary**: no trang cam đoan/cam kết
   (commitment/integrity page, cf. QĐ 1799 §1.3 item 7, Kinh tế §2.1 item 7, Law §1(5);
   university integrity rules QĐ 3493/2024 exist), no Vietnamese+English abstract pair,
   no council acceptance page, abstract placed after abbreviations, and an "evaluation"
   (advisor-comments) page whose closest primary analogue is COE-ĐT's nhận xét GVHD page.
9. **Page-numbering edges**: repo docs say roman starts at the TOC; code starts roman at the
   first front-matter page after the unnumbered covers; primaries start roman after the inner
   cover / on opening pages. Appendices: code turns numbering off (matches IFB §2.4.6) but
   contradicts Kinh tế §1.6 (arabic through appendices), faculty variance, choose/document.
10. **Citation style**: "IEEE mandatory" (docs) overstates the primary position, QĐ 1799
    leaves APA-vs-IEEE to the training unit; Kinh tế prescribes APA. For ICT the choice is
    defensible only as a unit/advisor choice, not a university mandate.
11. **Unverified doc-only claims** with no primary counterpart found: 50–80-page structure
    targets, ≥15 references, PDF/A ≤50 MB, 3 hard copies + spiral + CD/DVD labelling,
    cover border colours/sizes, code-listing styling rules (harmless inventions, but should
    not be presented as CTU requirements). The hard-coded inner-cover date `01/2026`
    (`inner-cover.typ:67`) is a latent bug independent of the standard question.

## 7. Bottom line

**Latest verified standard.** As of December 2026, the newest *university-wide* CTU issuances
on theses are organisational, not typographic: **QĐ 3266/QĐ-ĐHCT (15/08/2024)** for
undergraduate academic affairs (still current; Điều 31 delegates thesis conditions to
training units) and **QĐ 1799/QĐ-ĐHCT (18/06/2021)** for graduate presentation format
(still listed current in January 2026). **No 2025/2026 university-wide presentation-format
decision exists in CTU's official index**, and **no CICT-specific 2025–2026 formatting
regulation is published** on `cit.ctu.edu.vn` or its department sites. The newest
*formatting* documents overall are faculty-level: **Law 248/HD-KL (22/10/2025)** and
**Ngữ văn (áp dụng 2025–2026)**, neither governs ICT theses.

**4125/QĐ-ĐHCT (06/08/2024): not superseded, unverifiable.** No primary copy was found in
CTU's Văn bản index, the Graduate School index, or any `ctu.edu.vn` subdomain search, and
the number/date pairing contradicts CTU's sequential numbering (3266 on 15/08/2024,
3486 on 23/08/2024, 3493 on 26/08/2024). The only 06/08/2024 formatting decision in the wild
is Trường Kinh tế's **263/TKT**. The repo's 4125 citation should be treated as erroneous.

**Does the repo need changes because of this? Yes, but chiefly to align with the primaries
that do exist, not with a newer 2025/2026 rule (there is none to align to):** margins in code
(L4/2.5) match no primary source and contradict the repo's own English doc (L3/R2/T2/B2,
the dominant primary pattern); the running-title header contradicts Kinh tế's explicit
prohibition; table captions should be left-aligned; per-chapter figure/table numbering is
promised in docs but not implemented; and the front matter lacks the commitment page and
bilingual abstract that every primary structure contains. Until CICT publishes its own
format regulation, the honest basis statement is QĐ 3266/2024 (framework) + advisor/department
instruction for typography, with the README's "verify with your advisor" disclaimer doing
real work.

---

*Sources (all accessed December 2026): CTU Văn bản index, https://www.ctu.edu.vn/van-ban.html ·
Graduate School regulations index, https://gs.ctu.edu.vn/quy-dinh/quy-dinh-cua-truong.html ·
QĐ 1799/2021 PDF, https://gs.ctu.edu.vn/images/upload/vanban-bieumau/HuongdanviettrinhbayLVThS_LATSA5_CTU-Q1799-SH.pdf ·
QĐ 3266/2024 PDF, https://tansinhvien.ctu.edu.vn/images/upload/Tansinhvien_K50/Quychehocvu/QD3266_Quy_dinh_cong_tac_hoc_vu_danh_cho_SV_trinh_do_dai_hoc_hinh_thuc_chinh_quy_V3.pdf ·
QĐ 2074/2026 PDF, https://ctc.ctu.edu.vn/images/upload/TX/quychedaotao/DTTX-QUY-CHE-DAO-TAO-DAI-HOC.pdf ·
Kinh tế 263/TKT/2024 PDF, https://ctc.ctu.edu.vn/images/upload/VLVH/thoikhoabieu/2024_2025_1/263_QD-Trinh-Bay-CD-TL-LV-DA_CSE_2024.pdf ·
Law 248/HD-KL/2025 PDF, https://sl.ctu.edu.vn/images/upload/sinh-vien-can-biet/quidinh-lam-luanvan/Final-Huong-dan-luan-van-27-7-2026.pdf ·
Ngữ văn 2025–2026 PDF, https://se.ctu.edu.vn/images/upload/bmnv/2026Quydinhtrinhbayluanvanvatieuluantotnghiep ·
CRD 138/KPTNT/2024 PDF, https://crd.ctu.edu.vn/images/upload/thongtinchung/138_-_2024_-_Quy_dinh_Huong_dan_de_cuong_va_luan_van_tu_2025signed.pdf ·
COE-ĐT PDF, https://coe.ctu.edu.vn/ktd/images/upload/bieumau/Quy-dinh-trinh-bay-LVTNTLTN.pdf ·
IFB PDF, https://ifb.ctu.edu.vn/images/upload/vanban-bieumau/QuyDinhTrinhBay-TL-LVTN-DaiHoc.pdf ·
CICT student portal, https://cit.ctu.edu.vn/cong-thong-tin-sinh-vien/ ·
Sổ tay SV (QĐ 4638/2025) PDF, https://www.ctu.edu.vn/images/upload/vbdh/vbctu/03_4638KHTH_26-09-2025.pdf ·
Repo files as cited inline by path and line.*
