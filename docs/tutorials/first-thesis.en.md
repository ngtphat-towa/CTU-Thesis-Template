# Your first thesis

A learning-oriented walkthrough from an empty folder to a compiled PDF.

## 1. Prepare

```bash
ctu-thesis setup
ctu-thesis new my-thesis
cd my-thesis
```

## 2. Configure

```bash
ctu-thesis configure
```

Answer the wizard (name, student ID, class, title, language, academic
year, advisor). Interactive `new` above already asked these questions, so
rerun `configure` only to change answers. Everything lands in
`thesis.toml`, the only profile file you edit for metadata (chapter files
remain your Typst writing).

## 3. Check the skeleton

```bash
ctu-thesis check
```

Expect one warning: the abstract still contains placeholder text.

## 4. Write and preview

Replace the sample chapters under `chapters/`, fill in both abstracts
(`frontmatter/abstract.typ` and the second-language
`frontmatter/abstract-alt.typ`), then:

```bash
ctu-thesis preview
```

## 5. Finish

Only now will `--strict` pass; until the abstracts are replaced it fails
on the placeholder warning by design:

```bash
ctu-thesis check --strict
ctu-thesis build
```

See [Writing your first chapter](writing-your-first-chapter.md) and
[Completing your thesis](completing-your-thesis.md).
