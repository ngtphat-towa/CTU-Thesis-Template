# Architecture

```mermaid
flowchart TD
    U[Student] --> CLI[ctu-thesis binary]
    CLI --> P[project: create/init]
    CLI --> C[config: thesis.toml]
    CLI --> V[validation]
    CLI --> D[document: typst subprocess]
    CLI --> G[guide: embedded content]
    P --> E[embedded template<br/>internal/assets/templates/default]
    E --> T[Typst compile]
    T --> PDF[output/thesis.pdf]
```

Layering rules:

- `internal/cli` is presentation only (Cobra, Huh prompts, rendering).
- Services (`project`, `config`, `environment`, `validation`, `document`,
  `template`, `guide`) own logic and return coded errors; the CLI maps them
  to exit codes 0/1/2.
- The embedded Typst tree is the **single source of truth** for document
  content — never duplicated into Go strings or shell scripts.
- Installers (`scripts/install.{sh,ps1}`) only install the binary.

See also: [Development architecture](../development/architecture.md).
