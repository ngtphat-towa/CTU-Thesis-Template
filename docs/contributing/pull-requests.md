# Pull request

1. Fork + tạo nhánh từ `dev`: `git checkout -b feature/<name> dev`.
2. Triển khai với `task ci` xanh ở mỗi bước (thay đổi mẫu:
   `task template:verify` cho bản biên dịch en/vi; tài liệu:
   `task docs:check`). Commit bằng Conventional Commits và gắn nhãn PR tương ứng.
3. Push và mở PR nhắm tới `dev` kèm tóm tắt, bằng chứng kiểm thử và
   ảnh chụp cho thay đổi UI/tài liệu.
4. CI phải đạt trên ubuntu/windows/macos. PR tài liệu chỉ kiểm tra, **không bao giờ deploy**.
5. Maintainer review → merge (không force-push). Khuyến mãi `dev → main` là
   PR riêng của maintainer; tài liệu/release production chỉ deploy từ `main`.
