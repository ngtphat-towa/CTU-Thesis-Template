---
description: "Cách trích dẫn trong luận văn ĐHCT: khóa BibTeX, kiểu IEEE/APA và tài liệu tham khảo tiếng Việt."
---

# Trích dẫn

## Trích dẫn

Trích dẫn là gì: trích dẫn như `@smith2020` trỏ từ câu văn của bạn tới một nguồn trong danh mục tham khảo.
Khi nào dùng: mỗi khi bạn dùng ý tưởng, dữ liệu hay lời văn của người khác.
Cách làm: thêm nguồn vào `backmatter/bibliography.bib` (xem `bibliography`), rồi trích dẫn bằng khóa của nó, ví dụ `nghiên cứu trước @smith2020 cho thấy ...`.
Lỗi thường gặp: cho rằng IEEE luôn bắt buộc, mẫu mặc định dùng IEEE, nhưng đơn vị đào tạo chọn APA hoặc IEEE.
Cách sửa: hỏi giảng viên hướng dẫn hoặc khoa áp dụng kiểu nào, đặt kiểu đó bằng `ctu-thesis configure --citation-style apa` (hoặc `ieee`) hoặc `[format] citation_style` trong TOML (wizard không có trường kiểu trích dẫn), và trích dẫn thống nhất.

Tài liệu tham khảo tiếng Việt: BibTeX hỗ trợ đầy đủ tiêu đề UTF-8 có dấu, ví dụ `@nguyen2024thuongmai` trong danh mục mẫu. Giữ nguyên thứ tự họ tên tác giả như trong nguồn đã xuất bản (nguồn tiếng Việt đặt họ trước), ghi tiêu đề đúng như đã công bố, và đặt `[thesis] language = "vi"` nếu tiếng Việt là ngôn ngữ chính để chú thích và tiêu đề chuyển theo. Khóa trích dẫn bắt buộc giữ ASCII (`ctu-thesis check` chỉ nhận chữ cái ASCII, chữ số, `_`, `-` và `:` sau dấu `@`, nên khóa có dấu sẽ bị cắt và báo sai); điều này giữ nhãn Typst và kiểm tra không mơ hồ.
