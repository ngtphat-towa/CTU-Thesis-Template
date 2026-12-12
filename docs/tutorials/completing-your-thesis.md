# Hoàn tất luận văn

1. Thay cả hai văn bản mẫu tóm tắt (mỗi bản 200–350 từ) trong
   `frontmatter/abstract.typ` và `frontmatter/abstract-alt.typ` (bản tóm tắt
   ngôn ngữ thứ hai không được `ctu-thesis check` kiểm tra, nên sẽ lặng lẽ
   lọt vào PDF nếu quên), kiểm tra từ khóa trong `thesis.toml`
   (`locales.*.keywords`, 3–5 từ), và thay phần thân lời cảm ơn trong
   `frontmatter/acknowledgements.typ` (kể cả chỗ giữ `[Date]`/`[Your Name]`).
2. Đảm bảo mọi khóa trích dẫn đều có trong `backmatter/bibliography.bib`
   (`ctu-thesis check` báo lỗi cho khóa thiếu).
3. Chạy `ctu-thesis check --strict`, cảnh báo sẽ thành lỗi ở chế độ strict.
4. Chạy `ctu-thesis build` → `output/thesis.pdf`.
5. Đối chiếu định dạng cuối cùng với GVHD, quy định khác nhau tùy bộ môn, và
   kiểm tra tự động không đảm bảo luận văn được chấp nhận.

Xem [Xuất PDF và nộp luận văn](../guides/pdf-export.md).
