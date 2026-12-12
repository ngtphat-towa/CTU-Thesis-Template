# Task runner

Go Task (`Taskfile.yml`) là đầu mối duy nhất cho phát triển/CI — local và CI
không thể lệch nhau vì CI gọi cùng các task.

| Task | Mục đích |
|---|---|
| `task ci` | fmt-check + vet + test + xác minh mẫu (cổng chặn) |
| `task test` / `task vet` / `task fmt` | Từng cổng riêng lẻ |
| `task template:verify` | Assets nhúng + biên dịch en/vi |
| `task smoke` | Build binary, tạo dự án tạm, kiểm tra nội dung |
| `task coverage` | Hồ sơ độ phủ + tổng |
| `task docs:install` | Tạo venv tài liệu, cài dependency đã chốt phiên bản |
| `task docs:serve` | Server MkDocs local với reload |
| `task docs:build` | Build MkDocs strict vào `site/` |
| `task docs:check` | Build strict + kiểm tra liên kết/parity/base-path/llms |
| `task docs:deploy-check` | Mọi kiểm tra triển khai, không phát hành gì |
| `task release:check` | Kiểm tra cấu hình GoReleaser (bỏ qua nếu thiếu) |
| `task release:snapshot` | Snapshot release local (không phát hành) |

Sinh viên không bao giờ cài Task — chỉ cần binary `ctu-thesis`.
