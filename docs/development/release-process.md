# Quy trình phát hành

1. Đưa thay đổi lên `main` qua khuyến mãi từ `dev` (CI matrix xanh bắt buộc).
2. Chuyển `CHANGELOG.md` từ `[Unreleased]` → `[x.y.z] - YYYY-MM-DD`; phản ánh
   cùng nội dung vào `RELEASE.md` (mới nhất trước, đánh dấu `Latest`, bảng assets).
3. Kiểm chứng local: `task ci`, `task docs:check`, `task release:check`,
   `goreleaser release --snapshot --clean` (khuyến nghị).
4. Gắn tag `vx.y.z`; `release.yml` kiểm chứng, build 6 archive nền tảng,
   ghi `SHA256SUMS` và phát hành GitHub Release với ghi chú tự sinh.
5. Kiểm tra assets của release + chạy thử installer (`ctu-thesis version`).
6. Tài liệu deploy riêng qua `docs.yml` từ cùng commit trên `main`.

Không bao giờ dùng lại số phiên bản. Rollback = xóa release + tag, sửa tiến lên.
