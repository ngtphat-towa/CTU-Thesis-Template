---
description: "Từ thư mục trống đến khung luận văn chạy được: các lệnh đầu tiên với CTU Thesis CLI."
---

# Khởi động nhanh

Từ thư mục trống đến khung luận văn chạy được chỉ với vài lệnh, sau đó lặp lại với `check` và `preview` trong khi viết:

```bash
ctu-thesis setup        # kiểm tra/cài môi trường một lần
ctu-thesis new my-thesis
cd my-thesis
ctu-thesis configure    # wizard: họ tên, MSSV, lớp, đề tài, ngôn ngữ, năm học, GVHD (new tương tác đã hỏi rồi; chạy lại chỉ để sửa)
ctu-thesis check        # kiểm tra cấu trúc/cấu hình/nội dung/tham khảo/tài nguyên/định dạng, cộng biên dịch khi tìm thấy Typst
ctu-thesis preview      # biên dịch lại trực tiếp khi viết
ctu-thesis build        # PDF cuối -> output/thesis.pdf
```

Cách chạy không tương tác tương đương:

```bash
ctu-thesis new my-thesis --no-input --language vi \
  --student-name "Nguyễn Văn A" --student-id B2026001 --title "Đề tài của tôi"
```

Các cờ bỏ qua giữ giá trị mẫu (`Your Class`, `Dr. Advisor Name`, …), hiện vẫn
đạt `check`; hãy chạy `ctu-thesis configure` sau đó để thay thế.

Tiếp theo: [Tạo luận văn đầu tiên](creating-your-first-thesis.md) và
[hướng dẫn từng bước](../tutorials/first-thesis.md).

Lưu ý: đầu ra của CLI (wizard, `check`, `locale`) hiện bằng tiếng Anh; tài liệu song ngữ nhưng các lệnh vẫn in tiếng Anh.
