# Configuration design

Two layers, plus the host environment:

| Layer | Location | Owner |
|---|---|---|
| Thesis metadata and preferences | `thesis.toml` (project) | Student |
| Academic formatting rules | Embedded presets in `template/config.typ` | Template maintainer |

There is no per-user OS config layer in v1: all student preferences live in
the project `thesis.toml`. The only host-level location involved is where
`setup` installs Typst itself (environment, not configuration).

Design rules:

- `thesis.toml` carries identity + preset selection. Margins have no
  student scalars (preset-only), but two bounded measurement preferences
  exist: `font_size_pt` (9-16) and `leading_cm` (0-0.6). Presets keep
  academic rules consistent and versionable.
- Generated projects ship both locale tables complete; a hand-edited file
  may omit them, and the Typst synthesis layer tolerates that by falling
  back per-field. Go `check` warns only on primary-locale gaps it checks
  (empty degree/major, short title over 50 chars, keyword count).
- Saves are atomic (temp + rename) and deterministic; `configure` validates
  before writing and leaves the file untouched on error.
- Schema changes are additive within v1. Breaking changes would bump
  `schema_version`; no migration path is implemented in v1 (unsupported
  versions are rejected by `check`). See [Versioning](versioning.md).

Field reference: [Configuration schema](../reference/configuration-schema.md).
