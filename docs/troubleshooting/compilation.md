# Vấn đề biên dịch

`ctu-thesis check` chỉ gồm bước biên dịch khi tìm thấy binary `typst`.
Khi không có, nó báo `compilation.skipped` ở mức INFO (không phải lỗi, kể cả
dưới `--strict`). Bước này không bao giờ kiểm tra phiên bản Typst: Typst cũ
trên PATH sẽ được thử và thất bại lúc biên dịch với đầu ra thô của Typst (bị
cắt ngắn). Cổng ≥ 0.12.0 nằm ở khâu dò của `ctu-thesis doctor`/`setup`.

Nguyên nhân thường gặp:

- **Thiếu Typst hoặc < 0.12.0**, chạy `ctu-thesis doctor` để xem nhận định
  phiên bản, rồi xem [Thiết lập môi trường](../getting-started/environment-setup.md).
- **Sai `#include`**, `structure.include.missing` trong `check` nêu tên tệp.
- **Thiếu hình**, `resources.image.missing`; sửa đường dẫn tương đối.
- **Trích dẫn chưa giải quyết**, biên dịch có thể vẫn thành công, nhưng `check`
  báo `references.citation.missing`. Xem [Tham khảo](references.md).
- **Cảnh báo font** (`unknown font family`) chỉ là cảnh báo, không phải lỗi.
  Xem [Font](fonts.md).

Gỡ lỗi thô (nâng cao): `typst compile main.typ out.pdf` tại thư mục gốc dự án.
