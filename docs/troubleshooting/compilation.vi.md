# Vấn đề biên dịch

`ctu-thesis check` gồm bước biên dịch khi có Typst; lỗi sẽ hiện các lỗi Typst
đầu tiên kèm gợi ý `guide compilation-errors`.

Nguyên nhân thường gặp:

- **Thiếu Typst hoặc < 0.12.0** — `ctu-thesis doctor`, rồi xem
  [Thiết lập môi trường](../getting-started/environment-setup.md).
- **Sai `#include`** — `structure.include.missing` trong `check` nêu tên tệp.
- **Thiếu hình** — `resources.image.missing`; sửa đường dẫn tương đối.
- **Trích dẫn chưa giải quyết** — biên dịch có thể vẫn thành công, nhưng `check`
  báo `references.citation.missing`. Xem [Tham khảo](references.md).
- **Cảnh báo font** (`unknown font family`) chỉ là cảnh báo, không phải lỗi.
  Xem [Font](fonts.md).

Gỡ lỗi thô (nâng cao): `typst compile main.typ out.pdf` tại thư mục gốc dự án.
