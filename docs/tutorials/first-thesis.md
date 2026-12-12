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

Answer the wizard (name, student ID, class, title, language, advisor).
Everything lands in `thesis.toml` — the only metadata file you edit.

## 3. Check the skeleton

```bash
ctu-thesis check
```

Expect one warning: the abstract still contains placeholder text.

## 4. Write and preview

Replace the sample chapters under `chapters/`, then:

```bash
ctu-thesis preview
```

## 5. Finish

```bash
ctu-thesis check --strict
ctu-thesis build
```

See [Writing your first chapter](writing-your-first-chapter.md) and
[Completing your thesis](completing-your-thesis.md).
