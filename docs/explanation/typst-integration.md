# Tích hợp Typst

- Sinh viên sửa `thesis.toml`; Typst đọc bằng `toml("../thesis.toml")`
  từ `template/config.typ` (đã kiểm chứng trên Typst 0.12.0: nạp từ thư mục con,
  UTF-8 tiếng Việt, dấu ngoặc kép thoát, chuyển đổi đơn vị `x * 1cm`) [7].
- `config.typ` tổng hợp hợp đồng `info.en`/`info.vi` + `settings` cũ với
  dự phòng theo locale cho các trường locale đã liệt kê, nên các tệp mẫu
  hiện có không cần đổi. Các trường định danh cốt lõi (họ tên/MSSV sinh
  viên, giảng viên hướng dẫn, đề tài) vẫn là yêu cầu cứng. `check` của Go
  chỉ cảnh báo ở bốn điều kiện của locale chính (thiếu degree/major,
  tiêu đề ngắn quá 50 ký tự, số từ khóa ngoài 3-5); thiếu sót ở locale phụ
  được dự phòng âm thầm thay vì cảnh báo.
- CLI không bao giờ tạo mã Typst từ chuỗi Go. `build` kiểm tra cấu hình
  trước, rồi chạy Typst như tiến trình con trong thư mục dự án. `preview`
  thay vào đó chạy `typst watch` sau một khóa tệp PID (chỉ một tiến trình,
  không qua cổng cấu hình). Cả hai ghi vào `output/thesis.pdf` theo mặc
  định, đổi được bằng `--output` (đường dẫn tuyệt đối được phép).
- Typst tối thiểu được hỗ trợ: **0.12.0**, do `doctor`/`setup` thực thi.
  `build`, `preview` và bước biên dịch của `check` chỉ kiểm tra có Typst;
  Typst cũ trên PATH sẽ được thử và thất bại lúc biên dịch.

!!! note
    Cổng phiên bản nằm ở chẩn đoán (`doctor`/`setup`), không nằm trên đường
    build. Nếu build lỗi vì phiên bản Typst, hãy chạy `ctu-thesis doctor`
    trước. Xem thêm [Danh mục tham chiếu](../reference/references.md).

Xem [Thiết kế cấu hình](configuration-design.md) và
[Quy tắc định dạng](../reference/formatting-rules.md).
