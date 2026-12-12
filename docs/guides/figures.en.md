# Figures

## figures

What: a figure is an image with a caption, placed where your text discusses it.
When: for diagrams, screenshots, charts, and photos in your thesis.
How: copy the image into `images/`, then write `#figure(image("../../../images/my-chart.png", width: 80%), caption: [My chart]) <fig-my-chart>` from a leaf file such as `chapters/part2/chapter1/01-background-intro.typ` (image paths resolve relative to the file containing them, so adjust the `../` depth to your location), and reference it in text as `@fig-my-chart`.
Mistake: a wrong file path, which stops the build, or an image with no caption or label.
Fix: check the file name and relative depth match exactly, and give every figure a caption and a `<fig-...>` label.
