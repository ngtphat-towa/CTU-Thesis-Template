# Hướng dẫn đóng góp

Báo lỗi và đề xuất tính năng dùng issue template trong
`.github/ISSUE_TEMPLATE/`. Kiểm tra issue hiện có trước; kèm bước tái hiện
và ảnh chụp/log khi liên quan.

Trước khi mở PR:

- Tạo nhánh từ `dev` (`feature/<name>`).
- `task ci` xanh; thay đổi mẫu Typst cũng phải biên dịch được bằng tiếng Anh
  và tiếng Việt (`task template:verify`, Typst ≥ 0.12.0); thay đổi tài liệu
  cũng phải đạt `task docs:check`. Lệnh phát triển hữu ích: `task smoke`,
  `task --list`.
- Conventional Commit message (ghi chú phát hành được nhóm theo nhãn PR
  ánh xạ từ các tiền tố đó; giữ nhãn PR đồng bộ).
- Cập nhật tài liệu trong cùng PR với thay đổi CLI/schema/học thuật.
- Message commit theo Conventional Commits (ghi chú phát hành sinh từ đó).

Quy trình đầy đủ: [Pull request](pull-requests.md). Tiêu chuẩn:
[Tiêu chuẩn lập trình](coding-standards.md). Tệp `CONTRIBUTING.md` chuẩn
nằm ở thư mục gốc repository.
