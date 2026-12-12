# Vấn đề thường gặp

Bắt đầu bằng chẩn đoán:

```bash
ctu-thesis doctor     # Typst + font + hệ điều hành
ctu-thesis check      # cấu trúc/cấu hình/tham khảo/biên dịch dự án
ctu-thesis guide            # liệt kê mọi chủ đề hướng dẫn (compilation-errors, fonts, missing-references, ...)
```

| Triệu chứng | Mục liên quan |
|---|---|
| Không tìm thấy lệnh `ctu-thesis` | [Cài đặt](installation.md), PATH sau cài |
| Thiếu Typst / phiên bản cũ | [Thiết lập môi trường](../getting-started/environment-setup.md) |
| Lỗi biên dịch PDF | [Biên dịch](compilation.md) |
| Font hiển thị sai | [Font](fonts.md) |
| Lỗi trích dẫn thiếu | [Tham khảo](references.md) |
| Preview không cập nhật | khởi động lại preview; kiểm tra chỉ chạy một tiến trình. Trên Windows, tệp khóa sót `.ctu-thesis/preview.lock` sẽ chặn preview cho đến khi xóa bằng tay ([Hướng dẫn Preview](../guides/preview.md)) |
