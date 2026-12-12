# Fonts

The template uses **Times New Roman** (text) and **Courier New** (code).
If they are missing, Typst substitutes another font and warns
`unknown font family` — the PDF still builds, but appearance differs.

- `ctu-thesis doctor` reports whether Times New Roman is detected.
- Install fonts **legally** (OS font packages or your institution's font
  license). This project never redistributes proprietary fonts.
- No suitable local font? Use the [Typst web app](https://typst.app/) —
  it bundles suitable fonts, but check the final PDF appearance.

Font warnings alone never fail `ctu-thesis check`.
