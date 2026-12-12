#!/usr/bin/env python3
"""Validate the built MkDocs site (stdlib only).

Checks:
  1. EN/VI page parity in the Markdown source tree.
  2. Required build outputs exist (index pages, llms.txt, llms-full.txt,
     search indexes).
  3. Every internal href/src in generated HTML resolves to a file in the
     site dir; absolute paths must carry the project-site base prefix.
External links are intentionally not checked here (scheduled workflow).
"""

import argparse
import sys
from html.parser import HTMLParser
from pathlib import Path
from urllib.parse import unquote, urlparse

BASE_PREFIX = "/CTU-Thesis-Template/"


class LinkParser(HTMLParser):
    def __init__(self):
        super().__init__()
        self.links = []

    def handle_starttag(self, tag, attrs):
        for name, value in attrs:
            if name in ("href", "src") and value:
                self.links.append(value)


def check_parity(docs_dir: Path) -> list[str]:
    errors = []
    en = {p for p in docs_dir.rglob("*.md") if not p.name.endswith(".vi.md")}
    vi = {p.with_name(p.name[:-6] + ".md") for p in docs_dir.rglob("*.vi.md")}
    for p in sorted(en - vi):
        errors.append(f"missing VI counterpart: {p}")
    for p in sorted(vi - en):
        errors.append(f"missing EN counterpart: {p}")
    return errors


def check_outputs(site: Path) -> list[str]:
    errors = []
    required = [
        "index.html",
        "vi/index.html",
        "llms.txt",
        "llms-full.txt",
        "search/search_index.json",
    ]
    for rel in required:
        if not (site / rel).is_file():
            errors.append(f"missing build output: {rel}")
    return errors


def resolve(site: Path, page: Path, url: str) -> str | None:
    """Return an error string, or None when the link resolves."""
    url = url.strip()
    if not url or url.startswith(("#", "mailto:", "tel:", "javascript:")):
        return None
    parsed = urlparse(url)
    if parsed.scheme in ("http", "https"):
        return None  # external: checked on schedule, not here
    path = unquote(parsed.path)
    if not path:
        return None
    if path.startswith("/"):
        if not path.startswith(BASE_PREFIX):
            return f"absolute path escapes project base {BASE_PREFIX!r}: {url}"
        target = site / path[len(BASE_PREFIX):]
    else:
        target = (page.parent / path).resolve()
        try:
            target.relative_to(site.resolve())
        except ValueError:
            return f"relative link escapes site dir: {url}"
    if target.is_dir():
        target = target / "index.html"
    if not target.exists():
        return f"broken internal link: {url}"
    return None


def check_links(site: Path) -> list[str]:
    errors = []
    for html in sorted(site.rglob("*.html")):
        parser = LinkParser()
        parser.feed(html.read_text(encoding="utf-8", errors="ignore"))
        for link in parser.links:
            err = resolve(site, html, link)
            if err:
                errors.append(f"{html.relative_to(site)}: {err}")
                if len(errors) >= 30:
                    return errors + ["… (truncated at 30)"]
    return errors


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--site-dir", default="site")
    ap.add_argument("--docs-dir", default="docs")
    args = ap.parse_args()
    site = Path(args.site_dir)
    docs = Path(args.docs_dir)

    errors = []
    errors += check_parity(docs)
    if not site.is_dir():
        print(f"site dir not found: {site} (build first: task docs:build)", file=sys.stderr)
        return 1
    errors += check_outputs(site)
    errors += check_links(site)

    if errors:
        print("docs check FAILED:")
        for e in errors:
            print(f"  - {e}")
        return 1
    print("docs check OK (parity, required outputs, internal links, base path)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
