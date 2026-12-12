# Thiết lập môi trường

`ctu-thesis setup` chuẩn bị môi trường viết của bạn:

1. Nhận diện hệ điều hành/kiến trúc.
2. Kiểm tra Typst và phiên bản (yêu cầu ≥ 0.12.0).
3. Kiểm tra font Times New Roman (thiếu chỉ là cảnh báo).
4. Đề nghị cài Typst ở mức **người dùng** (vào `~/.local/bin`, không cần quyền
   quản trị) — chỉ khi bạn xác nhận rõ ràng. Không có gì được tải âm thầm.
   Với `--no-input`, setup chỉ kiểm tra và in hướng dẫn cài tay.

`ctu-thesis doctor` là bản chỉ-đọc: chẩn đoán, không sửa hệ thống.

Không có Typst tại máy? Dùng [Typst web app](https://typst.app/) như lựa chọn
thay thế. Lỗi font: xem [Font](../troubleshooting/fonts.md).
