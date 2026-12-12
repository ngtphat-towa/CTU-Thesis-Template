# Cập nhật CLI

## updating

Cập nhật là gì: `ctu-thesis update` kiểm tra GitHub Releases và cài bản binary mới hơn đè lên bản hiện tại, xác minh SHA256SUMS trước khi thay thế.
Khi nào dùng: khi `ctu-thesis update --check` báo có bản mới, hoặc khi bạn chủ ý muốn một bản cũ hơn cụ thể (hạ cấp phiên bản).
Cách làm: chạy `ctu-thesis update --check` để xem tình trạng, rồi `ctu-thesis update` để cài; dùng `--no-input` để bỏ qua xác nhận, `--version 0.1.0` cho một bản phát hành cụ thể, hoặc `--force` để cài lại cùng phiên bản.
Lỗi thường gặp: tưởng cập nhật sẽ sửa tệp luận văn, thực tế cập nhật chỉ thay binary ctu-thesis; không bao giờ động vào tệp dự án.
Cách sửa: nếu tải xuống sai checksum, cập nhật hủy bỏ và binary hiện tại giữ nguyên; chạy lại khi mạng ổn định.
