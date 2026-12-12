# Kiểm thử

- **Unit** (`go test ./...`): schema cấu hình/round-trip (kể cả UTF-8 tiếng Việt),
  bộ kiểm tra trên dự án mẫu, phát hiện môi trường với dependency giả lập,
  quản lý mẫu, chẩn đoán tài liệu.
- **Toàn vẹn mẫu** (`internal/assets`): đầy đủ cây nhúng + biên dịch Typst thật
  (en, vi, thiếu trường locale), bỏ qua với thông báo KHÔNG CHẠY rõ ràng khi
  thiếu `typst`, không bao giờ báo là đạt.
- **Tích hợp** (`tests/integration`): workflow vàng tạo → kiểm tra → build
  trong thư mục tạm, cả hai ngôn ngữ.
- **Test CLI** chạy lệnh trong tiến trình, khẳng định `(exit, stdout, stderr)`.
- **QA tài liệu:** `task docs:check` (build strict + kiểm tra liên kết nội bộ/parity/base-path);
  liên kết ngoài chỉ chạy theo lịch (xem [CI/CD](ci-cd.md)).

Cổng chặn: `task ci` gồm kiểm tra fmt, vet, test, xác minh mẫu và cổng độ phủ trên các gói nội bộ (`task coverage:gate`, ép buộc trong CI).
Độ phủ statement được báo bởi `task coverage`; đó là sàn để nâng theo từng giai đoạn.
