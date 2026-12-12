---
description: "Install the CTU Thesis CLI on Linux, macOS and Windows with checksum-verified installers, no Go or Python needed."
---

# Installation

Install the `ctu-thesis` binary (no Go, Python, Node.js, or Task needed):

**Linux / macOS**

```bash
curl -fsSL https://raw.githubusercontent.com/phatngth-dev/CTU-Thesis-Template/main/scripts/install.sh | bash
```

**Windows (PowerShell)**

```powershell
irm https://raw.githubusercontent.com/phatngth-dev/CTU-Thesis-Template/main/scripts/install.ps1 | iex
```

The installers download the release archive for your OS/architecture, verify
its SHA-256 checksum against `SHA256SUMS`, and install into a user-writable
directory (never administrator-wide, never system-wide). They only install
the application, they never generate thesis projects. Re-running an
installer when the target version is already installed reports that and
does nothing; add `--force` (or `CTU_THESIS_FORCE=1`) to reinstall, and
`--check` to only report whether an update is available.

Verify (if `ctu-thesis` is not found, add the install directory,
`~/.local/bin` on Linux/macOS or `%LOCALAPPDATA%\Programs\ctu-thesis` on
Windows, to your PATH and open a new terminal):

```bash
ctu-thesis version
ctu-thesis doctor    # also checks Typst and fonts
```

Specific version: shell `--version <released-version>` or
`CTU_THESIS_VERSION=<released-version>`; PowerShell `-Version <released-version>`
or `$env:CTU_THESIS_VERSION="<released-version>"` before running the installer.
Trouble? See [Installation troubleshooting](../troubleshooting/installation.md).
