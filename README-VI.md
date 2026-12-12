# CTU Thesis CLI | Mẫu Luận Văn ĐHCT

[English](README.md) | Tiếng Việt | [Trang tài liệu](https://ngtphat-towa.github.io/CTU-Thesis-Template/)

> **Miễn trừ trách nhiệm:** Mẫu này dựa trên các nguồn chính thức của ĐHCT
> (đặc biệt là khung quy định học vụ QĐ 3266/QĐ-ĐHCT, 2024). Tính đến
> tháng 12/2026, chưa xác minh được quyết định trình bày luận văn toàn trường
> cho giai đoạn 2025–2026 hay quy định định dạng riêng của Trường CNTT-TT —
> quy định có thể khác tùy bộ môn. **Luôn đối chiếu định dạng cuối cùng với
> giảng viên hướng dẫn.** Kiểm tra tự động (`ctu-thesis check`) không đảm bảo
> luận văn được trường chấp nhận.
> Xem [docs/CTU_LATEST_STANDARD_RESEARCH.md](docs/CTU_LATEST_STANDARD_RESEARCH.md).

---

**CTU Thesis CLI** giúp bạn tạo và quản lý toàn bộ luận văn tốt nghiệp Đại học
Cần Thơ — không cần biết Typst hay các lệnh biên dịch.

## Cài đặt

Linux/macOS:

```bash
curl -fsSL https://raw.githubusercontent.com/ngtphat-towa/CTU-Thesis-Template/main/scripts/install.sh | bash
```

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/ngtphat-towa/CTU-Thesis-Template/main/scripts/install.ps1 | iex
```

Trình cài đặt chỉ đưa binary `ctu-thesis` vào thư mục người dùng và kiểm tra
SHA-256. Không cần cài Go, Python, Node.js hay Task.

## Quy trình làm việc

```bash
ctu-thesis setup                 # một lần: kiểm tra/cài Typst (>= 0.12.0)
ctu-thesis new my-thesis         # tạo dự án (wizard hoặc flags)
ctu-thesis new my-thesis --no-input --language vi \
    --student-name "Nguyễn Văn A" --student-id B2026001 --title "Đề tài của tôi"
cd my-thesis
ctu-thesis configure             # sửa thesis.toml (tên, đề tài, GVHD, ngôn ngữ)
ctu-thesis check                 # kiểm tra cấu trúc / cấu hình / tham khảo / biên dịch
ctu-thesis preview               # xem trước trực tiếp khi viết
ctu-thesis build                 # PDF cuối -> output/thesis.pdf
ctu-thesis guide figures --lang vi   # hướng dẫn tích hợp sẵn
ctu-thesis doctor                # chẩn đoán môi trường Typst/font
```

## Nguyên tắc

- **Một mẫu chuẩn duy nhất** được nhúng trong binary
  (`internal/assets/templates/default/`); mọi dự án tạo ra đều sao chép nguyên mẫu này.
- **Sinh viên chỉ sửa `thesis.toml`** (họ tên, MSSV, đề tài, GVHD, ngôn ngữ,
  kiểu trích dẫn, preset định dạng). Typst đọc trực tiếp bằng `toml()`;
  `ctu-thesis configure` cung cấp wizard để bạn không phải sửa cấu hình Typst bằng tay.
- **Preset định dạng** do người bảo trì mẫu quản lý: `ctu-primary`
  (lề trái 3cm, các lề còn lại 2cm, Times New Roman 13pt — mẫu chiếm ưu thế
  trong các nguồn chính thức của ĐHCT) là mặc định; `ctu-legacy` (lề trái 4cm,
  còn lại 2,5cm) dành cho tương thích. Bộ môn/GVHD có thể khác — hãy xác nhận với GVHD.

## Yêu cầu

- Binary `ctu-thesis` (ở trên), hoặc tự build từ mã nguồn (Go ≥ 1.26).
- Typst ≥ 0.12.0 để build PDF tại máy — `ctu-thesis setup` có thể cài ở mức người dùng
  khi bạn đồng ý, hoặc dùng [Typst web app](https://typst.app/).
- Nên có font Times New Roman; thiếu font chỉ gây cảnh báo.

## Phát triển

```bash
task ci        # kiểm tra format + vet + test + biên dịch mẫu (en/vi)
task smoke     # build binary, tạo dự án tạm, kiểm tra nội dung
```

Xem [CONTRIBUTING.md](CONTRIBUTING.md) và [CHANGELOG.md](CHANGELOG.md).

## Giấy phép

MIT — xem [LICENSE](LICENSE).
