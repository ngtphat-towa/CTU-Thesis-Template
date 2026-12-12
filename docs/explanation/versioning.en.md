# Versioning

Four independent versions — never conflate them:

| Version | Meaning | Source |
|---|---|---|
| CLI version | `ctu-thesis` binary release | Git tag via GoReleaser ldflags |
| Template version | Embedded Typst tree revision | stamped into projects (`.ctu-thesis/template-version`) |
| Config schema | `thesis.toml` `schema_version` | currently `1` |
| Academic ruleset | Formatting preset revision | `ctu-primary/1` |

`ctu-thesis version` prints all four. `ctu-thesis template status` compares
the project's stamped template version with the bundled one and lists
changes — it **never** modifies files in this version. Template upgrades,
when they arrive, will back up first, separate template-owned from
student-owned files, and show conflicts for manual review.

Generated projects record their template version at creation; a newer CLI
never silently rewrites a student's thesis.
