# Vấn đề tham khảo

- **`references.citation.missing`**, khóa `@key` trong chương chưa có mục
  trong `backmatter/bibliography.bib`. Thêm mục BibTeX (chú ý đúng chính tả khóa)
  hoặc sửa trích dẫn. Tham chiếu nhãn Typst (`@fig-…`, `@tab-…`) **không phải**
  trích dẫn thư mục và không bị báo.
- **`references.bibliography.unused`** (info), mục không được trích bao giờ;
  hãy trích hoặc xóa.
- **Trùng khóa**, hãy tự giữ khóa duy nhất: `ctu-thesis check` không phát
  hiện khóa BibTeX trùng, nên mục trùng sẽ lọt qua không báo.
- **Kiểu trích dẫn**, IEEE là mặc định; APA chọn được trong `thesis.toml`
  (`format.citation_style`). Đơn vị đào tạo lựa chọn, xem
  [Trích dẫn](../guides/citations.md) và [Tài liệu tham khảo](../guides/bibliography.md).
