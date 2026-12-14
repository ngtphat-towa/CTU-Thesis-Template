# CTU Thesis CLI | Mẫu Luận Văn ĐHCT

[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Typst](https://img.shields.io/badge/made_with-Typst-239dad.svg)](https://typst.app/)
[![CTU](https://img.shields.io/badge/Can_Tho-University-003399.svg)](https://www.ctu.edu.vn/)
[![Release](https://img.shields.io/github/v/release/phatngth-dev/CTU-Thesis-Template)](https://github.com/phatngth-dev/CTU-Thesis-Template/releases)
[![Docs](https://img.shields.io/badge/docs-phatngth--dev.github.io-blue)](https://phatngth-dev.github.io/CTU-Thesis-Template/)

[Tiếng Việt](#tiếng-việt) | [English](#english) | [Trang tài liệu / Documentation](https://phatngth-dev.github.io/CTU-Thesis-Template/)

**Từ khóa / Keywords:** luận văn tốt nghiệp, mẫu luận văn Typst, ĐHCT, Đại học Cần Thơ, Can Tho University, CTU thesis template, Typst thesis, graduation thesis, LaTeX alternative, academic writing

> **Miễn trừ trách nhiệm:** Mẫu này dựa trên các nguồn chính thức của ĐHCT
> (đặc biệt là khung quy định học vụ QĐ 3266/QĐ-ĐHCT, 2024). Tính đến
> tháng 12/2026, chưa xác minh được quyết định trình bày luận văn toàn trường
> cho giai đoạn 2025–2026 hay quy định định dạng riêng của Trường CNTT-TT,
> quy định có thể khác tùy bộ môn. **Luôn đối chiếu định dạng cuối cùng với
> giảng viên hướng dẫn.** Kiểm tra tự động (`ctu-thesis check`) không đảm bảo
> luận văn được trường chấp nhận.
> Xem [Nghiên cứu chuẩn ĐHCT](https://phatngth-dev.github.io/CTU-Thesis-Template/explanation/ctu-standard-research/).

> **Disclaimer:** This template follows CTU primary sources (notably the
> QĐ 3266/QĐ-ĐHCT academic-affairs framework, 2024). No university-wide
> presentation-format decision for 2025–2026 and no CICT-specific format
> regulation could be verified as of December 2026, departments vary.
> **Always verify the final format with your advisor.** Automated checks
> (`ctu-thesis check`) never guarantee university acceptance.

---

<a name="tiếng-việt"></a>
## Tiếng Việt

**CTU Thesis CLI** giúp bạn tạo và quản lý toàn bộ luận văn tốt nghiệp Đại học
Cần Thơ: Typst đảm nhiệm việc trình bày và biên dịch ở phía dưới.

### Cài đặt

Linux/macOS:

```bash
curl -fsSL https://raw.githubusercontent.com/phatngth-dev/CTU-Thesis-Template/main/scripts/install.sh | bash
```

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/phatngth-dev/CTU-Thesis-Template/main/scripts/install.ps1 | iex
```

Trình cài đặt chỉ đưa binary `ctu-thesis` vào thư mục người dùng và kiểm tra
SHA-256. Không cần cài Go, Python, Node.js hay Task.

### Quy trình làm việc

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
ctu-thesis update --check        # kiểm tra bản mới hơn (update cài, --version để hạ cấp)
ctu-thesis locale set vi         # đổi ngôn ngữ dự án (en|vi)
ctu-thesis guide figures --lang vi   # hướng dẫn tích hợp sẵn
ctu-thesis doctor                # chẩn đoán môi trường Typst/font
ctu-thesis version               # phiên bản CLI/mẫu/schema/quy tắc
```

### Nguyên tắc hoạt động

- **Một mẫu chuẩn duy nhất** được nhúng trong binary
  (`internal/assets/templates/default/`); mọi dự án tạo ra đều sao chép nguyên mẫu này.
- **Sinh viên chỉ sửa `thesis.toml`** (họ tên, MSSV, đề tài, GVHD, ngôn ngữ,
  kiểu trích dẫn, preset định dạng). Typst đọc trực tiếp bằng `toml()`;
  `ctu-thesis configure` cung cấp wizard để bạn không phải sửa cấu hình Typst bằng tay.
- **Preset định dạng** do người bảo trì mẫu quản lý: `ctu-primary`
  (lề trái 3cm, các lề còn lại 2cm, Times New Roman 13pt, mẫu chiếm ưu thế
  trong các nguồn chính thức của ĐHCT) là mặc định; `ctu-legacy` (lề trái 4cm,
  còn lại 2,5cm) dành cho tương thích. Bộ môn/GVHD có thể khác, hãy xác nhận với GVHD.
- **Kiểm tra** (`check`) bao quát cấu trúc dự án, cấu hình, tóm tắt,
  trích dẫn so với `backmatter/bibliography.bib`, đường dẫn hình và
  (khi có Typst) biên dịch thật, kèm gợi ý sửa trỏ tới các chủ đề
  `ctu-thesis guide …`.

### Yêu cầu

- Binary `ctu-thesis` (ở trên), hoặc tự build từ mã nguồn (Go ≥ 1.26, xem mục Phát triển).
- Typst ≥ 0.12.0 để build PDF tại máy, `ctu-thesis setup` có thể cài ở mức người dùng
  khi bạn đồng ý, hoặc dùng [Typst web app](https://typst.app/).
- Nên có font Times New Roman; thiếu font chỉ gây cảnh báo.

### Phát triển

```bash
go install github.com/go-task/task/v3/cmd/task@latest   # chỉ cho phát triển
task ci        # kiểm tra format + vet + test + biên dịch mẫu (en/vi)
task smoke     # build binary, tạo dự án tạm, kiểm tra nội dung
task docs:check   # kiểm tra trang tài liệu (parity EN/VI, liên kết, llms.txt)
```

Xem [CONTRIBUTING.md](CONTRIBUTING.md), [CHANGELOG.md](CHANGELOG.md) và
[trang tài liệu](https://phatngth-dev.github.io/CTU-Thesis-Template/).

### Xem trước

<p>
  <img src="docs/assets/previews/cover-vi.png" width="49%" alt="Trang bìa luận văn tiếng Việt">
  <img src="docs/assets/previews/cover-en.png" width="49%" alt="English thesis cover">
</p>

Ảnh chụp thật từ dự án mẫu đã biên dịch. Xem thêm trong [trang tài liệu](https://phatngth-dev.github.io/CTU-Thesis-Template/previews/).

### Hỏi đáp nhanh

**Hỏi: Tôi chưa biết Typst thì bắt đầu từ đâu?**
Đáp: Cài CLI rồi chạy `ctu-thesis setup`, `ctu-thesis new`, `ctu-thesis configure` (wizard bằng tiếng Anh hoặc Việt theo ngôn ngữ tài liệu bạn đọc). Các chương mẫu trong Typst là điểm bắt đầu; xem [Hướng dẫn từng bước](https://phatngth-dev.github.io/CTU-Thesis-Template/tutorials/first-thesis/).

**Hỏi: Cần cài gì trước?**
Đáp: Chỉ cần binary `ctu-thesis` và Typst ≥ 0.12.0 để build PDF tại máy (setup có thể cài Typst ở mức người dùng), hoặc dùng Typst web app.

**Hỏi: Cập nhật và hạ cấp phiên bản thế nào?**
Đáp: `ctu-thesis update --check` để kiểm tra, `ctu-thesis update` để nâng cấp, `--version <x.y.z>` để cài bản cụ thể (kể cả hạ cấp). Binary cũ hơn v0.3.0 chưa có lệnh này; hãy cài lại bằng lệnh cài đặt ở trên.

---

<a name="english"></a>
## English

**CTU Thesis CLI** creates and manages your whole Can Tho University graduation
thesis powered by Typst.

### Install

Linux/macOS:

```bash
curl -fsSL https://raw.githubusercontent.com/phatngth-dev/CTU-Thesis-Template/main/scripts/install.sh | bash
```

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/phatngth-dev/CTU-Thesis-Template/main/scripts/install.ps1 | iex
```

Installers only place the `ctu-thesis` binary in a user directory and verify
its SHA-256 checksum. No Go, Python, Node.js, or Task installation needed.

### Workflow

```bash
ctu-thesis setup                 # one-time: check/install Typst (>= 0.12.0)
ctu-thesis new my-thesis         # create a project (wizard, or flags below)
ctu-thesis new my-thesis --no-input --language en \
    --student-name "Nguyen Van A" --student-id B2026001 --title "My Thesis"
cd my-thesis
ctu-thesis configure             # edit thesis.toml (name, title, advisor, language)
ctu-thesis check                 # validate structure / config / references / compile
ctu-thesis preview               # live recompilation while writing
ctu-thesis build                 # final PDF -> output/thesis.pdf
ctu-thesis update --check        # check for a newer release (update installs, --version downgrades)
ctu-thesis locale set en         # switch project language (en|vi)
ctu-thesis guide figures         # built-in student guide (en/vi)
ctu-thesis doctor                # diagnose Typst/fonts environment
ctu-thesis version               # CLI, template, schema, ruleset versions
```

### How it works

- **One canonical template** is embedded in the binary
  (`internal/assets/templates/default/`); generated projects copy it verbatim.
- **Students edit `thesis.toml` only** (name, ID, title, advisor, language,
  citation style, formatting preset). Typst reads it directly via `toml()`;
  `ctu-thesis configure` provides the wizard so you never hand-edit Typst config.
- **Formatting presets** are maintainer-owned: `ctu-primary` (margins
  L3/R2/T2/B2 cm, Times New Roman 13pt, the dominant pattern in CTU primary
  sources) is the default; `ctu-legacy` (L4/R2.5 cm) is kept for parity.
  Your department/advisor may differ, verify with them.
- **Validation** (`check`) covers project structure, configuration, abstract
  placeholder/word-count, citations vs `backmatter/bibliography.bib`, image
  paths, and (when Typst is present) an actual compile, with fix suggestions
  pointing at `ctu-thesis guide …` topics.

### Requirements

- The `ctu-thesis` binary (above), or build from source (Go ≥ 1.26, see below).
- Typst ≥ 0.12.0 for local PDF builds, `ctu-thesis setup` can install it
  user-level with your consent, or use the [Typst web app](https://typst.app/).
- Times New Roman font is recommended; missing fonts produce warnings only.

### Develop

```bash
go install github.com/go-task/task/v3/cmd/task@latest   # dev only, or any task runner
task ci        # fmt-check + vet + tests + template compile checks (en/vi)
task smoke     # build binary, scaffold a temp project, assert contents
task docs:check   # documentation checks (EN/VI parity, links, llms.txt)
```

See [CONTRIBUTING.md](CONTRIBUTING.md), [CHANGELOG.md](CHANGELOG.md), and the
[documentation site](https://phatngth-dev.github.io/CTU-Thesis-Template/).

### Preview

<p>
  <img src="docs/assets/previews/cover-vi.png" width="49%" alt="Vietnamese thesis cover">
  <img src="docs/assets/previews/cover-en.png" width="49%" alt="English thesis cover">
</p>

Real snapshots from a compiled sample project. See the [documentation preview page](https://phatngth-dev.github.io/CTU-Thesis-Template/en/previews/).

### FAQ

**Q: I have never used Typst. Where do I start?**
A: Install the CLI, then run `ctu-thesis setup`, `ctu-thesis new`, and `ctu-thesis configure` (the wizard asks for your details in plain questions). The sample Typst chapters are your starting point; see the [step-by-step tutorial](https://phatngth-dev.github.io/CTU-Thesis-Template/en/tutorials/first-thesis/).

**Q: What do I need to install first?**
A: Only the `ctu-thesis` binary plus Typst ≥ 0.12.0 for local PDF builds (`setup` can install Typst per-user), or use the Typst web app instead.

**Q: How do I update or downgrade?**
A: `ctu-thesis update --check` reports availability, `ctu-thesis update` installs the latest, and `--version <x.y.z>` installs a specific release (downgrades included). Binaries older than v0.3.0 have no `update` command; upgrade those by rerunning the install command above.

---

## License / Giấy phép

MIT, see [LICENSE](LICENSE). If you use this template academically, please cite
it using [CITATION.cff](CITATION.cff).
