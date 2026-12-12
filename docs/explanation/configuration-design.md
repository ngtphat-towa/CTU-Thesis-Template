# Configuration design

Three layers, three owners:

| Layer | Location | Owner |
|---|---|---|
| Thesis metadata | `thesis.toml` (project) | Student |
| CLI preferences | OS config directory | Student (per-user) |
| Academic formatting rules | Embedded presets in `template/config.typ` | Template maintainer |

Design rules:

- `thesis.toml` carries identity + preset selection, **not** raw
  measurements (no margin/font scalars) — presets keep academic rules
  consistent and versionable.
- Both locale tables always exist; the Typst synthesis layer falls back
  per-field, while Go `check` reports primary-locale gaps as warnings.
- Saves are atomic (temp + rename) and deterministic; `configure` validates
  before writing and leaves the file untouched on error.
- Schema changes are additive within v1; breaking changes bump
  `schema_version` with a migration path (see [Versioning](versioning.md)).

Field reference: [Configuration schema](../reference/configuration-schema.md).
