# Thiết kế cấu hình

Ba lớp, ba chủ sở hữu:

| Lớp | Vị trí | Chủ sở hữu |
|---|---|---|
| Metadata luận văn | `thesis.toml` (dự án) | Sinh viên |
| Tùy chọn CLI | Thư mục cấu hình hệ điều hành | Sinh viên (theo người dùng) |
| Quy tắc định dạng học thuật | Preset nhúng trong `template/config.typ` | Người bảo trì mẫu |

Quy tắc thiết kế:

- `thesis.toml` chứa định danh + lựa chọn preset, **không** chứa giá trị đo
  thô (không có scalar lề/font) — preset giữ quy tắc học thuật nhất quán và có phiên bản.
- Cả hai bảng locale luôn tồn tại; lớp tổng hợp Typst dự phòng theo từng trường,
  trong khi `check` của Go báo các thiếu sót ở locale chính thành cảnh báo.
- Lưu là nguyên tử (temp + rename) và xác định; `configure` kiểm tra trước khi ghi
  và không chạm tệp khi có lỗi.
- Thay đổi schema trong v1 chỉ bổ sung; thay đổi phá vỡ sẽ tăng `schema_version`
  kèm đường dẫn migration (xem [Quản lý phiên bản](versioning.md)).

Tham chiếu trường: [Schema cấu hình](../reference/configuration-schema.md).
