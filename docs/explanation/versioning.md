# Quản lý phiên bản

Bốn phiên bản độc lập, không bao giờ trộn lẫn:

| Phiên bản | Ý nghĩa | Nguồn |
|---|---|---|
| Phiên bản CLI | Bản phát hành binary `ctu-thesis` | Git tag qua GoReleaser ldflags (chỉ đóng dấu biến này) |
| Phiên bản mẫu | Bản sửa của cây Typst nhúng | Đóng dấu vào dự án (`.ctu-thesis/template-version`) |
| Schema cấu hình | `schema_version` trong `thesis.toml` | hiện tại `1` |
| Bộ quy tắc học thuật | Bản sửa của preset định dạng | `ctu-primary/1` |

`ctu-thesis version` in cả bốn phiên bản **đóng gói trong binary** (CLI do
phát hành đóng dấu; mẫu, schema và quy tắc là hằng số trong mã nguồn).
Lệnh này không đọc dự án của bạn: phiên bản mẫu đã cài xem bằng
`ctu-thesis template status`, còn bộ quy tắc dự án đã chọn nằm ở
`format.ruleset` trong `thesis.toml`.

`template status` so sánh phiên bản mẫu đã ghi trong dự án với bản đóng gói
và liệt kê thay đổi đã biết cho bước chuyển đó (hiện chỉ liệt kê chi tiết
bước 1.0.0 lên 1.1.0; các bước khác trỏ tới changelog). Lệnh **không bao
giờ** sửa tệp. *Nâng cấp* mẫu chưa khả dụng: `template upgrade` từ chối
(exit 1), in thông báo không có gì bị sửa đổi, và dành cho migration
sao-lưu-trước/báo-cáo-xung-đột trong tương lai.

Dự án được tạo sẽ ghi phiên bản mẫu lúc tạo (`new` luôn ghi; `init` chỉ ghi
khi chưa có dấu); CLI mới hơn không bao giờ âm thầm viết lại luận văn của
sinh viên.
