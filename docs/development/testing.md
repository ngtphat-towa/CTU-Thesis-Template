# Kiểm thử

- **Unit** (`go test ./...`): schema cấu hình/round-trip (kể cả UTF-8 tiếng Việt),
  bộ kiểm tra trên dự án mẫu, phát hiện môi trường với dependency giả lập,
  quản lý mẫu, chẩn đoán tài liệu.
- **Toàn vẹn mẫu** (`internal/assets`): đầy đủ cây nhúng + biên dịch Typst thật
  (en, vi, thiếu trường locale), bỏ qua với thông báo KHÔNG CHẠY rõ ràng khi
  thiếu `typst`, không bao giờ báo là đạt.
- **Tích hợp** (`tests/integration`): workflow vàng tạo → kiểm tra (tắt bước
  biên dịch) → build trong thư mục tạm, cả hai ngôn ngữ; bước build ghi
  KHÔNG CHẠY (không thất bại) khi thiếu Typst.
- **Smoke** (`task smoke`, thủ công/local): build binary, tạo dự án tạm bằng
  `new --no-input`, khẳng định các tệp khóa tồn tại. Smoke không nằm trong
  `task ci` hay CI.
- **Cổng installer** (chỉ CI): shellcheck trên `scripts/install.sh` (job
  Linux) và kiểm tra parser PowerShell trên `scripts/install.ps1` (job Windows).
- **Test CLI** chạy lệnh trong tiến trình, khẳng định `(exit, stdout, stderr)`.
- **QA tài liệu:** `task docs:check` (build strict + kiểm tra liên kết nội bộ/parity/base-path/llms);
  liên kết ngoài chỉ chạy theo lịch (xem [CI/CD](ci-cd.md)).

Cổng chặn: `task ci` gồm kiểm tra fmt, vet, test, xác minh mẫu và cổng độ phủ
trên các gói nội bộ (`task coverage:gate`, ép buộc trong CI với ngưỡng độ phủ
statement và block tối thiểu; profile ở chế độ atomic trên `./internal/...`).
`task coverage` chỉ báo cáo tổng của profile.
Lưu ý thứ tự CI: trong `ci.yml`, `task ci` chạy trước bước cài Typst nên các
subtest biên dịch nhúng của nó bị bỏ qua tại đó; một bước `template:verify`
riêng sau đó chạy lại với Typst 0.12.0 đã cài.
