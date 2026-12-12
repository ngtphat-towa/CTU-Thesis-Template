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
keywords = ["từ khóa 1", "từ khóa 2"]
abbreviations = [["API", "Giao diện lập trình ứng dụng"]]
```

## Trường dữ liệu

| Trường | Kiểu | Bắt buộc | Ghi chú |
|---|---|---|---|
| `schema_version` | int | có (=1) | Phiên bản không được hỗ trợ bị `check` từ chối |
| `thesis.title` | string | có | |
| `thesis.language` | `en`/`vi` | có | Ngôn ngữ chính |
| `student.name`, `student.student_id` | string | có | |
| `format.ruleset` | `ctu-primary`/`ctu-legacy` | không | Preset của người bảo trì mẫu |
| `format.citation_style` | `ieee`/`apa` | không | Đơn vị đào tạo lựa chọn; không phải quy định bắt buộc |
| `format.running_title` | bool | không | Đầu trang chạy tiêu đề ngắn (mặc định `false`) |
| `format.font_size_pt` | number | không | Cỡ chữ thân bài (pt), 9-16 (mặc định 13) |
| `format.leading_cm` | number | không | Giãn cách dòng cộng thêm (cm), 0-0,6 (mặc định 0,25, khoảng 1,2 ở 13pt) |
| `locales.<lang>.*` | table | khuyến nghị đủ ở ngôn ngữ chính | Thiếu trường ngôn ngữ chính → cảnh báo; ngôn ngữ phụ được dự phòng khi hiển thị |

Quản lý bằng `ctu-thesis configure`, không sửa cấu hình Typst bằng tay.
