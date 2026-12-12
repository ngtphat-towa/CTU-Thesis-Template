# Viết chương đầu tiên

Các chương nằm trong `chapters/`. Mẫu có cấu trúc ba phần (giới thiệu, nội dung
chính, kết luận) với văn bản mẫu để bạn thay thế.

- Bắt đầu từ các tệp trong `chapters/part1/` cho phần giới thiệu. Giữ nguyên
  cấp tiêu đề sẵn có: các mục Phần 1 bắt đầu bằng `==`, còn các chương Phần 2
  là tiêu đề `= CHAPTER 1: ...` viết tay trong bản mẫu (hãy sửa các tiêu đề
  đó tại chỗ). Đánh số (ví dụ `1.1`, `2.1.1`) tự động trong thân chính.
- Tệp lá mới chỉ xuất hiện khi tệp chứa của nó `#include` đến nó
  (`chapters/part1-introduction.typ` cho Phần 1; các tệp chứa chương Phần 2
  sâu thêm một cấp).
- Mỗi hình/bảng cần chú thích và nhãn (`<fig-…>`, `<tab-…>`),
  được nhắc trong văn bản bằng `@fig-…` hoặc `@tab-…`. Xem [Hình](../guides/figures.md) và
  [Bảng](../guides/tables.md).
- Trích dẫn nguồn bằng `@key` từ `backmatter/bibliography.bib`.
  Xem [Trích dẫn](../guides/citations.md).

Hãy để `ctu-thesis preview` chạy trong khi viết.
