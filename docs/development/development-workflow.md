# Quy trình phát triển

1. Tạo nhánh từ `dev`: `git checkout -b feature/<name> dev`.
2. Triển khai từng bước nhỏ; chạy `task ci` trước khi push.
3. Mở PR nhắm tới `dev`. Các job CI khớp với đường dẫn đã thay đổi phải đạt
   (PR chỉ tài liệu chỉ chạy workflow Docs trên ubuntu; PR mã chạy ma trận
   ubuntu/windows/macos).
4. Maintainer review; merge vào `dev` (không bao giờ force-push).
5. PR khuyến mãi `dev → main` mang thay đổi đã kiểm chứng lên production:
   tài liệu được deploy và tag release chỉ đến từ `main`.

Gắn nhãn mỗi PR (feat/fix/docs/…); ghi chú phát hành được nhóm theo các nhãn đó.
Thay đổi CLI phải cập nhật tài liệu tham chiếu CLI + nội dung hướng dẫn trong cùng PR;
thay đổi schema phải cập nhật tham chiếu cấu hình.
