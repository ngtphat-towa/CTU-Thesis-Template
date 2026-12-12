# CI/CD

| Workflow | Kích hoạt | Jobs |
|---|---|---|
| `ci.yml` | PR → `main`/`dev`, push `dev`, dispatch | fmt/vet/test/biên dịch mẫu/cổng độ phủ trên ubuntu/windows/macos; shellcheck + parse PowerShell |
| `docs.yml` | PR chạm tới docs (chỉ kiểm tra), push `dev` (kiểm tra), push `main` (build + deploy), dispatch (chỉ deploy từ `main` khi chọn) | Build MkDocs strict, `tools/docscheck` + `tools/genllms`, upload artifact Pages, job deploy (`pages: write`, `id-token: write`, môi trường `github-pages`), **không bao giờ trên PR** |
| `release.yml` | Tag `v*.*.*`, dispatch | Kiểm chứng qua `task ci`, phát hành ma trận GoReleaser, `SHA256SUMS`, ghi chú tự sinh |
| `scheduled-checks.yml` | Cron tuần, dispatch | Kiểm tra liên kết ngoài (lychee), độ tươi dependency |

Bộ lọc đường dẫn giúp pipeline tập trung: `ci.yml` chỉ chạy cho mã Go,
go.mod/sum, Taskfile, assets mẫu nhúng, tools, tests, script cài đặt và chính
các workflow CI/release; `docs.yml` chỉ chạy cho `docs/**`, `mkdocs.yml`,
`requirements-docs.txt`, các công cụ tài liệu Go và workflow của chính nó.
Thay đổi chỉ tài liệu bỏ qua ma trận Go; thay đổi chỉ mã bỏ qua build tài liệu.

Quy tắc phát hành: tài liệu chỉ deploy từ `main` đã kiểm chứng;
release chỉ từ tag trên `main`; không dùng nhánh `gh-pages`,
nguồn Pages phải là **GitHub Actions**.

## Bật GitHub Pages (một lần, quản trị viên repository)

Tài khoản maintainer `phatngth-dev` có quyền write (không phải admin), và
API Pages trả 404 cho người không phải admin. Một **quản trị viên** của
repository cần thực hiện một lần (**đã hoàn thành 2026-12-12**; kiểm chứng qua API: `build_type=workflow`):

1. **Settings → Pages** của repository.
2. Mục **Build and deployment → Source**, chọn **GitHub Actions**.
3. Save. (Không chọn nguồn branch/folder, không chọn "Deploy from a branch".)

Sau đó, merge PR khuyến mãi `dev → main` (hoặc dispatch `docs.yml` từ
`main` với `deploy=true`) sẽ phát hành
<https://ngtphat-towa.github.io/CTU-Thesis-Template/>. Trước khi Pages được bật,
job deploy thất bại là đúng thiết kế, nghĩa là "đang chờ bước quản trị",
không phải lỗi build tài liệu (build/kiểm tra vẫn xanh).
