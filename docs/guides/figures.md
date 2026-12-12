# Hình

## Hình

Hình là gì: hình là ảnh kèm chú thích, đặt tại chỗ mà văn bản của bạn nhắc đến.
Khi nào dùng: cho sơ đồ, ảnh chụp màn hình, biểu đồ và ảnh trong khóa luận.
Cách làm: chép ảnh vào `images/`, rồi viết `#figure(image("../../../images/my-chart.png", width: 80%), caption: [Biểu đồ của tôi]) <fig-bieudo>` từ một tệp lá như `chapters/part2/chapter1/01-background-intro.typ` (đường dẫn ảnh tính tương đối theo tệp chứa nó, nên chỉnh độ sâu `../` theo vị trí của bạn), và nhắc đến nó trong văn bản bằng `@fig-bieudo`.
Lỗi thường gặp: sai đường dẫn tệp khiến quá trình biên dịch dừng, hoặc ảnh không có chú thích hay nhãn.
Cách sửa: kiểm tra tên tệp và độ sâu tương đối khớp chính xác, và đặt chú thích kèm nhãn `<fig-...>` cho mọi hình.
