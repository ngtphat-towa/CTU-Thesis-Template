# Versioning

Four independent versions, never conflate them:

| Version | Meaning | Source |
|---|---|---|
| CLI version | `ctu-thesis` binary release | Git tag via GoReleaser ldflags (stamps this var only) |
| Template version | Embedded Typst tree revision | stamped into projects (`.ctu-thesis/template-version`) |
| Config schema | `thesis.toml` `schema_version` | currently `1` |
| Academic ruleset | Formatting preset revision | `ctu-primary/1` |

`ctu-thesis version` prints the four versions **bundled in the binary**
(CLI is release-stamped; template, schema, and ruleset are source
constants). It does not read your project: the installed template version
is `ctu-thesis template status`, and the project's selected ruleset is
`format.ruleset` in its `thesis.toml`.

`template status` compares the project's stamped template version with
the bundled one and lists known changes for that hop (currently only the
1.0.0 to 1.1.0 hop is itemized; other hops point at the changelog). It
**never** modifies files. Template *upgrades* are not yet available:
`template upgrade` refuses (exit 1), prints that nothing was modified,
and is reserved for a future backup-first, conflict-reporting migration.

Generated projects record their template version at creation (`new`
always stamps; `init` stamps only when no marker exists yet); a newer CLI
never silently rewrites a student's thesis.
