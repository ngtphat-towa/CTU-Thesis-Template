# Xuất PDF và nộp luận văn

Tạo PDF cuối cùng và chuẩn bị bản nộp.

## Xuất tệp PDF

Xuất tệp PDF là gì: xuất tệp PDF là tạo tệp PDF cuối cùng bạn nộp.
Khi nào dùng: khi `ctu-thesis check` đã đạt và giảng viên hài lòng với nội dung.
Cách làm: chạy `ctu-thesis build` (tùy chọn `--dir`, `--output`); tài liệu hoàn chỉnh sẽ xuất hiện tại `output/thesis.pdf`. Lưu ý `build` chỉ kiểm tra lại cấu hình và biên dịch; nó không thực thi một lần `ctu-thesis check` đầy đủ đạt yêu cầu, nên hãy chạy `check` (lý tưởng là `--strict`) trước.
Lỗi thường gặp: nộp tệp PDF cũ từ lần biên dịch trước, hoặc tệp bạn đã tự đổi tên.
Cách sửa: biên dịch lại bằng `ctu-thesis build` và mở `output/thesis.pdf` để xác nhận đó là bản mới nhất.

## Nộp luận văn

Nộp luận văn là gì: nộp luận văn là nộp tệp PDF hoàn chỉnh theo cách khoa yêu cầu.
Khi nào dùng: ở bước cuối cùng, sau khi giảng viên phê duyệt bản cuối.
Cách làm: chạy `ctu-thesis check`, rồi `ctu-thesis build`, và nộp `output/thesis.pdf` tạo ra theo hướng dẫn.
Lỗi thường gặp: cho rằng định dạng sẵn mặc định khớp với khoa của bạn, quy định thay đổi theo khoa và giảng viên.
Cách sửa: xác nhận định dạng và tên tệp yêu cầu với giảng viên trước; kiểm tra không bao giờ bảo đảm được chấp nhận.
