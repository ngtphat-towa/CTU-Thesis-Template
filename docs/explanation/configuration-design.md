# Thiết kế cấu hình

Hai lớp, cộng với môi trường máy chủ:

| Lớp | Vị trí | Chủ sở hữu |
|---|---|---|
| Metadata và tùy chọn luận văn | `thesis.toml` (dự án) | Sinh viên |
| Quy tắc định dạng học thuật | Preset nhúng trong `template/config.typ` | Người bảo trì mẫu |

Phiên bản v1 không có lớp cấu hình theo người dùng ở thư mục cấu hình hệ
điều hành: mọi tùy chọn của sinh viên đều nằm trong `thesis.toml` của dự
án. Vị trí cấp máy chủ duy nhất liên quan là nơi `setup` cài đặt chính
Typst (môi trường, không phải cấu hình).

Quy tắc thiết kế:

- `thesis.toml` chứa định danh + lựa chọn preset. Lề không có trường đo do
  sinh viên đặt (chỉ theo preset), nhưng tồn tại hai tùy chọn đo có biên độ:
  `font_size_pt` (9-16) và `leading_cm` (0-0,6). Preset giữ quy tắc học
  thuật nhất quán và có phiên bản.
- Dự án được tạo luôn có đủ cả hai bảng locale; tệp sửa tay có thể thiếu
  bảng và lớp tổng hợp Typst vẫn chịu được nhờ dự phòng theo từng trường.
  `check` của Go chỉ cảnh báo các thiếu sót nó kiểm tra ở locale chính
  (degree/major trống, tiêu đề ngắn quá 50 ký tự, số từ khóa).
- Lưu là nguyên tử (temp + rename) và xác định; `configure` kiểm tra trước khi ghi
  và không chạm tệp khi có lỗi.
- Thay đổi schema trong v1 chỉ bổ sung. Thay đổi phá vỡ sẽ tăng
  `schema_version`; v1 chưa triển khai đường dẫn migration (phiên bản không
  được hỗ trợ bị `check` từ chối). Xem [Quản lý phiên bản](versioning.md).

Tham chiếu trường: [Schema cấu hình](../reference/configuration-schema.md).
