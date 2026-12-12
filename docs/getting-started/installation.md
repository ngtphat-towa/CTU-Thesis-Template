# Installation

Install the `ctu-thesis` binary (no Go, Python, Node.js, or Task needed):

**Linux / macOS**

```bash
curl -fsSL https://raw.githubusercontent.com/ngtphat-towa/CTU-Thesis-Template/main/scripts/install.sh | bash
```

**Windows (PowerShell)**

```powershell
irm https://raw.githubusercontent.com/ngtphat-towa/CTU-Thesis-Template/main/scripts/install.ps1 | iex
```

The installers download the release archive for your OS/architecture, verify
its SHA-256 checksum against `SHA256SUMS`, and install into a user-writable
directory (never administrator-wide). They only install the application —
they never generate thesis projects.

Verify:

```bash
ctu-thesis version
ctu-thesis doctor    # also checks Typst and fonts
```

Specific version: set `CTU_THESIS_VERSION=0.1.0` before running the installer.
Trouble? See [Installation troubleshooting](../troubleshooting/installation.md).
