# CI/CD

| Workflow | Kích hoạt | Jobs |
|---|---|---|
| `ci.yml` | PR → `main`/`dev`, push `dev`, dispatch | fmt/vet/test/biên dịch mẫu trên ubuntu/windows/macos; shellcheck + parse PowerShell |
| `docs.yml` | PR chạm tới docs (chỉ kiểm tra), push `dev` (kiểm tra), push `main` (build + deploy), dispatch (chỉ deploy từ `main` khi chọn) | Build MkDocs strict, `scripts/docs_check.py`, upload artifact Pages, job deploy (`pages: write`, `id-token: write`, môi trường `github-pages`) — **không bao giờ trên PR** |
| `release.yml` | Tag `v*.*.*`, dispatch | Kiểm chứng qua `task ci`, phát hành ma trận GoReleaser, `SHA256SUMS`, ghi chú tự sinh |
| `scheduled-checks.yml` | Cron tuần, dispatch | Kiểm tra liên kết ngoài (lychee), độ tươi dependency |

Quy tắc phát hành: tài liệu chỉ deploy từ `main` đã kiểm chứng;
release chỉ từ tag trên `main`; không dùng nhánh `gh-pages` —
nguồn Pages phải là **GitHub Actions**.
