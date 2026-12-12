#import "../template/i18n.typ": term
#import "../template/config.typ": info, settings

#let lang = settings.primary_lang
#let data = info.at(lang)

#heading(level: 1, numbering: none, outlined: true)[#term(lang, "commitment_title")]
#v(1cm)
#set align(left)
#set par(first-line-indent: 1cm, justify: true)

#if lang == "vi" [
  Tôi xin cam đoan đề tài "#data.thesis.title" do tôi, #data.student.name (#data.student.id), thực hiện dưới sự hướng dẫn của #data.advisor.name. Luận văn này là công trình nghiên cứu của tôi; các kết quả, số liệu và trích dẫn trong luận văn đều trung thực và có nguồn rõ ràng. Tôi xin chịu trách nhiệm về tính liêm chính học thuật của luận văn này theo quy định của Đại học Cần Thơ.
] else [
  I hereby commit that the thesis "#data.thesis.title" was carried out by me, #data.student.name (#data.student.id), under the guidance of #data.advisor.name. This thesis is my own research work; all results, data and citations are truthful and clearly sourced. I take responsibility for the academic integrity of this thesis in accordance with Can Tho University regulations.
]

#v(2cm)
#set align(right)
#set par(first-line-indent: 0cm)
#data.thesis.location, #data.thesis.date

#v(2cm)
#data.student.name
#pagebreak()
