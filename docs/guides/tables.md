# Bảng

## Bảng

Bảng là gì: bảng trình bày dữ liệu theo hàng và cột, với chú thích ở phía trên.
Khi nào dùng: để so sánh số liệu, tính năng hoặc kết quả khảo sát.
Cách làm: viết `#figure(table(columns: 2, [*Mục*], [*Giá trị*], [Cà phê], [10]), caption: [Kết quả]) <tab-bangcuatoi>` và nhắc đến nó trong văn bản bằng `@tab-bangcuatoi` (ô tiêu đề in đậm theo quy ước của các bảng mẫu).
Lỗi thường gặp: quên dấu phẩy hoặc dấu ngoặc đóng, hoặc tổng số ô không phải bội số của `columns` (bảng Typst là luồng ô phẳng, không có cú pháp hàng, chỉ hàng cuối được thiếu ô).
Cách sửa: đếm lại tổng số ô theo số cột, rồi chạy lại `ctu-thesis check`.
