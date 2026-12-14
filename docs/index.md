---
description: "CTU Thesis CLI tạo, cấu hình, kiểm tra, xem trước và build luận văn tốt nghiệp Đại học Cần Thơ bằng Typst, với tài liệu Anh/Việt đầy đủ."
---

# Mẫu Luận Văn ĐHCT

**CTU Thesis CLI** giúp bạn tạo và quản lý toàn bộ luận văn tốt nghiệp Đại học
Cần Thơ: Typst đảm nhiệm việc trình bày và biên dịch ở phía dưới.

```bash
ctu-thesis setup                 # một lần: kiểm tra/cài Typst
ctu-thesis new my-thesis         # tạo dự án
cd my-thesis
ctu-thesis configure             # thông tin của bạn trong thesis.toml
ctu-thesis check                 # kiểm tra mọi thứ
ctu-thesis preview               # viết với xem trước trực tiếp
ctu-thesis build                 # PDF cuối -> output/thesis.pdf
```

## Tính năng

- Một mẫu chuẩn duy nhất được nhúng trong ứng dụng (Typst), không còn các script tạo dự án trùng lặp
- Cấu hình `thesis.toml` bằng wizard tương tác, bạn không bao giờ phải sửa cấu hình mẫu bằng tay (phần chương vẫn do bạn viết bằng Typst)
- Kiểm tra cấu trúc, cấu hình, trích dẫn, hình ảnh và biên dịch (khi có Typst)
- Xem trước trực tiếp và tạo PDF bằng một lệnh trên Windows, Linux và macOS
- Tự cập nhật có kiểm chứng checksum (`ctu-thesis update` xác nhận trước khi cài; `--check` chỉ báo cáo, `--version` để hạ cấp)
- Ngoài ra: `doctor`, `locale`, `guide`, `template status`, `version` (xem [Tham chiếu CLI](reference/cli-commands.md))
- Viết và hướng dẫn song ngữ Anh–Việt

## Xem trước

![Trang bìa tiếng Việt](assets/previews/cover-vi.png){ width="49%" }
![English cover](assets/previews/cover-en.png){ width="49%" }

Hình ảnh thật từ dự án mẫu đã biên dịch. Xem [trang xem trước](previews.md)
và tải [PDF mẫu](assets/sample-thesis-vi.pdf).

## Tài liệu

Bắt đầu với [Cài đặt](getting-started/installation.md), rồi
[Khởi động nhanh](getting-started/quick-start.md). Chi tiết lệnh xem
[Tham chiếu CLI](reference/cli-commands.md).

> Các preset định dạng theo mẫu chiếm ưu thế trong các nguồn chính thống của ĐHCT, nhưng quy định có thể khác
> tùy bộ môn và giảng viên hướng dẫn. Luôn đối chiếu định dạng cuối cùng với GVHD,
> kiểm tra tự động không đảm bảo luận văn được chấp nhận. Xem
> [Nghiên cứu chuẩn ĐHCT](explanation/ctu-standard-research.md).

<script type="application/ld+json">
{
  "@context": "https://schema.org",
  "@type": "SoftwareApplication",
  "name": "CTU Thesis CLI",
  "alternateName": "Mẫu Luận Văn ĐHCT bằng Typst",
  "applicationCategory": "EducationalApplication",
  "operatingSystem": "Windows, Linux, macOS",
  "url": "https://phatngth-dev.github.io/CTU-Thesis-Template/",
  "description": "Tạo, cấu hình, kiểm tra, xem trước và build luận văn tốt nghiệp Đại học Cần Thơ bằng Typst.",
  "inLanguage": ["vi", "en"],
  "license": "https://opensource.org/licenses/MIT",
  "offers": {"@type": "Offer", "price": "0", "priceCurrency": "USD"}
}
</script>
