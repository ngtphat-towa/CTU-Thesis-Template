# Kiểm tra

## Kiểm tra

Kiểm tra là gì: `ctu-thesis check` xem xét dự án và báo cáo kết quả bằng các dòng PASS, WARN, FAIL hoặc INFO, kèm gợi ý sửa khi áp dụng được. Bảy nhóm kiểm tra chạy độc lập: cấu trúc (gồm cả đích `#include`), cấu hình, nội dung, tham khảo, tài nguyên, định dạng và biên dịch.
Khi nào dùng: sau khi cấu hình, sau khi thêm tham khảo hay hình, và luôn luôn trước khi biên dịch.
Cách làm: chạy `ctu-thesis check` (thêm `--strict` để coi cảnh báo là lỗi, `--dir <đường dẫn>` khi ngoài gốc dự án, hoặc `--no-compile` để bỏ qua bước biên dịch). Khi không có Typst trên PATH, bước biên dịch báo INFO (chưa chạy) thay vì thất bại.
Lỗi thường gặp: bỏ qua các dòng WARN vì tệp PDF vẫn biên dịch được.
Cách sửa: làm theo gợi ý của từng dòng, sửa nguyên nhân, và chạy lại `ctu-thesis check` cho đến khi đạt.

!!! warning
    Kiểm tra tự động không bảo đảm luận văn được chấp nhận. Luôn đối chiếu định dạng cuối cùng với GVHD; xem [Danh mục tham chiếu](../reference/references.md) về các nguồn của các quy tắc.
