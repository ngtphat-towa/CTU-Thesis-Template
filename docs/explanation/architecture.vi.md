# Kiến trúc

```mermaid
flowchart TD
    U[Sinh viên] --> CLI[binary ctu-thesis]
    CLI --> P[project: tạo/khởi tạo]
    CLI --> C[config: thesis.toml]
    CLI --> V[validation]
    CLI --> D[document: tiến trình typst]
    CLI --> G[guide: nội dung nhúng]
    P --> E[mẫu nhúng<br/>internal/assets/templates/default]
    E --> T[biên dịch Typst]
    T --> PDF[output/thesis.pdf]
```

Quy tắc phân lớp:

- `internal/cli` chỉ làm trình bày (Cobra, prompt Huh, hiển thị).
- Các service (`project`, `config`, `environment`, `validation`, `document`,
  `template`, `guide`) chứa logic và trả lỗi có mã; CLI ánh xạ sang
  exit code 0/1/2.
- Cây Typst nhúng là **nguồn sự thật duy nhất** cho nội dung — không bao giờ
  sao chép vào chuỗi Go hay script shell.
- Trình cài đặt (`scripts/install.{sh,ps1}`) chỉ cài binary.

Xem thêm: [Kiến trúc phát triển](../development/architecture.md).
