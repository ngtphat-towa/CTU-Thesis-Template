# Tài liệu tham khảo

## Tài liệu tham khảo

Danh mục tham khảo là gì: `backmatter/bibliography.bib` liệt kê mọi nguồn luận văn trích dẫn, mỗi nguồn một mục.
Khi nào dùng: trước khi trích dẫn một nguồn lần đầu.
Cách làm: thêm các mục đầy đủ như `@article{smith2020, author = {Smith, Anna and Jones, Bo}, title = {A Study}, journal = {Journal Name}, year = {2020}, volume = {10}, pages = {1--15}}`, rồi trích dẫn `@smith2020` (xem các mục mẫu trong thư mục tham khảo sẵn có để biết trường của từng loại mục, như nhà xuất bản/địa chỉ với sách).
Lỗi thường gặp: gõ sai khóa trong văn bản so với mục `.bib`, hoặc thiếu dấu ngoặc đóng. Lưu ý `ctu-thesis check` không phát hiện mục trùng lặp, nên hãy tự giữ khóa duy nhất.
Cách sửa: làm cho khóa trong mục `.bib` khớp chính xác với `@key` của bạn, rồi chạy `ctu-thesis check`.
