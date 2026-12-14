#!/usr/bin/env bash
# Regenerate the sample-thesis previews used on the docs site and README.
#
# Builds the CLI, scaffolds English + Vietnamese sample projects, compiles
# them with Typst, copies the PDFs to docs/assets/, and renders selected
# pages (cover, contents, a table page, references) to PNG snapshots in
# docs/assets/previews/. Requires: go, typst (>= 0.12.0), poppler-utils
# (pdftoppm/pdfinfo/pdftotext), and ImageMagick (convert or magick).
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

for tool in go typst pdftoppm pdfinfo pdftotext; do
    command -v "$tool" >/dev/null 2>&1 || { echo "error: $tool not found on PATH" >&2; exit 1; }
done
CONVERT="$(command -v magick || command -v convert || true)"
[ -n "$CONVERT" ] || { echo "error: ImageMagick (convert or magick) not found" >&2; exit 1; }

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

go build -o "$WORK/ctu-thesis" ./cmd/ctu-thesis

mkdir -p docs/assets/previews

make_sample() {
    lang="$1"; name="$2"; sid="$3"; title="$4"
    proj="$WORK/sample-$lang"
    "$WORK/ctu-thesis" new "$proj" --no-input --language "$lang" \
        --student-name "$name" --student-id "$sid" --title "$title" >/dev/null
    typst compile "$proj/main.typ" "$WORK/sample-$lang.pdf" 2>/dev/null
    cp "$WORK/sample-$lang.pdf" "docs/assets/sample-thesis-$lang.pdf"
}

make_sample en "Nguyen Van An" "B2026001" "E-Commerce Platform"
make_sample vi "Nguyễn Văn An" "B2026001" "Nền tảng thương mại điện tử"

# find_page <pdf> <needle...>: prints first page number whose text contains any needle.
find_page() {
    pdf="$1"; shift
    pages="$(pdfinfo "$pdf" | awk '/^Pages:/ {print $2}')"
    for ((p = 1; p <= pages; p++)); do
        text="$(pdftotext -f "$p" -l "$p" "$pdf" - 2>/dev/null || true)"
        for needle in "$@"; do
            case "$text" in
                *"$needle"*) echo "$p"; return 0 ;;
            esac
        done
    done
    echo ""
}

# find_page_last <pdf> <needle...>: prints last matching page (bibliography
# heading also appears inside the table of contents, so first match is wrong).
find_page_last() {
    pdf="$1"; shift
    pages="$(pdfinfo "$pdf" | awk '/^Pages:/ {print $2}')"
    found=""
    for ((p = 1; p <= pages; p++)); do
        text="$(pdftotext -f "$p" -l "$p" "$pdf" - 2>/dev/null || true)"
        for needle in "$@"; do
            case "$text" in
                *"$needle"*) found="$p" ;;
            esac
        done
    done
    echo "$found"
}

render_page() {
    # render_page <pdf> <lang> <page> <outname>
    pdf="$1"; lang="$2"; page="$3"; out="$4"
    [ -n "$page" ] || { echo "error: page not found for $out" >&2; exit 1; }
    pdftoppm -png -r 150 -f "$page" -l "$page" "$pdf" "$WORK/page-$lang" >/dev/null 2>&1
    src="$(find "$WORK" -maxdepth 1 -name "page-$lang*.png" | head -n 1)"
    "$CONVERT" "$src" -resize 1000x "docs/assets/previews/$out"
    rm -f "$WORK/page-$lang"*.png
    echo "preview: docs/assets/previews/$out (page $page)"
}

for lang in en vi; do
    pdf="$WORK/sample-$lang.pdf"
    cover=1
    if [ "$lang" = "en" ]; then
        toc="$(find_page "$pdf" "TABLE OF CONTENTS" "MỤC LỤC")"
        tablepage="$(find_page "$pdf" "Framework Performance Learning Curve")"
        refspage="$(find_page_last "$pdf" "REFERENCES")"
    else
        toc="$(find_page "$pdf" "MỤC LỤC" "TABLE OF CONTENTS")"
        tablepage="$(find_page "$pdf" "Framework Performance Learning Curve")"
        refspage="$(find_page_last "$pdf" "TÀI LIỆU THAM KHẢO" "REFERENCES")"
    fi
    render_page "$pdf" "$lang" "$cover" "cover-$lang.png"
    render_page "$pdf" "$lang" "$toc" "contents-$lang.png"
    render_page "$pdf" "$lang" "$tablepage" "table-$lang.png"
    render_page "$pdf" "$lang" "$refspage" "references-$lang.png"
done

echo "previews regenerated in docs/assets/previews/"
