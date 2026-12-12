# Quy trình phát hành

1. Đưa thay đổi lên `main` qua khuyến mãi từ `dev` (CI matrix xanh bắt buộc).
2. Chỉ sửa `CHANGELOG.md`: đổi tên `[Unreleased]` thành `[x.y.z] - YYYY-MM-DD`
   (mới nhất trước) và mở một `[Unreleased]` trống mới. `RELEASE.md` chứa quy
   trình và bảng assets, không chứa mục changelog; đừng phản ánh mục vào đó.
3. Kiểm chứng local trên cây sạch: `task ci`, `goreleaser check`, và
   `goreleaser release --snapshot --clean` (build mọi mục tiêu kèm
   `SHA256SUMS`, không phát hành gì). `task release:check` gói bước kiểm tra
   cấu hình nhưng âm thầm bỏ qua khi chưa cài GoReleaser; `task docs:check`
   là bước bổ sung hữu ích cho bản phát hành chạm tới tài liệu.
4. Gắn tag `vx.y.z` và push (không tăng phiên bản nào trong mã: GoReleaser chỉ
   đóng dấu phiên bản CLI từ tag qua ldflags; các phiên bản mẫu/schema/quy tắc
   là hằng số trong mã nguồn). Hoặc dispatch `release.yml` với đầu vào phiên
   bản: workflow kiểm chứng `X.Y.Z`, từ chối tag đã tồn tại và tự tạo tag.
   Workflow kiểm chứng qua `task ci`, build 6 archive nền tảng, ghi
   `SHA256SUMS` và phát hành GitHub Release với ghi chú nhóm theo nhãn.
5. Kiểm chứng assets đã phát hành: tải `SHA256SUMS` và archive của nền tảng
   bạn, chạy `sha256sum --check SHA256SUMS` (hoặc `shasum -a 256 --check`),
   và chạy thử installer đã chốt phiên bản (`CTU_THESIS_VERSION=X.Y.Z`);
   `ctu-thesis version` phải bằng tag. Không bao giờ tải tay assets thay thế
   lên bản phát hành hiện có: xóa release + tag và sửa tiến lên.
6. Tài liệu deploy qua `docs.yml` chỉ khi commit trên `main` chạm tới các đường
   dẫn tài liệu (`docs/**`, `mkdocs.yml`, `requirements-docs.txt`, công cụ
   tài liệu); nếu không hãy dispatch thủ công từ `main` với `deploy=true`.

Không bao giờ dùng lại số phiên bản. Rollback = xóa release + tag, sửa tiến lên.
