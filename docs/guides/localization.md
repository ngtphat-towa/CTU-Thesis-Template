# Bản địa hóa: đổi ngôn ngữ dự án

## localization

Bản địa hóa là gì: ngôn ngữ của dự án nằm trong `thesis.toml` (`thesis.language`, "en" hoặc "vi") và điều khiển chú thích, tiêu đề, trang đầu khi build.
Khi nào dùng: khi bạn chuyển qua lại giữa viết tiếng Anh và tiếng Việt, hoặc bàn giao dự án cho cộng tác viên dùng ngôn ngữ còn lại.
Cách làm: chạy `ctu-thesis locale` để xem thiết lập hiện tại, `ctu-thesis locale set vi` (hoặc `en`) để thay đổi nguyên tử trong thesis.toml, rồi build lại bằng `ctu-thesis build`.
Lỗi thường gặp: sửa trực tiếp tệp Typst để đổi ngôn ngữ, thay vì thiết lập duy nhất trong thesis.toml.
Cách sửa: đặt ngôn ngữ bằng lệnh locale; trường locale trống sẽ dự phòng sang locale còn lại thay vì làm hỏng biên dịch, và `ctu-thesis check` báo các thiếu sót.
