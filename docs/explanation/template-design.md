# Thiết kế mẫu

Quyền sở hữu được tách để bảo vệ quy tắc học thuật khỏi sửa đổi vô ý:

| Khu vực | Chủ sở hữu |
|---|---|
| `template/` (kiểu, i18n, loader cấu hình), wiring trong `main.typ` | Người bảo trì mẫu |
| `thesis.toml`, `chapters/**`, các đoạn văn bản trong `frontmatter/abstract*.typ` và `frontmatter/commitment.typ` (nội dung bạn sửa tại chỗ), `backmatter/bibliography.bib`, `images/**` | Sinh viên |

Các hành vi được giữ nguyên (không "dọn dẹp" khi chưa biên dịch lại và kiểm tra mục lục PDF):

- Bộ đếm quản lý tay trong `main.typ`: phần đầu số La Mã → thân số Ả Rập,
  cơ chế `part-heading`, đánh số phụ lục `"A.1"`.
- Thứ tự phần đầu và quyền sở hữu ngắt trang.
- Đánh số hình/bảng theo chương bằng cách reset bộ đếm theo đề mục.

Preset định dạng (`ctu-primary`, `ctu-legacy`) nằm trong `config.typ`:
lề và bộ quy tắc chỉ chọn theo preset, còn `font_size_pt` và `leading_cm`
là tùy chọn sinh viên trong biên độ cho phép (xem
[Schema cấu hình](../reference/configuration-schema.md)). Xem
[Nghiên cứu chuẩn ĐHCT](ctu-standard-research.md) về cơ sở bằng chứng,
bao gồm lý do vì sao văn bản 4125/QĐ-ĐHCT trước đây không thể xác minh.
