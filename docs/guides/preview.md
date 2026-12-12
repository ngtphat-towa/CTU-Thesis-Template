# Xem trước

`ctu-thesis preview` biên dịch lại mỗi khi lưu tệp. Xem thêm [Kiểm tra](validation.md).

## Xem trước

Xem trước là gì: `ctu-thesis preview` chạy Typst ở chế độ theo dõi, biên dịch lại PDF mỗi khi bạn lưu tệp.
Khi nào dùng: trong lúc viết, để thấy ngay thay đổi về bố cục, đánh số và chú thích.
Cách làm: chạy `ctu-thesis preview` ở gốc dự án (tùy chọn `--dir <đường dẫn>` và `--output <đường dẫn>`), sửa tệp, và nhấn Ctrl-C để dừng. Mỗi dự án chỉ chạy một phiên xem trước (bảo vệ bởi `.ctu-thesis/preview.lock`); khóa cũ tự được thay thế trừ trên Windows, nơi khóa sót phải xóa bằng tay.
Lỗi thường gặp: khởi động thêm một phiên xem trước thay vì nhìn vào phiên đang chạy, hoặc tưởng preview kiểm tra cấu hình (nó không làm vậy; đó là việc của `ctu-thesis check`).
Cách sửa: dừng tiến trình thừa, và chạy `ctu-thesis check` trước khi build PDF cuối cùng.
