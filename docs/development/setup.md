# Thiết lập phát triển

Yêu cầu: Go ≥ 1.26.0 (sàn trong `go.mod`), Git, Python 3.12 cho bộ công cụ
tài liệu, và Typst ≥ 0.12.0 chỉ cho các kiểm tra biên dịch mẫu
(`template:verify` bỏ qua với thông báo KHÔNG CHẠY rõ ràng khi thiếu Typst).

```bash
git clone https://github.com/phatngth-dev/CTU-Thesis-Template.git
cd CTU-Thesis-Template
go build ./...          # hoặc: task ci
```

Task runner cho phát triển là Go Task, chỉ cài cho phát triển
(`go install github.com/go-task/task/v3/cmd/task@latest`); sinh viên không cần.
Công cụ tài liệu nằm trong venv Python riêng (`task docs:install`).

Mô hình nhánh: `feature/* → dev → main`. Việc phát hành tài liệu bị ép về
`main` bởi điều kiện workflow; còn release là quy ước của người bảo trì:
chỉ gắn tag phát hành từ các commit `main` đã kiểm chứng (bản thân workflow
phát hành chấp nhận mọi tag hay ref dispatch).
