# Khởi động nhanh

Từ thư mục trống đến khung luận văn chạy được chỉ với vài lệnh — sau đó lặp lại với `check` và `preview` trong khi viết:

```bash
ctu-thesis setup        # kiểm tra/cài môi trường một lần
ctu-thesis new my-thesis
cd my-thesis
ctu-thesis configure    # wizard: họ tên, MSSV, đề tài, ngôn ngữ, GVHD
ctu-thesis check        # kiểm tra cấu trúc/cấu hình/tham khảo/biên dịch
ctu-thesis preview      # biên dịch lại trực tiếp khi viết
ctu-thesis build        # PDF cuối -> output/thesis.pdf
```

Cách chạy không tương tác tương đương:

```bash
ctu-thesis new my-thesis --no-input --language vi \
  --student-name "Nguyễn Văn A" --student-id B2026001 --title "Đề tài của tôi"
```

Tiếp theo: [Tạo luận văn đầu tiên](creating-your-first-thesis.md) và
[hướng dẫn từng bước](../tutorials/first-thesis.md).
