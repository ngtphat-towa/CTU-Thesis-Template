# Thiết lập môi trường

`ctu-thesis setup` chuẩn bị môi trường soạn và biên dịch luận văn của bạn:

1. Nhận diện hệ điều hành/kiến trúc.
2. Kiểm tra Typst và phiên bản (yêu cầu ≥ 0.12.0).
3. Kiểm tra font Times New Roman (thiếu chỉ là cảnh báo).
4. Đề nghị cài Typst ở mức **người dùng** (vào `~/.local/bin` trên
   Linux/macOS, `~/bin` trên Windows; không cần quyền quản trị), chỉ khi bạn
   xác nhận rõ ràng trên terminal tương tác. Không có gì được tải âm thầm.
   Với `--no-input`, setup chỉ kiểm tra, in hướng dẫn cài tay và không thay
   đổi gì (môi trường chưa sẵn sàng sẽ thoát với mã khác không). Thiếu riêng
   phông chữ vẫn tính là sẵn sàng: chỉ sự hiện diện và phiên bản Typst mới
   quyết định sẵn sàng hay không.

`ctu-thesis doctor` là lệnh chẩn đoán chỉ-đọc: báo cáo cùng các kiểm tra và
thoát khác không khi Typst thiếu hoặc quá cũ, mà không sửa gì.

Không có Typst tại máy? Dùng [Typst web app](https://typst.app/) như lựa chọn
thay thế. Lỗi phông chữ: xem [Phông chữ](../troubleshooting/fonts.md).
