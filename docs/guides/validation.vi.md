# Kiểm tra

## validation

Kiểm tra là gì: `ctu-thesis check` xem xét dự án và báo lỗi bằng các dòng PASS, WARN hoặc FAIL, kèm gợi ý sửa cho từng dòng.
Khi nào dùng: sau khi cấu hình, sau khi thêm tham khảo hay hình, và luôn luôn trước khi biên dịch.
Cách làm: chạy `ctu-thesis check` (thêm `--strict` để coi cảnh báo là lỗi).
Lỗi thường gặp: bỏ qua các dòng WARN vì tệp PDF vẫn biên dịch được.
Cách sửa: làm theo gợi ý của từng dòng, sửa nguyên nhân, và chạy lại `ctu-thesis check` cho đến khi đạt.
