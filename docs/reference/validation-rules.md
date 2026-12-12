# Quy tắc kiểm tra

`ctu-thesis check` chạy các bộ kiểm tra độc lập. Mức độ: **error** (không đạt),
**warning** (chỉ không đạt khi `--strict`), **info**.

| Quy tắc | Mức độ | Ý nghĩa |
|---|---|---|
| `structure.missing` | error | Thiếu đường dẫn bắt buộc |
| `structure.include.missing` | error | Tệp được `#include` không tồn tại |
| `config.parse` | error | Không đọc/phân tích được `thesis.toml` (tệp thiếu cũng vào đây, kèm `structure.missing`) |
| `config.schema.unsupported` | error | `schema_version` != 1 |
| `config.thesis.title.required` | error | Đề tài trống |
| `config.thesis.language.invalid` | error | Ngôn ngữ không phải `en`/`vi` |
| `config.student.name.required` | error | Họ tên sinh viên trống |
| `config.student.id.required` | error | MSSV trống |
| `config.format.ruleset.invalid` | error | Preset quy tắc không xác định |
| `config.format.citation_style.invalid` | error | Kiểu trích dẫn không phải `ieee`/`apa` |
| `config.format.font_size.invalid` | error | `font_size_pt` ngoài 9-16 (0 = mặc định mẫu 13) |
| `config.format.leading_cm.invalid` | error | `leading_cm` ngoài 0-0,6 (0 = mặc định mẫu 0,25) |
| `config.advisor.name.empty` | warning | Tên GVHD trống |
| `config.locale.degree.missing` / `.major.missing` | warning | Trường ngôn ngữ chính trống |
| `config.locale.short_title.long` | warning | Tiêu đề ngắn > 50 ký tự |
| `config.locale.keywords.count` | warning | Từ khóa locale chính đã đặt nhưng ngoài 3-5 (danh sách trống không cảnh báo) |
| `content.abstract.placeholder` | warning | Tóm tắt chính (`frontmatter/abstract.typ`) còn văn bản mẫu; tóm tắt ngôn ngữ thứ hai không được kiểm tra |
| `content.abstract.wordcount` | warning | Tóm tắt chính ngoài 200-350 từ (nhánh placeholder trả về trước; đếm từ heuristic trên các dòng văn xuôi) |
| `references.citation.missing` | error | `@key` không có mục BibTeX |
| `references.bibliography.unused` | info | Mục BibTeX không được trích |
| `resources.image.missing` | error | Tệp hình được tham chiếu không tồn tại |
| `formatting.ruleset.unknown` | error | Không tìm thấy preset đã chọn trong `template/config.typ` bằng khớp chuỗi (ruleset rỗng không bao giờ kích hoạt; không đọc được tệp thì không có kết quả) |
| `compilation.failed` | error | Biên dịch Typst thất bại |
| `compilation.skipped` | info | Không có Typst, không kiểm tra biên dịch (KHÔNG CHẠY) |

Mỗi kết quả đều kèm gợi ý sửa (thường là một chủ đề `ctu-thesis guide …`).
Kiểm tra tự động không đảm bảo luận văn được chấp nhận, xem
[Hướng dẫn kiểm tra](../guides/validation.md).
