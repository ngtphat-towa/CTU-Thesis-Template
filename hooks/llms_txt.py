"""MkDocs hook: generate llms.txt and llms-full.txt at the site root.

Summaries come from each page's first paragraph (plain-text, short);
llms-full.txt concatenates the English Markdown sources in nav order.
No content is duplicated by hand — everything derives from the
canonical documentation source at build time.
"""

import re
from pathlib import Path


def _first_paragraph(body: str) -> str:
    lines = []
    for line in body.splitlines():
        s = line.strip()
        if s.startswith("#") or s.startswith("<!--"):
            if lines:
                break
            continue
        if not s:
            if lines:
                break
            continue
        if s.startswith(("!", "|", "-", "*", ">", "```")):
            if lines:
                break
            continue
        lines.append(s)
    text = " ".join(lines)
    text = re.sub(r"\[([^\]]+)\]\([^)]*\)", r"\1", text)
    text = re.sub(r"[*_`>#-]", "", text).strip()
    return (text[:220].rstrip() + "…") if len(text) > 220 else text


def _walk(nav_items):
    for item in nav_items or []:
        if getattr(item, "children", None):
            yield from _walk(item.children)
        elif getattr(item, "file", None) is not None:
            yield item


def on_post_build(config):
    site_dir = Path(config["site_dir"])
    pages = []
    seen = set()
    for item in _walk(config["nav"]):
        dest = item.file.dest_uri
        if dest in seen:
            continue
        seen.add(dest)
        title = getattr(item, "title", None) or item.file.name
        src = Path(item.file.src_path)
        summary = ""
        if src.exists():
            summary = _first_paragraph(src.read_text(encoding="utf-8"))
        pages.append((title, dest, summary, src))

    site_url = config["site_url"].rstrip("/")
    lines = [
        "# CTU Thesis Template",
        "",
        "> CTU Thesis CLI documentation: create, configure, validate, preview "
        "and build a Can Tho University graduation thesis without learning Typst.",
        "",
        "## Pages",
        "",
    ]
    for title, dest, summary, _ in pages:
        url = f"{site_url}/{dest}"
        lines.append(f"- [{title}]({url}): {summary}" if summary else f"- [{title}]({url})")
    lines.append("")
    lines.append(
        "Note: English is the default language; Vietnamese mirrors live under "
        "`/vi/`. Formatting presets are defaults — departments/advisors vary; "
        "automated validation never guarantees university acceptance."
    )
    (site_dir / "llms.txt").write_text("\n".join(lines) + "\n", encoding="utf-8")

    full = [
        "# CTU Thesis Template — full documentation (English)",
        "",
        "Generated from the canonical MkDocs sources by hooks/llms_txt.py.",
        "",
    ]
    for title, dest, _, src in pages:
        if src.exists():
            full.append(f"\n\n## {title} ({dest})\n")
            full.append(src.read_text(encoding="utf-8"))
    (site_dir / "llms-full.txt").write_text("\n".join(full), encoding="utf-8")
