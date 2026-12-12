# Quản lý phiên bản

Bốn phiên bản độc lập — không bao giờ trộn lẫn:

| Phiên bản | Ý nghĩa | Nguồn |
|---|---|---|
| Phiên bản CLI | Bản phát hành binary `ctu-thesis` | Git tag qua GoReleaser ldflags |
| Phiên bản mẫu | Bản sửa của cây Typst nhúng | Đóng dấu vào dự án (`.ctu-thesis/template-version`) |
| Schema cấu hình | `schema_version` trong `thesis.toml` | hiện tại `1` |
| Bộ quy tắc học thuật | Bản sửa của preset định dạng | `ctu-primary/1` |

`ctu-thesis version` in cả bốn. `ctu-thesis template status` so sánh phiên bản
mẫu trong dự án với bản đóng gói và liệt kê thay đổi — **không bao giờ** sửa tệp
trong phiên bản này. Khi có nâng cấp mẫu, hệ thống sẽ sao lưu trước, tách tệp
của mẫu khỏi tệp của sinh viên và hiển thị xung đột để xử lý thủ công.

Dự án được tạo sẽ ghi phiên bản mẫu lúc tạo; CLI mới hơn không bao giờ âm thầm
viết lại luận văn của sinh viên.
