# Quản lý dự án

Tổ chức của một dự án luận văn ĐHCT và vị trí của từng thành phần.

## start

Bắt đầu là gì: những bước đầu tiên sau khi tạo dự án khóa luận. Tên, tiêu đề và ngôn ngữ của bạn nằm trong `thesis.toml`, không nằm trong các tệp mẫu.
Khi nào dùng: ngay sau `ctu-thesis new`, trước khi viết bất kỳ chương nào.
Cách làm: chạy `ctu-thesis configure` để điền thông tin của bạn, rồi `ctu-thesis preview` để xem tài liệu trong lúc viết.
Lỗi thường gặp: sửa các tệp trong `template/` — đó là tệp kiểu dùng chung, không phải nội dung của bạn.
Cách sửa: hoàn tác các sửa đổi đó và nhập mọi thông tin cá nhân qua `ctu-thesis configure`.

## project-structure

Cấu trúc dự án là gì: các thư mục trong dự án: `chapters/` (phần bạn viết), `frontmatter/` (trang bìa và tóm tắt), `backmatter/` (danh mục tài liệu tham khảo), `images/` (hình ảnh) và `template/` (kiểu dùng chung).
Khi nào dùng: mỗi khi bạn không tìm được nơi đặt một phần nội dung.
Cách làm: viết nội dung chương trong `chapters/`, đặt hình trong `images/`, và để tài liệu tham khảo trong `backmatter/bibliography.bib`.
Lỗi thường gặp: tự tạo thư mục mới hoặc di chuyển tệp — mẫu yêu cầu giữ nguyên bố cục sẵn có.
Cách sửa: đặt lại từng mục vào thư mục ở trên và giữ nguyên tên tệp đã cho.
