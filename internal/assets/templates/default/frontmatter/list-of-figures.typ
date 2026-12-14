#import "../template/i18n.typ": term
#import "../template/config.typ": settings

#let lang = settings.primary_lang

#heading(level: 1, numbering: none, outlined: true)[#term(lang, "lof")]
#v(1cm)

#show outline.entry: entry => {
  let el = entry.element
  let chap = counter(heading).at(el.location()).first()
  let num = counter(figure).at(el.location()).first()
  link(el.location())[
    #term(lang, "figure") #chap.#num. #el.caption.body
    #box(width: 1fr, repeat[.])
    #counter(page).at(el.location()).first()
  ]
  linebreak()
}

#outline(title: none, target: figure.where(kind: image))
