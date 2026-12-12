# Tạo luận văn đầu tiên

1. **Cài đặt** CLI và chạy `ctu-thesis setup` (xem
   [Cài đặt](installation.md) và [Thiết lập môi trường](environment-setup.md)).
2. **Tạo** dự án: `ctu-thesis new my-thesis` (wizard) hoặc bằng flags.
3. **Cấu hình** thông tin: `ctu-thesis configure` ghi `thesis.toml`,
   tệp duy nhất bạn cần cho họ tên, MSSV, lớp, đề tài, ngôn ngữ, năm học và GVHD.
4. **Kiểm tra khung:** trên khung mới tinh, `ctu-thesis check` phải đạt,
   ngoại trừ cảnh báo tóm tắt còn là văn bản mẫu (các cảnh báo khác xuất hiện
   nếu bạn xóa các trường thiết yếu như GVHD hay degree của locale chính).
5. **Viết** trong `chapters/` (thay văn bản mẫu), thêm hình vào
   `images/`, tài liệu tham khảo vào `backmatter/bibliography.bib`.
6. **Xem trước + build:** `ctu-thesis preview` khi viết,
   `ctu-thesis build` để có PDF cuối trong `output/`.

Hướng dẫn đầy đủ: [Luận văn đầu tiên của bạn](../tutorials/first-thesis.md).

Lưu ý: đầu ra của CLI (wizard, `check`, `locale`) hiện bằng tiếng Anh; tài liệu song ngữ nhưng các lệnh vẫn in tiếng Anh.
