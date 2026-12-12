# Kiến trúc phát triển

```
cmd/ctu-thesis/main.go        điểm vào; ánh xạ lỗi sang exit code 0/1/2
internal/cli/                 lệnh Cobra (chỉ trình bày)
internal/project/             tạo dự án theo kiểu temp→move, init
internal/config/              schema/nạp/lưu/kiểm tra thesis.toml
internal/environment/         phát hiện Typst/font, cài đặt khi được đồng ý
internal/validation/          bộ kiểm tra có mã (cấu trúc/cấu hình/nội dung…)
internal/document/            build qua tiến trình con Typst
internal/template/            trạng thái phiên bản mẫu (chỉ báo cáo)
internal/guide/               nội dung hướng dẫn EN/VI nhúng
internal/update/              tự cập nhật (tải, checksum, thay thế)
internal/assets/              go:embed mẫu chuẩn + test toàn vẹn
internal/version/             phiên bản CLI/mẫu/schema/quy tắc
tests/integration/            workflow vàng: tạo → kiểm tra → build
tools/genllms, tools/docscheck   sinh llms.txt, kiểm tra tài liệu (Go)
tools/coveragegate/           ngưỡng độ phủ cho task ci
docs/                         trang tài liệu này (nguồn MkDocs)
```

Quy tắc: CLI phân tích và hiển thị; service kiểm tra và trả lỗi có mã.
Writer được tiêm (`cmd.SetOut/SetErr`) để lệnh kiểm tra được trong tiến trình.
Nội dung mẫu không bao giờ được sao chép vào chuỗi Go.
