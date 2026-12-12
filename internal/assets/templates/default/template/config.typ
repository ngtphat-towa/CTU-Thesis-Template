// ============================================================================
// CONFIG LOADER — reads thesis.toml (student-owned) and synthesizes the
// `info` / `settings` contract consumed by main.typ, template/ctu-styles.typ
// and frontmatter/*.typ. Missing localized fields fall back to the primary
// locale so `info.at(lang).…` never hard-fails; `ctu-thesis check` reports gaps.
// ============================================================================

#let raw = toml("../thesis.toml")

#let _locales = raw.at("locales", default: (:))
#let _en = _locales.at("en", default: (:))
#let _vi = _locales.at("vi", default: (:))
#let _lang = raw.thesis.at("language", default: "en")
#let _primary = if _lang == "vi" { _vi } else { _en }

#let _locale(loc, primary) = (
  student: (
    name: raw.student.name,
    id: raw.student.student_id,
    class: loc.at("class", default: raw.student.at("class", default: "")),
    major: loc.at("major", default: primary.at("major", default: "")),
    program: loc.at("program", default: primary.at("program", default: "")),
  ),
  advisor: (name: raw.advisor.name),
  thesis: (
    title: raw.thesis.title,
    short_title: loc.at("short_title", default: primary.at("short_title", default: raw.thesis.title)),
    date: loc.at("date", default: primary.at("date", default: "")),
    location: loc.at("location", default: primary.at("location", default: "Can Tho")),
    degree: loc.at("degree", default: primary.at("degree", default: "")),
  ),
  keywords: loc.at("keywords", default: primary.at("keywords", default: ())),
  abbreviations: loc.at("abbreviations", default: primary.at("abbreviations", default: ())),
)

#let info = (
  en: _locale(_en, _primary),
  vi: _locale(_vi, _primary),
)

#let _fmt = raw.at("format", default: (:))
#let _ruleset = _fmt.at("ruleset", default: "ctu-primary")
#let _margins = if _ruleset == "ctu-legacy" {
  (left: 4cm, right: 2.5cm, top: 2.5cm, bottom: 2.5cm)
} else {
  (left: 3cm, right: 2cm, top: 2cm, bottom: 2cm)
}

#let settings = (
  primary_lang: _lang,
  border_color: rgb("#003399"),
  accent_color: rgb("#00539F"),
  citation_style: _fmt.at("citation_style", default: "ieee"),
  running_title: _fmt.at("running_title", default: false),
  format: (
    font: "Times New Roman",
    font_size: _fmt.at("font_size_pt", default: 13) * 1pt,
    leading: _fmt.at("leading_cm", default: 0.25) * 1cm,
    line_spacing: 1.2,
    margins: _margins,
    paragraph_indent: 1cm,
    abstract_words: (200, 350),
  ),
)
