# Figures

## figures

What: a figure is an image with a caption, placed where your text discusses it.
When: for diagrams, screenshots, charts, and photos in your thesis.
How: copy the image into `images/`, then write `#figure(image("images/my-chart.png", width: 80%), caption: [My chart])`.
Mistake: a wrong file path, which stops the build, or an image with no caption.
Fix: check the file name and folder match exactly, and give every figure a caption.
