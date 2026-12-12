---
description: "Schema thesis.toml đầy đủ: các trường, kiểu dữ liệu, giá trị mặc định và quy tắc kiểm chứng cho mọi tùy chọn."
---

# Schema cấu hình (`thesis.toml`)

Ví dụ chuẩn (schema_version 1):

```toml
schema_version = 1

[thesis]
title = "Hệ thống Ngân hàng Trực tuyến"
language = "vi"
academic_year = "2026-2027"

[student]
name = "Nguyễn Văn A"
student_id = "B2026001"
class = "CTK46"

[advisor]
name = "TS. Nguyễn Văn B"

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
keywords = ["từ khóa 1", "từ khóa 2", "từ khóa 3"]
abbreviations = [["API", "Giao diện lập trình ứng dụng"]]
```

## Trường dữ liệu

| Trường | Kiểu | Bắt buộc | Ghi chú |
|---|---|---|---|
| `schema_version` | int | có (=1) | Phiên bản không được hỗ trợ bị `check` từ chối |
| `thesis.title` | string | có | |
| `thesis.language` | `en`/`vi` | có | Ngôn ngữ chính |
| `thesis.academic_year` | string | không | Ví dụ `2026-2027` |
| `student.name`, `student.student_id` | string | có | |
| `student.class` | string | không | Trường vô hướng duy nhất; mọi locale đều dùng (không có trường lớp theo locale) |
| `advisor.name` | string | không | Cảnh báo khi trống |
| `university.name`, `university.faculty` | string | không | Được chấp nhận trong TOML nhưng chưa được kiểm tra và chưa được mẫu sử dụng (bìa dùng từ điển i18n) |
| `format.ruleset` | `ctu-primary`/`ctu-legacy` | không | Preset của người bảo trì mẫu |
| `format.citation_style` | `ieee`/`apa` | không | Đơn vị đào tạo lựa chọn; không phải quy định bắt buộc |
| `format.running_title` | bool | không | Đầu trang chạy tiêu đề ngắn (mặc định `false`) |
| `format.font_size_pt` | number | không | Cỡ chữ thân bài (pt), 9-16 (mặc định 13) |
| `format.leading_cm` | number | không | Giãn cách dòng cộng thêm (cm), 0-0,6 (mặc định 0,25, khoảng 1,2 ở 13pt) |
| `locales.<lang>.degree`, `.major` | string | chính: cảnh báo khi trống | Chỉ hai thiếu sót này ở locale chính mới cảnh báo, cộng các kiểm tra short_title/keywords bên dưới |
| `locales.<lang>.program`, `.date`, `.location` | string | không | Giá trị trống được dự phòng âm thầm khi hiển thị |
| `locales.<lang>.short_title` | string | không | Cảnh báo khi quá 50 ký tự (locale chính) |
| `locales.<lang>.keywords` | string[] | không | Cảnh báo khi đã đặt nhưng ngoài 3-5 (locale chính); trống thì không cảnh báo |
| `locales.<lang>.abbreviations` | [string, string][] | không | Các cặp hiển thị theo đúng thứ tự liệt kê |

Quản lý tập con định danh và preset bằng `ctu-thesis configure` (wizard hoặc flags); sửa trực tiếp `thesis.toml` cho `running_title`, `university.*` và mọi trường `locales.*` vì chúng không có cờ CLI. Không bao giờ sửa tay lớp cấu hình Typst đã sinh (`template/config.typ`).
