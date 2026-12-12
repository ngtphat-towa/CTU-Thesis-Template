# Xem trước

`ctu-thesis preview` khởi động `typst watch` cho bạn: PDF được biên dịch lại
mỗi khi lưu tệp. Nhấn Ctrl-C để dừng.

- Mỗi dự án chỉ chạy **một** preview (bảo vệ bởi
  `.ctu-thesis/preview.lock`); lần chạy thứ hai bị từ chối kèm PID đang chạy.
- Đầu ra mặc định là `output/thesis.pdf` (`--output` để đổi).
- Thiếu Typst sẽ nhận hướng dẫn setup thay vì lỗi thô.

Kết hợp với `ctu-thesis check` trước khi build PDF cuối: xem [Kiểm tra](validation.md).
