# Quy tắc kiểm tra

`ctu-thesis check` chạy các bộ kiểm tra độc lập. Mức độ: **error** (không đạt),
**warning** (chỉ không đạt khi `--strict`), **info**.

| Quy tắc | Mức độ | Ý nghĩa |
|---|---|---|
| `structure.missing` | error | Thiếu đường dẫn bắt buộc |
| `structure.include.missing` | error | Tệp được `#include` không tồn tại |
| `config.parse` | error | Không phân tích được `thesis.toml` |
| `config.schema.unsupported` | error | `schema_version` != 1 |
| `config.thesis.title.required` | error | Đề tài trống |
| `config.thesis.language.invalid` | error | Ngôn ngữ không phải `en`/`vi` |
| `config.student.name.required` | error | Họ tên sinh viên trống |
| `config.student.id.required` | error | MSSV trống |
| `config.format.ruleset.invalid` | error | Preset quy tắc không xác định |
| `config.format.citation_style.invalid` | error | Kiểu trích dẫn không phải `ieee`/`apa` |
| `config.advisor.name.empty` | warning | Tên GVHD trống |
| `config.locale.degree.missing` / `.major.missing` | warning | Trường ngôn ngữ chính trống |
| `config.locale.short_title.long` | warning | Tiêu đề ngắn > 50 ký tự |
| `config.locale.keywords.count` | warning | Số từ khóa ngoài 3–5 |
| `content.abstract.placeholder` | warning | Tóm tắt còn văn bản mẫu |
| `content.abstract.wordcount` | warning | Tóm tắt ngoài 200–350 từ |
| `references.citation.missing` | error | `@key` không có mục BibTeX |
| `references.bibliography.unused` | info | Mục BibTeX không được trích |
| `resources.image.missing` | error | Tệp hình được tham chiếu không tồn tại |
| `formatting.ruleset.unknown` | error | Mẫu không có preset đã chọn |
| `compilation.failed` | error | Biên dịch Typst thất bại |
| `compilation.skipped` | info | Không có Typst — không kiểm tra biên dịch (KHÔNG CHẠY) |

Mỗi kết quả đều kèm gợi ý sửa (thường là một chủ đề `ctu-thesis guide …`).
Kiểm tra tự động không đảm bảo luận văn được chấp nhận — xem
[Hướng dẫn kiểm tra](../guides/validation.md).
