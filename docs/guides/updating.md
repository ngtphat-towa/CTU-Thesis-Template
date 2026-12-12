# Cập nhật CLI

## Cập nhật

Cập nhật là gì: `ctu-thesis update` kiểm tra GitHub Releases và cài bản binary mới hơn đè lên bản hiện tại, xác minh SHA256SUMS trước khi thay thế.
Khi nào dùng: khi `ctu-thesis update --check` báo có bản mới, hoặc khi bạn chủ ý muốn quay về một phiên bản cũ hơn cụ thể (hạ cấp).
Cách làm: chạy `ctu-thesis update --check` để xem tình trạng, rồi `ctu-thesis update` để cài (trên terminal tương tác, lệnh hỏi xác nhận trước; `--no-input` bỏ qua bước đó, còn `--check` không bao giờ cài gì cả). Dùng `--version <phiên-bản-phát-hành>` cho một bản phát hành cụ thể đã công bố, hoặc `--force` để cài lại cùng phiên bản.
Lỗi thường gặp: tưởng cập nhật sẽ sửa tệp luận văn, thực tế cập nhật chỉ thay tệp thực thi ctu-thesis, không bao giờ động vào tệp dự án. Binary cũ hơn v0.3.0 chưa có lệnh `update`; hãy nâng cấp chúng bằng cách chạy lại lệnh cài đặt, lệnh này tự phát hiện phiên bản đã cài. Nâng cấp mẫu chưa khả dụng (`ctu-thesis template upgrade` từ chối và không thay đổi gì; dùng `template status` để xem phiên bản của bạn), còn Typst được quản lý riêng qua `setup`/`doctor`.
Cách sửa: nếu tải xuống sai checksum, cập nhật hủy bỏ và binary hiện tại giữ nguyên; chạy lại khi mạng ổn định.
