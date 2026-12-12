---
description: "Tham chiếu đầy đủ các lệnh CTU Thesis CLI: new, init, configure, setup, doctor, check, preview, build, guide, template, update, locale, version."
---

# Lệnh CLI (Tiếng Việt)

Trang này là bản chụp trợ giúp của từng lệnh (CLI hiện chỉ có trợ giúp tiếng Anh). Cấu trúc lệnh giống hệt bản tiếng Anh.

## `ctu-thesis`

```text
CTU Thesis CLI helps you create and complete a Can Tho University
graduation thesis with Typst doing the typesetting underneath.

Start with:  ctu-thesis new my-thesis

Usage:
  ctu-thesis [command]

Available Commands:
  build       Generate the final thesis PDF
  check       Validate thesis structure, config, references and compilation
  completion  Generate the autocompletion script for the specified shell
  configure   Configure thesis metadata in thesis.toml
  doctor      Diagnose the writing environment (read-only)
  guide       Show student guidance topics
  help        Help about any command
  init        Initialize a thesis project in an existing directory
  locale      Show or change the project language (localization)
  new         Create a new thesis project
  preview     Live-preview the thesis (recompiles on every save)
  setup       Prepare the writing environment (Typst + fonts check)
  template    Inspect template version and updates
  update      Check for and install a newer (or chosen older) release
  version     Show CLI, template, schema and ruleset versions

Flags:
  -h, --help   help for ctu-thesis

Use "ctu-thesis [command] --help" for more information about a command.
```

## `ctu-thesis new`

```text
Create a complete thesis project from the embedded CTU template.

Without flags on an interactive terminal, a wizard asks for your details.
Use --no-input with flags for scripting:

  ctu-thesis new my-thesis --no-input --language vi \
      --student-name "Nguyen Van A" --student-id B2026001 \
      --title "My Thesis"

Usage:
  ctu-thesis new <dir> [flags]

Examples:
  ctu-thesis new my-thesis
  ctu-thesis new my-thesis --no-input --language en --title "My Thesis"

Flags:
      --academic-year string    academic year, e.g. 2026-2027
      --advisor-name string     advisor name
      --citation-style string   citation style: ieee or apa
      --class string            student class
      --dry-run                 show what would be created, write nothing
      --font-size float         body font size in pt (9-16, default 13)
      --force                   overwrite an existing non-empty directory
  -h, --help                    help for new
      --language string         primary language: en or vi
      --leading-cm float        extra line spacing in cm (0-0.6, default 0.25)
      --no-input                do not prompt; use flags/defaults
      --ruleset string          formatting ruleset preset: ctu-primary or ctu-legacy
      --student-id string       student ID, e.g. B2026001
      --student-name string     student full name
      --title string            thesis title
```

## `ctu-thesis init`

```text
Initialize the current (or --dir) directory as a thesis project.
Missing template files are created; existing files, including your
thesis.toml, are never overwritten. Safe to run repeatedly.

Usage:
  ctu-thesis init [flags]

Examples:
  ctu-thesis init
  ctu-thesis init --dir my-thesis --no-input --language vi

Flags:
      --academic-year string    academic year, e.g. 2026-2027
      --advisor-name string     advisor name
      --citation-style string   citation style: ieee or apa
      --class string            student class
      --dir string              target directory (default ".")
      --font-size float         body font size in pt (9-16, default 13)
  -h, --help                    help for init
      --language string         primary language: en or vi
      --leading-cm float        extra line spacing in cm (0-0.6, default 0.25)
      --no-input                do not prompt; use flags/defaults
      --ruleset string          formatting ruleset preset: ctu-primary or ctu-legacy
      --student-id string       student ID, e.g. B2026001
      --student-name string     student full name
      --title string            thesis title
```

## `ctu-thesis configure`

```text
Edit thesis.toml: interactively (wizard on a terminal) or with flags.

  ctu-thesis configure
  ctu-thesis configure --no-input --title "New Title" --language vi

With --no-input you must pass at least one flag to change.

Usage:
  ctu-thesis configure [flags]

Examples:
  ctu-thesis configure --no-input --student-name "Nguyen Van A" --student-id B2026001

Flags:
      --academic-year string    academic year, e.g. 2026-2027
      --advisor-name string     advisor name
      --citation-style string   citation style: ieee or apa
      --class string            student class
      --dir string              project directory containing thesis.toml (default ".")
      --font-size float         body font size in pt (9-16, default 13)
  -h, --help                    help for configure
      --language string         primary language: en or vi
      --leading-cm float        extra line spacing in cm (0-0.6, default 0.25)
      --no-input                do not prompt; require flags
      --ruleset string          formatting ruleset preset: ctu-primary or ctu-legacy
      --student-id string       student ID, e.g. B2026001
      --student-name string     student full name
      --title string            thesis title
```

## `ctu-thesis setup`

```text
Check for Typst (>= 0.12.0) and the Times New Roman font.

On an interactive terminal, setup offers to install Typst into
~/.local/bin (no administrator rights, nothing downloaded without your
explicit confirmation). With --no-input it only checks and prints
manual instructions, it installs nothing.

Usage:
  ctu-thesis setup [flags]

Examples:
  ctu-thesis setup
  ctu-thesis setup --no-input

Flags:
  -h, --help       help for setup
      --no-input   check only; never prompt or install
```

## `ctu-thesis doctor`

```text
Check operating system, Typst installation/version, and fonts.
Doctor never modifies your system. Run "ctu-thesis setup" to fix problems.

Usage:
  ctu-thesis doctor [flags]

Examples:
  ctu-thesis doctor

Flags:
  -h, --help   help for doctor
```

## `ctu-thesis check`

```text
Validate the thesis project in --dir (default: current directory).

Severity: errors fail validation; warnings fail only with --strict.
Automated checks cannot guarantee university acceptance, always verify
the final format with your advisor.

Usage:
  ctu-thesis check [flags]

Examples:
  ctu-thesis check
  ctu-thesis check --strict

Flags:
      --dir string   project directory to validate (default ".")
  -h, --help         help for check
      --no-compile   skip the Typst compilation check
      --strict       treat warnings as failures
```

## `ctu-thesis preview`

```text
Start Typst watch mode for this project: the PDF rebuilds on every
save. Press Ctrl-C to stop. Only one preview may run per project.

Usage:
  ctu-thesis preview [flags]

Examples:
  ctu-thesis preview

Flags:
      --dir string      project directory (default ".")
  -h, --help            help for preview
      --output string   output PDF path (default: output/thesis.pdf)
```

## `ctu-thesis build`

```text
Compile the thesis to PDF (default: output/thesis.pdf).

Configuration is validated first and Typst is invoked for you,
you never need raw typst commands.

Usage:
  ctu-thesis build [flags]

Examples:
  ctu-thesis build
  ctu-thesis build --output final/thesis.pdf

Flags:
      --dir string      project directory (default ".")
  -h, --help            help for build
      --output string   output PDF path (default: output/thesis.pdf)
```

## `ctu-thesis guide`

```text
Print built-in student guidance (English or Vietnamese).

With no topic, lists all topics. With a topic, prints that guide.
Language defaults to your project thesis.toml when run inside a
project, otherwise English; override with --lang.

Usage:
  ctu-thesis guide [topic] [flags]

Examples:
  ctu-thesis guide
  ctu-thesis guide figures
  ctu-thesis guide citations --lang vi

Flags:
  -h, --help          help for guide
      --lang string   guide language: en or vi (default "en")
```

## `ctu-thesis template`

```text
Show the template version installed in this project vs the version
bundled with this CLI. Bare "template" is shorthand for "template status".

Template upgrades are never applied automatically in this version,
your files are reported on, never silently overwritten.

Usage:
  ctu-thesis template [flags]
  ctu-thesis template [command]

Examples:
  ctu-thesis template status

Available Commands:
  status      Show installed vs bundled template version
  upgrade     Upgrade project template (not yet available)

Flags:
      --dir string   project directory (default ".")
  -h, --help         help for template

Use "ctu-thesis template [command] --help" for more information about a command.
```

## `ctu-thesis update`

```text
Check GitHub Releases for a newer ctu-thesis version and, after
confirmation, download, checksum-verify, and install it over the
current executable.

  ctu-thesis update                 update to the latest release
  ctu-thesis update --check         only report availability
  ctu-thesis update --version 0.1.0 install a specific version (downgrade allowed)
  ctu-thesis update --force         reinstall the current version

With --no-input, no confirmation is asked. A failed download or checksum
leaves the current binary untouched.

Usage:
  ctu-thesis update [flags]

Examples:
  ctu-thesis update --check
  ctu-thesis update --no-input

Flags:
      --check            only check whether an update is available
      --force            reinstall even if already at the target version
  -h, --help             help for update
      --no-input         do not ask for confirmation
      --version string   install this specific version instead of latest (downgrade allowed)
```

## `ctu-thesis locale`

```text
Show the thesis language configured in thesis.toml, or change it
with "locale set en|vi". Changing the language switches captions,
headings and front matter on the next build; localized fields that are
empty fall back to the other locale instead of breaking the compile.

Usage:
  ctu-thesis locale [flags]
  ctu-thesis locale [command]

Examples:
  ctu-thesis locale
  ctu-thesis locale set vi

Available Commands:
  set         Set the project language

Flags:
      --dir string   project directory (default ".")
  -h, --help         help for locale

Use "ctu-thesis locale [command] --help" for more information about a command.
```

## `ctu-thesis version`

```text
Show CLI, template, schema and ruleset versions

Usage:
  ctu-thesis version [flags]

Flags:
  -h, --help   help for version
```

## `ctu-thesis template status`

```text
Show installed vs bundled template version

Usage:
  ctu-thesis template status [flags]

Flags:
  -h, --help   help for status

Global Flags:
      --dir string   project directory (default ".")
```

## `ctu-thesis template upgrade`

```text
Upgrade project template (not yet available)

Usage:
  ctu-thesis template upgrade [flags]

Flags:
  -h, --help   help for upgrade

Global Flags:
      --dir string   project directory (default ".")
```

Chưa khả dụng: `template upgrade` giải thích rằng không có gì bị thay đổi và
thoát với mã 1. Nâng cấp mẫu (sao lưu trước, báo cáo xung đột) là công việc
tương lai; `template status` là đường kiểm tra được hỗ trợ hiện nay.

## `ctu-thesis locale set`

```text
Set the project language

Usage:
  ctu-thesis locale set <en|vi> [flags]

Flags:
  -h, --help   help for set

Global Flags:
      --dir string   project directory (default ".")
```

## `ctu-thesis completion` và `ctu-thesis help`

Cobra tự sinh (hoàn thiện lệnh shell và danh sách trợ giúp), không có cờ
riêng cho dự án. `ctu-thesis help <lệnh>` in cùng văn bản như
`ctu-thesis <lệnh> --help`.

## Đầu ra `ctu-thesis version`

```text
ctu-thesis (CLI)     0.2.0
template version      1.1.0
config schema         1
academic ruleset      ctu-primary/1
```

(Giá trị trên là ví dụ đã đóng dấu phát hành; bản build local có thể báo
phiên bản CLI dạng `-dev`. Xem `ctu-thesis version --help` ở trên.)

## `ctu-thesis update --version`

`--version` chấp nhận cả hai dạng `0.1.0` và `v0.1.0`.

## Giá trị mặc định của cờ số học

`--font-size` và `--leading-cm` dùng `0` làm dấu “chưa đặt”: truyền
`--font-size` sẽ đặt `format.font_size_pt`, truyền `--leading-cm` sẽ đặt
`format.leading_cm`; bỏ qua cả hai giữ mặc định của mẫu (13pt, 0,25cm).
Vì `0` nghĩa là chưa đặt, hai tùy chọn này không đặt được đúng `0` qua cờ
CLI (hãy sửa trực tiếp `thesis.toml` cho trường hợp đó, sau khi kiểm tra
validation chấp nhận).
