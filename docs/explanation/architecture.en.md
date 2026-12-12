---
description: "CTU Thesis CLI architecture: Go packages, the embedded Typst template, and the config-to-PDF flow."
---

# Architecture

```mermaid
flowchart TD
    U[Student] --> CLI[ctu-thesis binary]
    CLI --> P[project: create/init]
    CLI --> C[config: thesis.toml]
    CLI --> V[validation]
    CLI --> D[document: typst subprocess]
    CLI --> G[guide: embedded content]
    CLI --> UP[update: self-update]
    P --> E[embedded template<br/>internal/assets/templates/default]
    E --> T[Typst compile]
    T --> PDF[output/thesis.pdf]
```

Layering rules:

- `internal/cli` wires Cobra commands [12] and owns presentation (Huh prompts,
  rendering) plus some orchestration: preview subprocess/lock handling,
  locale/configure load-validate-save flows, and update confirmation.
- Services (`project`, `config`, `environment`, `validation`, `document`,
  `template`, `guide`, `update`, `assets`, `version`) own domain logic and
  return errors; the CLI maps them to exit codes (0 success, 1 operational
  failure, 2 usage error only). Coded findings (`Issue.Code`, validation
  `RuleID`) are a config/validation feature, not a universal error type.
- The embedded Typst tree is the **single source of truth** for document
  content, never duplicated into Go strings or shell scripts. One
  exception to keep in sync: `thesis.toml` defaults exist both in Go
  (`config.Defaults`) and in the embedded example TOML.
- Installers (`scripts/install.{sh,ps1}`) only install the binary.

See also: [Development architecture](../development/architecture.md).
