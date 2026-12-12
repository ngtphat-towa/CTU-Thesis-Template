# Cài đặt

Cài binary `ctu-thesis` (không cần Go, Python, Node.js hay Task):

**Linux / macOS**

```bash
curl -fsSL https://raw.githubusercontent.com/ngtphat-towa/CTU-Thesis-Template/main/scripts/install.sh | bash
```

**Windows (PowerShell)**

```powershell
irm https://raw.githubusercontent.com/ngtphat-towa/CTU-Thesis-Template/main/scripts/install.ps1 | iex
```

Trình cài đặt tải archive đúng hệ điều hành/kiến trúc, kiểm tra SHA-256 với
`SHA256SUMS` và cài vào thư mục người dùng (không cần quyền quản trị). Trình
cài đặt chỉ cài ứng dụng — không bao giờ tự tạo dự án luận văn.

Kiểm tra:

```bash
ctu-thesis version
ctu-thesis doctor    # đồng thời kiểm tra Typst và font
```

Chọn phiên bản cụ thể: đặt `CTU_THESIS_VERSION=0.1.0` trước khi chạy trình cài đặt.
Gặp lỗi? Xem [Khắc phục cài đặt](../troubleshooting/installation.md).
