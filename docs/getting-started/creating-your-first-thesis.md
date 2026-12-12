# Tạo luận văn đầu tiên

1. **Cài đặt** CLI và chạy `ctu-thesis setup` (xem
   [Cài đặt](installation.md) và [Thiết lập môi trường](environment-setup.md)).
2. **Tạo** dự án: `ctu-thesis new my-thesis` (wizard) hoặc bằng flags.
3. **Cấu hình** thông tin: `ctu-thesis configure` ghi `thesis.toml` —
   tệp duy nhất bạn cần cho họ tên/đề tài/GVHD/ngôn ngữ.
4. **Kiểm tra khung:** `ctu-thesis check` phải đạt, ngoại trừ cảnh báo
   tóm tắt còn là văn bản mẫu.
5. **Viết** trong `chapters/` (thay văn bản mẫu), thêm hình vào
   `images/`, tài liệu tham khảo vào `backmatter/bibliography.bib`.
6. **Xem trước + build:** `ctu-thesis preview` khi viết,
   `ctu-thesis build` để có PDF cuối trong `output/`.

Hướng dẫn đầy đủ: [Luận văn đầu tiên của bạn](../tutorials/first-thesis.md).
