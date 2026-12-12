#import "../template/i18n.typ": term
#import "../template/config.typ": info, settings

// Second-language abstract (the other language of settings.primary_lang).
#let lang = settings.primary_lang
#let other = if lang == "vi" { "en" } else { "vi" }
#let data = info.at(other)

#heading(level: 1, numbering: none, outlined: true)[#term(other, "abstract_title")]
#v(1cm)
#set align(left)
#set par(first-line-indent: 1cm, justify: true)

#if other == "vi" [
  Viết tóm tắt bằng tiếng Việt tại đây (200-350 từ): vấn đề nghiên cứu, mục tiêu và phương pháp, kết quả chính, kết luận. Nội dung phải tương ứng với bản tóm tắt bằng ngôn ngữ chính.
] else [
  Write the abstract in this language here (200-350 words): research problem, objectives and method, main results, conclusions. It must correspond to the abstract in the primary language.
]

#v(1cm)
#set text(style: "normal")
#par(first-line-indent: 0cm)[
  *#term(other, "keywords_label")* #data.keywords.join(", ")
]

#pagebreak()
