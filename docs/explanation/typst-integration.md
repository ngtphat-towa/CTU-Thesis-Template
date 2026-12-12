# Tích hợp Typst

- Sinh viên sửa `thesis.toml`; Typst đọc bằng `toml("../thesis.toml")`
  từ `template/config.typ` (đã kiểm chứng trên Typst 0.12.0: nạp từ thư mục con,
  UTF-8 tiếng Việt, dấu ngoặc kép thoát, chuyển đổi đơn vị `x * 1cm`).
- `config.typ` tổng hợp hợp đồng `info.en`/`info.vi` + `settings` cũ với
  dự phòng theo locale, nên các tệp mẫu hiện có không cần đổi và trường
  locale thiếu sẽ thành cảnh báo của `check` thay vì lỗi biên dịch.
- CLI không bao giờ tạo mã Typst từ chuỗi Go. `build`/`preview` chạy Typst
  như tiến trình con với thư mục làm việc tương đối theo dự án;
  đầu ra nằm trong `output/` (mặc định `output/thesis.pdf`).
- Typst tối thiểu được hỗ trợ: **0.12.0** (kiểm tra bởi `doctor`/`setup`).

Xem [Thiết kế cấu hình](configuration-design.md) và
[Quy tắc định dạng](../reference/formatting-rules.md).
