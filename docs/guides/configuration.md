# Cấu hình

`thesis.toml` là tệp duy nhất sinh viên sửa để khai báo thông tin. Nên dùng wizard: `ctu-thesis configure`.

## configuration

Cấu hình là gì: `thesis.toml` ở thư mục gốc chứa họ tên, mã số sinh viên, giảng viên hướng dẫn, tiêu đề khóa luận và ngôn ngữ (`en` hoặc `vi`) của bạn.
Khi nào dùng: lúc bắt đầu, và mỗi khi một thông tin đó thay đổi.
Cách làm: chạy `ctu-thesis configure` và trả lời các câu hỏi; bạn cũng có thể sửa `thesis.toml` trực tiếp bằng trình soạn thảo văn bản.
Lỗi thường gặp: sửa tên sinh viên trong `template/` hoặc trong tệp chương — lần biên dịch sau sẽ dùng `thesis.toml`.
Cách sửa: thay đổi giá trị bằng `ctu-thesis configure`, lưu lại, rồi chạy `ctu-thesis check`.
