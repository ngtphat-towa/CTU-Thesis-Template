---
description: "Cài đặt CTU Thesis CLI trên Linux, macOS và Windows bằng trình cài đặt kiểm chứng checksum, không cần Go hay Python."
---

# Cài đặt

Cài binary `ctu-thesis` (không cần Go, Python, Node.js hay Task):

**Linux / macOS**

```bash
curl -fsSL https://raw.githubusercontent.com/phatngth-dev/CTU-Thesis-Template/main/scripts/install.sh | bash
```

**Windows (PowerShell)**

```powershell
irm https://raw.githubusercontent.com/phatngth-dev/CTU-Thesis-Template/main/scripts/install.ps1 | iex
```

Trình cài đặt tải archive đúng hệ điều hành/kiến trúc, kiểm tra SHA-256 với
`SHA256SUMS` và cài vào thư mục người dùng (không cần quyền quản trị, không
cài toàn hệ thống). Trình cài đặt chỉ cài ứng dụng, không bao giờ tự tạo dự
án luận văn. Chạy lại trình cài đặt khi đã có đúng phiên bản đích sẽ báo
đã cài và không làm gì; thêm `--force` (hoặc `CTU_THESIS_FORCE=1`) để cài
lại, và `--check` để chỉ báo cáo có bản mới hay không.

Kiểm tra (nếu không tìm thấy `ctu-thesis`, hãy thêm thư mục cài đặt,
`~/.local/bin` trên Linux/macOS hoặc `%LOCALAPPDATA%\Programs\ctu-thesis`
trên Windows, vào PATH rồi mở terminal mới):

```bash
ctu-thesis version
ctu-thesis doctor    # đồng thời kiểm tra Typst và font
```

Chọn phiên bản cụ thể: shell dùng `--version <phiên-bản-phát-hành>` hoặc
`CTU_THESIS_VERSION=<phiên-bản-phát-hành>`; PowerShell dùng `-Version <phiên-bản-phát-hành>`
hoặc `$env:CTU_THESIS_VERSION="<phiên-bản-phát-hành>"` trước khi chạy trình cài đặt.
Gặp lỗi? Xem [Khắc phục cài đặt](../troubleshooting/installation.md).
