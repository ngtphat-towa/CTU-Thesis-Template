# Configuration schema (`thesis.toml`)

Canonical example (schema_version 1):

```toml
schema_version = 1

[thesis]
title = "Online Banking Management System"
language = "en"
academic_year = "2026-2027"

[student]
name = "Nguyen Van A"
student_id = "B2026001"
class = "CTK46"

[advisor]
name = "Dr. Nguyen Van B"

[university]
name = "Can Tho University"
faculty = "College of Information and Communication Technology"

[format]
ruleset = "ctu-primary"
citation_style = "ieee"
running_title = false
font_size_pt = 13
leading_cm = 0.25

[locales.en]
major = "INFORMATION TECHNOLOGY"
program = "High-Quality Program"
degree = "BACHELOR OF ENGINEERING"
date = "December 2026"
location = "Can Tho"
short_title = "ONLINE BANKING SYSTEM"
keywords = ["keyword 1", "keyword 2"]
abbreviations = [["API", "Application Programming Interface"]]

[locales.vi]
major = "Công nghệ Thông tin"
program = "Chất lượng cao"
degree = "KỸ SƯ"
date = "Tháng 12/2026"
location = "Cần Thơ"
short_title = "HỆ THỐNG NGÂN HÀNG TRỰC TUYẾN"
keywords = ["từ khóa 1", "từ khóa 2"]
abbreviations = [["API", "Giao diện lập trình ứng dụng"]]
```

## Fields

| Field | Type | Required | Notes |
|---|---|---|---|
| `schema_version` | int | yes (=1) | Unsupported versions are rejected by `check` |
| `thesis.title` | string | yes | |
| `thesis.language` | `en`/`vi` | yes | Primary language |
| `thesis.academic_year` | string | no | |
| `student.name`, `student.student_id` | string | yes | |
| `student.class` | string | no | Falls back across locales at render |
| `advisor.name` | string | recommended | Warning if empty |
| `university.name`, `university.faculty` | string | recommended | |
| `format.ruleset` | `ctu-primary`/`ctu-legacy` | no | Maintainer preset (see [Formatting rules](formatting-rules.md)) |
| `format.citation_style` | `ieee`/`apa` | no | Unit choice in CTU primaries; not a mandate |
| `format.running_title` | bool | no | Short-title running header (default `false`) |
| `format.font_size_pt` | number | no | Body font size in pt, 9-16 (default 13) |
| `format.leading_cm` | number | no | Extra line spacing in cm, 0-0.6 (default 0.25, about 1.2 spacing at 13pt) |
| `locales.<lang>.*` | table | primary locale recommended | Missing primary fields → warnings; non-primary fields fall back at render |

Manage with `ctu-thesis configure`, never hand-edit Typst config.
