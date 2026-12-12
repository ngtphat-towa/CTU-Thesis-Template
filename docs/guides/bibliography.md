# Tài liệu tham khảo

## bibliography

Danh mục tham khảo là gì: `backmatter/bibliography.bib` liệt kê mọi nguồn khóa luận trích dẫn, mỗi nguồn một mục.
Khi nào dùng: trước khi trích dẫn một nguồn lần đầu.
Cách làm: thêm các mục như `@article{smith2020, author = {Smith, Anna}, title = {A Study}, year = {2020}}`, rồi trích dẫn `@smith2020`.
Lỗi thường gặp: gõ sai khóa trích dẫn, hoặc mục bị trùng hay thiếu dấu ngoặc đóng.
Cách sửa: làm cho khóa trong mục `.bib` khớp chính xác với `@key` của bạn, rồi chạy `ctu-thesis check`.
