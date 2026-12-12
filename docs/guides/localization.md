# Bản địa hóa: đổi ngôn ngữ dự án

## Bản địa hóa

Bản địa hóa là gì: ngôn ngữ của dự án nằm trong `thesis.toml` (`thesis.language`, "en" hoặc "vi") và điều khiển chú thích, tiêu đề, trang đầu khi build.
Khi nào dùng: khi bạn chuyển qua lại giữa viết tiếng Anh và tiếng Việt, hoặc bàn giao dự án cho cộng tác viên dùng ngôn ngữ còn lại.
Cách làm: chạy `ctu-thesis locale` để xem thiết lập hiện tại, `ctu-thesis locale set vi` (hoặc `en`, thêm `--dir <đường dẫn>` khi ở ngoài gốc dự án) để thay đổi nguyên tử trong thesis.toml, rồi build lại bằng `ctu-thesis build`. Chỉ các chuỗi mẫu sinh ra (chú thích, nhãn trang đầu) đổi ngôn ngữ; tiêu đề và nội dung chương bạn viết giữ nguyên như đã viết.
Lỗi thường gặp: sửa trực tiếp tệp Typst để đổi ngôn ngữ, thay vì thiết lập duy nhất trong thesis.toml.
Cách sửa: đặt ngôn ngữ bằng lệnh locale; trường locale trống được dự phòng sang locale chính khi hiển thị (trường trống ngay ở locale chính vẫn trống), và `ctu-thesis check` báo các thiếu sót của locale chính (degree, major, độ dài tiêu đề ngắn, số từ khóa).
