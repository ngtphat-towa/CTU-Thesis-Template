# Common problems

Start with diagnostics:

```bash
ctu-thesis doctor     # Typst + fonts + OS
ctu-thesis check      # project structure/config/references/compile
ctu-thesis guide            # lists all guide topics (compilation-errors, fonts, missing-references, ...)
```

| Symptom | Likely section |
|---|---|
| `ctu-thesis` command not found | [Installation](installation.md), PATH after install |
| Typst missing / too old | [Environment setup](../getting-started/environment-setup.md) |
| Compile errors in the PDF | [Compilation](compilation.md) |
| Wrong-looking fonts | [Fonts](fonts.md) |
| Missing citation errors | [References](references.md) |
| Preview does not update | restart preview; check only one instance runs. On Windows a stale `.ctu-thesis/preview.lock` blocks preview until deleted by hand ([Preview guide](../guides/preview.md)) |
