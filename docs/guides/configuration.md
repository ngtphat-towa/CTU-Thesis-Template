# Cấu hình

`thesis.toml` là tệp duy nhất sinh viên sửa để khai báo thông tin. Nên dùng wizard: `ctu-thesis configure`.

## Cấu hình

Cấu hình là gì: `thesis.toml` ở thư mục gốc chứa họ tên và mã số sinh viên, lớp, giảng viên hướng dẫn, đề tài luận văn, năm học, trường và khoa, ngôn ngữ (`en` hoặc `vi`) và các lựa chọn định dạng của bạn.
Khi nào dùng: lúc bắt đầu, và mỗi khi một thông tin đó thay đổi.
Cách làm: chạy `ctu-thesis configure` và trả lời các câu hỏi (wizard hỏi thông tin sinh viên, đề tài, ngôn ngữ, năm học và giảng viên; lựa chọn preset và phông chữ đặt bằng cờ `configure` như `--ruleset`, `--citation-style`, `--font-size`, `--leading-cm`, hoặc trực tiếp trong TOML); bạn cũng có thể sửa `thesis.toml` trực tiếp bằng trình soạn thảo văn bản.
Lỗi thường gặp: sửa tên sinh viên trong `template/` hoặc trong tệp chương, lần biên dịch sau sẽ dùng `thesis.toml`.
Cách sửa: thay đổi giá trị bằng `ctu-thesis configure`, lưu lại, rồi chạy `ctu-thesis check`.

Tùy chọn định dạng: `thesis.toml` `[format]` cũng nhận `font_size_pt` (9-16, mặc định 13) và `leading_cm` (0-0,6, mặc định 0,25) cho cỡ chữ thân bài và giãn dòng. Đặt bằng `ctu-thesis configure --font-size 14 --leading-cm 0.3` hoặc sửa trực tiếp TOML; giá trị ngoài khoảng bị `ctu-thesis check` từ chối. Lưu ý dấu `0`: CLI coi `0` là “chưa đặt” (nên không đặt được đúng `0` qua cờ), còn trong TOML hãy bỏ qua khóa để lấy mặc định thay vì ghi `0` vì Typst sẽ đọc nguyên giá trị đó. Giá trị ngoài khoảng bị chặn ở ba cửa: `configure` từ chối lưu, `build` từ chối biên dịch, và `check` báo cáo. Định nghĩa preset (`ruleset`, `citation_style`, `running_title`) do người bảo trì mẫu quản lý; việc chọn preset là của bạn (cờ `--ruleset`/`--citation-style` hoặc TOML; `running_title` chỉ đặt trong TOML).
