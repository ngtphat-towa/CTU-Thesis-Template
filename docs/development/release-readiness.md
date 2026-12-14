# Mức độ sẵn sàng phát hành, CTU Thesis CLI v0.2.0 (2026-12-13)

CLI đã merge vào `main` qua PR #2 (merge `78a2dc3`); CI xanh trên
ubuntu/windows/macos (run 48992518101). Nền tảng tài liệu đã merge vào `dev`
qua PR #3. **GitHub Pages đã bật** (`build_type: workflow`, kiểm chứng qua API
ngày 2026-12-12) với tiếng Việt là ngôn ngữ mặc định của trang và tiếng Anh
dưới `/en/`; `llms.txt` được công cụ Go `tools/genllms` sinh vào gốc trang. Quyền sở hữu repository đã chuyển từ `ngtphat-towa` sang
`phatngth-dev` (hoàn thành 2026-12-12; URL repo cũ chuyển hướng, Pages nay
phục vụ từ URL của chủ sở hữu mới).
**Đã kiểm chứng bản deploy đầu tiên trực tiếp** (2026-12-12): gốc (VI) 200,
`/en/` 200, `/llms.txt` + `/llms-full.txt` 200, search index 200, xem ma trận.
**Đã phát hành v0.3.0** (tag trên `main`, run GoReleaser 49011631162 thành công, 6 archive + `SHA256SUMS` đã kiểm chứng; các bản v0.1.0/v0.2.0 trước đó dùng run 49000247453/49004018054); lệnh cài đặt công khai `curl | bash` đã chạy thử toàn trình với v0.3.0 (cài, kiểm tra cập nhật, hạ cấp bằng CLI xuống v0.2.0, nâng lại bằng trình cài đặt vì binary trước 0.3.0 chưa có lệnh `update`, đổi ngôn ngữ, build) rồi gỡ cài đặt. **Chưa làm:** ký duyệt tài sản logo (rủi ro 2).

## Năng lực đã triển khai

- **Một mẫu nhúng chuẩn duy nhất** (`internal/assets/templates/default/`, Go
  `embed`); tam trùng generator Bash/PowerShell và thư mục
  `starter-template/` đã bị loại bỏ (phdiff parity được ghi trong quá trình
  chuyển đổi: chỉ còn các thay đổi dự kiến của Task 1.4 + bỏ Makefile/build.ps1).
- **Các lệnh:** `new`, `init`, `configure`, `setup`, `doctor`, `check`,
  `preview`, `build`, `guide`, `template status|upgrade`, `version`, tất cả
  đều có văn bản trợ giúp + ví dụ, chế độ không tương tác `--no-input`,
  exit code 0/1/2.
- **Schema `thesis.toml` v1** với kiểm tra bằng Go (`internal/config`) và lớp
  tổng hợp phía Typst (`template/config.typ`, Typst `toml()`, đã kiểm chứng
  trên 0.12.0 gồm UTF-8 tiếng Việt, dấu ngoặc kép thoát, chuyển đổi đơn vị,
  dự phòng locale thiếu).
- **Công cụ kiểm tra:** cấu trúc (+ đích `#include`), cấu hình, nội dung
  tóm tắt/đếm từ, trích dẫn đối chiếu thư mục (loại trừ đúng các tham chiếu
  nhãn và token `@` trong khối mã), tài nguyên hình, preset định dạng,
  kiểm tra biên dịch tùy chọn; `--strict` nâng cảnh báo thành lỗi.
- **Tài liệu:** `build` (kiểm tra cấu hình trước, `output/thesis.pdf`),
  `preview` (một tiến trình con `typst watch`, khóa tệp, Ctrl-C nhẹ nhàng).
- **Hướng dẫn:** 22 chủ đề × EN/VI nhúng sẵn (`ctu-thesis guide [topic] [--lang]`).
- **Mẫu v1.1:** trang cam đoan, trang tóm tắt ngôn ngữ thứ hai, đánh số
  hình/bảng theo chương (`Table 2.1…` khớp số đề mục đã hiển thị), chú thích
  bảng căn trái, đầu trang chạy tiêu đề ngắn mặc định tắt, kiểu trích dẫn do
  cấu hình sở hữu, ngày bìa trong lấy từ cấu hình.
- **Phân phối:** GoReleaser (6 mục tiêu, `SHA256SUMS`), `scripts/install.sh` /
  `scripts/install.ps1` (chỉ cài đặt, kiểm chứng checksum, không cần admin),
  quy trình `RELEASE.md` + `CHANGELOG.md`, Dependabot (gomod + actions).

## Ma trận kiểm thử (kết quả thực tế, máy này, Linux amd64)

| Kiểm tra | Kết quả |
|---|---|
| `task ci` (fmt-check, vet, `go test ./...`, xác minh mẫu) | **ĐẠT**, 68 test cấp cao nhất, 0 lỗi |
| Mẫu nhúng biên dịch en + vi + thiếu trường locale (Typst 0.12.0) | **ĐẠT** (trong test `internal/assets`) |
| `task smoke` (build binary → `new` → `check` dự án tạm) | **ĐẠT** |
| E2E trực tiếp: `new --language vi` → `check --strict` (exit 1 do cảnh báo tóm tắt mẫu, đúng thiết kế) → `build` (PDF 687 KB) | **ĐẠT** |
| `doctor` khi không có Typst trên PATH / khi có Typst 0.12.0 | **ĐẠT** (exit 1 + hướng dẫn / exit 0) |
| `goreleaser check` | **ĐẠT** (2.14.1, cấu hình hợp lệ) |
| `goreleaser release --snapshot --clean` | **ĐẠT**, 6 archive (linux/darwin/windows × amd64/arm64) + `SHA256SUMS`; `sha256sum --check` tất cả OK; binary linux giải nén chạy được và báo phiên bản đã đóng dấu |
| Độ phủ statement (`go test -coverprofile`) | 65,5% |
| Chạy thử installer với bản phát hành giả local (checksum đúng / từ chối khi sai) | **ĐẠT** (chạy trong quá trình phát triển; `bash -n` kiểm chứng lại) |
| `scripts/install.ps1` **đã chạy thật** dưới PowerShell 7.4.6 (pwsh trên Linux) với bản phát hành giả qua HTTP local (zip windows/amd64, build từ cây này) | **ĐẠT**, SHA256 đúng: đã cài `ctu-thesis.exe` (14 MB) vào thư mục đích, in hướng dẫn PATH, exit 0 (probe chạy binary cảnh báo, đúng kỳ vọng: .exe không chạy trên Linux). SHA256SUMS sai: bị từ chối, exit 1, không cài gì |
| `scripts/install.sh` **đã chạy thật** với bản phát hành giả qua HTTP local (tar.gz linux/amd64) | **ĐẠT**, checksum đã xác minh, binary đã cài chạy được (đầu ra `ctu-thesis version`), exit 0 |
| Wizard tương tác Huh `new` được lái trong pty thật (pexpect): trả lời tên/MSSV/lớp/đề tài/ngôn ngữ/năm học/GVHD | **ĐẠT**, dự án đã tạo (46 tệp), câu trả lời có trong `thesis.toml` |
| Wizard `configure` tương tác trong pty | **ĐẠT**, `[OK] Configuration saved`, đề tài đã cập nhật |
| Prompt đồng ý `setup` tương tác trong pty (Typst vắng trên PATH) | **ĐẠT**, đường từ chối: exit 1 “installation declined”, không cài gì |
| Phiên `preview` watch trực tiếp: biên dịch đầu → chạm chương → biên dịch lại (mtime PDF tăng) → lần 2 bị từ chối (exit 1) → SIGINT gỡ khóa | **ĐẠT** |
| Unit test khóa preview (`TestAcquireLockRefusesRunningPreview`, `TestAcquireLockReplacesStaleLock`) | **ĐẠT** (test khóa cũ bỏ qua trên Windows theo thiết kế) |
| Biên dịch chéo windows/darwin (amd64+arm64) + linux/arm64; `GOOS=windows/darwin go vet ./...` | **ĐẠT**, mọi build + vet sạch; `file` xác nhận artifact PE32+/Mach-O/ELF |
| **GitHub Actions CI matrix** (`.github/workflows/ci.yml`, PR #2) run 48991738305 | **THẤT BẠI (đã chẩn đoán, đã sửa)**, windows: `gofmt -l` CRLF + khẳng định exec-bit; ubuntu: rate limit API của `arduino/setup-task`. macOS đạt ngay |
| **GitHub Actions CI matrix** run 48992076394 (sau khi sửa: LF qua `.gitattributes`, test-aware Windows, Task bằng `go install`) | **ĐẠT trên ubuntu-latest + windows-latest + macos-latest**, toàn bộ `task ci` + biên dịch mẫu en/vi Typst 0.12.0 được thực thi trên từng hệ điều hành |
| **GitHub Actions Docs workflow** (`.github/workflows/docs.yml`) các run trên PR/dev | **ĐẠT**, build strict + kiểm tra trang đã sinh; job deploy bị bỏ qua đúng thiết kế trên PR và push `dev` |

## Đã kiểm chứng sau đó / ghi chú lịch sử

- **Thực thi tương tác trên Windows/Darwin** (wizard/installer do người chạy trên
  các hệ điều hành đó): binary được thực thi trong CI (test + biên dịch mẫu trên
  runner windows/macos), nhưng các phiên wizard/installer trong pty chỉ được lái
  trên Linux (pwsh-trên-Linux cho `install.ps1`).
- **GitHub Release đã phát hành**, **v0.1.0 đã phát hành** qua `release.yml` kích
  hoạt bằng tag (run 49000247453): đủ 6 archive nền tảng + `SHA256SUMS`, kiểm chứng
  qua trình cài đặt công khai (lệnh `curl -fsSL …/install.sh | bash` phân giải bản
  mới nhất, kiểm chứng checksum, binary đã cài báo cáo
  `CLI 0.1.0 / template 1.1.0 / schema 1 / ruleset ctu-primary/1`, đạt smoke test
  new→check→build, sau đó đã gỡ cài đặt).
- **Deploy GitHub Pages**, Pages đã bật với nguồn = GitHub Actions (bước admin đã
  hoàn thành; kiểm chứng qua API). PR khuyến mãi `dev → main` (#4) đã merge
  (2026-12-12); workflow Docs run 48997050614 deploy thành công (cả job build và
  deploy đều xanh). URL công khai đã kiểm chứng bằng HTTP cùng ngày:
  `/` 200 (mặc định tiếng Việt), `/en/` 200 (tiếng Anh), `/llms.txt` và
  `/llms-full.txt` 200 (tiếng Anh, gốc trang), search index 200. Xem
  [CI/CD](ci-cd.md#bat-github-pages-mot-lan-quan-tri-vien-repository).

## Giới hạn đã biết & rủi ro

1. **Lề mặc định đã thay đổi** sang mẫu chiếm ưu thế đã nghiên cứu L3/R2/T2/B2cm
   (`ctu-primary`); preset `ctu-legacy` (L4/R2,5 cũ) được giữ lại. Thay đổi breaking đã ghi rõ.
2. **Tài sản logo (D10):** `CTU_logo.png` được nhúng từ mẫu khởi đầu hiện có;
   xác minh lại nguồn gốc/giấy phép vẫn là hạng mục cổng phát hành trước khi
   phát hành binary.
3. **Sàn phiên bản Go là 1.26** (`go.mod`), do `golang.org/x/sys` hiện hành thúc đẩy;
   sinh viên không cần Go (dùng binary), nhưng người đóng góp cần toolchain mới.
4. **Trích dẫn 4125/QĐ-ĐHCT đã bị loại bỏ như căn cứ đã xác minh** ở mọi nơi hướng
   tới người dùng (tệp nghiên cứu). README/hướng dẫn nay nêu khung QĐ 3266/2024 +
   khác biệt theo GVHD.
5. `template upgrade` là **chỉ-báo-cáo** (từ chối, exit 1, không chạm tệp) cho đến
   khi tồn tại migration chứng minh được là an toàn, theo thiết kế (đặc tả §8).
6. Định dạng học thuật vượt ngoài preset (ví dụ quy tắc riêng của bộ môn) nằm ngoài
   phạm vi; đầu ra `check` kèm tuyên bố đối chiếu với GVHD.

## Khuyến nghị

**Sẵn sàng gắn tag v0.1.0.** CLI đã merge qua PR #2; nền tảng tài liệu merge qua
PR #3 (`dev`) và PR khuyến mãi #4 (`main`); ma trận CI GitHub xanh trên
ubuntu/windows/macos và bản deploy Pages đã kiểm chứng trực tiếp. Còn lại trước
khi gắn tag: ký duyệt kiểm tra tài sản logo (mục 2). Gắn tag `v0.1.0` kích hoạt
`release.yml` (phát hành GoReleaser).
