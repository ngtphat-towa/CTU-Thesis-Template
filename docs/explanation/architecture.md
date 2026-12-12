---
description: "Kiến trúc CTU Thesis CLI: các gói Go, mẫu Typst nhúng và luồng từ cấu hình đến PDF."
---

# Kiến trúc

```mermaid
flowchart TD
    U[Sinh viên] --> CLI[binary ctu-thesis]
    CLI --> P[project: tạo/khởi tạo]
    CLI --> C[config: thesis.toml]
    CLI --> V[validation]
    CLI --> D[document: tiến trình typst]
    CLI --> G[guide: nội dung nhúng]
    CLI --> UP[update: tự cập nhật]
    P --> E[mẫu nhúng<br/>internal/assets/templates/default]
    E --> T[biên dịch Typst]
    T --> PDF[output/thesis.pdf]
```

Quy tắc phân lớp:

- `internal/cli` nối các lệnh Cobra [12] và sở hữu phần trình bày (prompt Huh,
  hiển thị) cộng thêm một phần điều phối: xử lý tiến trình con và khóa của
  preview, luồng nạp-kiểm tra-lưu của locale/configure, và xác nhận cập nhật.
- Các service (`project`, `config`, `environment`, `validation`, `document`,
  `template`, `guide`, `update`, `assets`, `version`) chứa logic miền và trả
  lỗi; CLI ánh xạ sang exit code (0 thành công, 1 lỗi vận hành, 2 chỉ lỗi sử
  dụng). Kết quả có mã (`Issue.Code`, validation `RuleID`) là tính năng của
  config/validation, không phải kiểu lỗi phổ quát.
- Cây Typst nhúng là **nguồn sự thật duy nhất** cho nội dung, không bao giờ
  sao chép vào chuỗi Go hay script shell. Một ngoại lệ cần giữ đồng bộ:
  giá trị mặc định của `thesis.toml` tồn tại cả trong Go (`config.Defaults`)
  lẫn TOML mẫu nhúng.
- Trình cài đặt (`scripts/install.{sh,ps1}`) chỉ cài binary.

Xem thêm: [Kiến trúc phát triển](../development/architecture.md).
