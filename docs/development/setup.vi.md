# Thiết lập phát triển

Yêu cầu: Go (xem `go.mod` về phiên bản tối thiểu), Git, và Typst ≥ 0.12.0
cho các kiểm tra biên dịch mẫu.

```bash
git clone https://github.com/ngtphat-towa/CTU-Thesis-Template.git
cd CTU-Thesis-Template
go build ./...          # hoặc: task ci
```

Task runner cho phát triển là Go Task — chỉ cài cho phát triển
(`go install github.com/go-task/task/v3/cmd/task@latest`); sinh viên không cần.
Công cụ tài liệu nằm trong venv Python riêng (`task docs:install`).

Mô hình nhánh: `feature/* → dev → main`. Chỉ `main` mới được phát hành tài liệu hay bản release.
