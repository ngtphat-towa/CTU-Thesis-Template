#!/usr/bin/env bash
# Install the ctu-thesis binary from GitHub Releases (Linux/macOS only).
# Windows users: use scripts/install.ps1 instead.
#
# Environment overrides:
#   CTU_THESIS_VERSION         release version to install, with or without a
#                              leading "v" (default: latest release)
#   CTU_THESIS_INSTALL_DIR     install directory (default: $HOME/.local/bin)
#   CTU_THESIS_RELEASE_BASE_URL
#                              release base URL the artifacts are downloaded
#                              from (default: the project's GitHub releases)
# Flags: --version <ver>, --install-dir <dir>, --release-base-url <url>,
#        --check (report update availability only), --force (reinstall same version)
# Env: CTU_THESIS_FORCE=1 is equivalent to --force.
set -euo pipefail

REPO="ngtphat-towa/CTU-Thesis-Template"
RELEASE_BASE_URL="${CTU_THESIS_RELEASE_BASE_URL:-https://github.com/${REPO}/releases}"
VERSION="${CTU_THESIS_VERSION:-}"
CHECK_ONLY=0
FORCE="${CTU_THESIS_FORCE:-0}"
INSTALL_DIR="${CTU_THESIS_INSTALL_DIR:-${HOME}/.local/bin}"

usage() {
    cat <<'EOF'
Usage: install.sh [--version <ver>] [--install-dir <dir>] [--release-base-url <url>] [--check] [--force]

Install the ctu-thesis binary (Linux/macOS) from GitHub Releases.

Options:
  --version <ver>           release version to install, e.g. 1.2.3 or v1.2.3
                            (default: latest release)
  --install-dir <dir>       install directory (default: $HOME/.local/bin)
  --release-base-url <url>  base URL downloads are taken from, expected to be
                            the ".../releases" page of a release repository
                            (default: https://github.com/ngtphat-towa/CTU-Thesis-Template/releases)
  --check                   only report whether an update is available
                            (exit 0 = up to date, exit 3 = update available)
  --force                   reinstall even if the target version is installed
  -h, --help                show this help

Environment overrides: CTU_THESIS_VERSION, CTU_THESIS_INSTALL_DIR,
CTU_THESIS_RELEASE_BASE_URL, CTU_THESIS_FORCE=1 (same as --force). Windows/MSYS users: run scripts/install.ps1.
EOF
}

die() {
    printf 'error: %s\n' "$*" >&2
    exit 1
}

while [ "$#" -gt 0 ]; do
    case "$1" in
        --version)
            [ "$#" -ge 2 ] || { printf 'error: --version needs a value\n' >&2; exit 2; }
            VERSION="$2"; shift 2 ;;
        --install-dir)
            [ "$#" -ge 2 ] || { printf 'error: --install-dir needs a value\n' >&2; exit 2; }
            INSTALL_DIR="$2"; shift 2 ;;
        --release-base-url)
            [ "$#" -ge 2 ] || { printf 'error: --release-base-url needs a value\n' >&2; exit 2; }
            RELEASE_BASE_URL="$2"; shift 2 ;;
        --check)
            CHECK_ONLY=1; shift ;;
        --force)
            FORCE=1; shift ;;
        -h|--help)
            usage; exit 0 ;;
        *)
            printf 'error: unknown argument: %s\n' "$1" >&2
            usage >&2
            exit 2 ;;
    esac
done

# Strip a leading "v" from the version and any trailing slash from the base.
VERSION="${VERSION#v}"
RELEASE_BASE_URL="${RELEASE_BASE_URL%/}"

# --- Detect OS / arch -------------------------------------------------------
os_raw="$(uname -s)"
arch_raw="$(uname -m)"

case "$os_raw" in
    Linux)              OS="linux" ;;
    Darwin)             OS="darwin" ;;
    MINGW*|MSYS*|CYGWIN*) die "this script is for Linux/macOS; on Windows run the PowerShell installer: scripts/install.ps1" ;;
    *)                  die "unsupported operating system: $os_raw (expected Linux or macOS)" ;;
esac

case "$arch_raw" in
    x86_64|amd64)       ARCH="amd64" ;;
    aarch64|arm64)      ARCH="arm64" ;;
    *)                  die "unsupported architecture: $arch_raw (expected x86_64 or arm64)" ;;
esac

# --- Download helper --------------------------------------------------------
download() {
    # download <url> <dest>
    if command -v curl >/dev/null 2>&1; then
        curl -fsSL --retry 3 -o "$2" "$1"
    elif command -v wget >/dev/null 2>&1; then
        wget -q -O "$2" "$1"
    else
        die "neither curl nor wget was found; install one of them and re-run this installer"
    fi
}

TMP_DIR="$(mktemp -d)"
cleanup() { rm -rf "$TMP_DIR"; }
trap cleanup EXIT

# --- Resolve version --------------------------------------------------------
if [ -z "$VERSION" ]; then
    # Derive owner/repo from a github.com ".../<owner>/<repo>/releases" base
    # so the "latest" lookup follows CTU_THESIS_RELEASE_BASE_URL overrides.
    case "$RELEASE_BASE_URL" in
        https://github.com/*/releases|http://github.com/*/releases)
            repo_path="${RELEASE_BASE_URL#*github.com/}"
            repo_path="${repo_path%/releases}"
            api_url="https://api.github.com/repos/${repo_path}/releases/latest"
            ;;
        *)
            die "no version given and the latest release cannot be resolved from a non-GitHub base URL ($RELEASE_BASE_URL); set CTU_THESIS_VERSION"
            ;;
    esac
    printf 'Resolving the latest ctu-thesis release from %s ...\n' "$api_url"
    download "$api_url" "$TMP_DIR/latest.json"
    tag="$(grep '"tag_name"' "$TMP_DIR/latest.json" | head -n 1 | sed -E 's/.*"tag_name"[[:space:]]*:[[:space:]]*"([^"]+)".*/\1/' || true)"
    [ -n "$tag" ] || die "could not determine the latest release version from the GitHub API response"
    VERSION="${tag#v}"
fi
case "$VERSION" in
    *[!0-9A-Za-z.+-]*|"") die "invalid version: '$VERSION' (expected e.g. 1.2.3)" ;;
esac

INSTALLED_VERSION=""
if [ -x "${INSTALL_DIR}/ctu-thesis" ]; then
    INSTALLED_VERSION="$("${INSTALL_DIR}/ctu-thesis" version 2>/dev/null | awk 'NR==1 {print $NF}' || true)"
fi
if [ "$CHECK_ONLY" = "1" ]; then
    if [ -z "$INSTALLED_VERSION" ]; then
        printf 'not installed (latest available: %s)\n' "$VERSION"
        exit 3
    elif [ "$INSTALLED_VERSION" = "$VERSION" ]; then
        printf 'ctu-thesis %s is the latest version\n' "$VERSION"
        exit 0
    else
        printf 'update available: installed %s, latest %s\n' "$INSTALLED_VERSION" "$VERSION"
        exit 3
    fi
fi
if [ -n "$INSTALLED_VERSION" ] && [ "$INSTALLED_VERSION" = "$VERSION" ] && [ "$FORCE" != "1" ]; then
    printf 'ctu-thesis %s is already installed at %s (use --force to reinstall)\n' "$VERSION" "${INSTALL_DIR}/ctu-thesis"
    exit 0
fi
if [ -n "$INSTALLED_VERSION" ]; then
    printf 'Updating ctu-thesis %s -> %s ...\n' "$INSTALLED_VERSION" "$VERSION"
fi

ARCHIVE="ctu-thesis_${VERSION}_${OS}_${ARCH}.tar.gz"
ARCHIVE_URL="${RELEASE_BASE_URL}/download/v${VERSION}/${ARCHIVE}"
SUMS_URL="${RELEASE_BASE_URL}/download/v${VERSION}/SHA256SUMS"

# --- Download + verify ------------------------------------------------------
printf 'Downloading %s\n  from %s\n' "$ARCHIVE" "$ARCHIVE_URL"
download "$ARCHIVE_URL" "$TMP_DIR/$ARCHIVE" \
    || die "download failed: $ARCHIVE_URL (check the version exists at $RELEASE_BASE_URL/download/v${VERSION}/)"

printf 'Downloading SHA256SUMS\n  from %s\n' "$SUMS_URL"
download "$SUMS_URL" "$TMP_DIR/SHA256SUMS" \
    || die "download failed: $SUMS_URL"

expected_hash="$(awk -v f="$ARCHIVE" '$2 == f || $2 == "*" f { print $1; exit }' "$TMP_DIR/SHA256SUMS")"
[ -n "$expected_hash" ] || die "no SHA256SUMS entry found for $ARCHIVE; refusing to install an unverified archive"

if command -v sha256sum >/dev/null 2>&1; then
    actual_hash="$(sha256sum "$TMP_DIR/$ARCHIVE" | awk '{ print $1 }')"
elif command -v shasum >/dev/null 2>&1; then
    actual_hash="$(shasum -a 256 "$TMP_DIR/$ARCHIVE" | awk '{ print $1 }')"
elif command -v openssl >/dev/null 2>&1; then
    actual_hash="$(openssl dgst -sha256 "$TMP_DIR/$ARCHIVE" | awk '{ print $NF }')"
else
    die "no SHA256 tool found (need sha256sum, shasum, or openssl) to verify the download"
fi

expected_hash="$(printf '%s' "$expected_hash" | tr '[:upper:]' '[:lower:]')"
actual_hash="$(printf '%s' "$actual_hash" | tr '[:upper:]' '[:lower:]')"
if [ "$expected_hash" != "$actual_hash" ]; then
    die "checksum mismatch for $ARCHIVE:
  expected (SHA256SUMS): $expected_hash
  actual   (downloaded): $actual_hash
Refusing to install. Delete $TMP_DIR and re-run; if this persists, report it upstream."
fi
printf 'Checksum verified: %s\n' "$actual_hash"

# --- Extract + install ------------------------------------------------------
mkdir -p "$TMP_DIR/extract"
tar -xzf "$TMP_DIR/$ARCHIVE" -C "$TMP_DIR/extract"

BINARY=""
if [ -f "$TMP_DIR/extract/ctu-thesis" ]; then
    BINARY="$TMP_DIR/extract/ctu-thesis"
else
    # Archive wrapped in a directory named after the archive.
    BINARY="$(find "$TMP_DIR/extract" -type f -name ctu-thesis | head -n 1)"
fi
if [ -z "$BINARY" ] || [ ! -f "$BINARY" ]; then
    die "the ctu-thesis binary was not found inside $ARCHIVE"
fi

mkdir -p "$INSTALL_DIR"
STAGED="${INSTALL_DIR}/.ctu-thesis.tmp.$$"
cp "$BINARY" "$STAGED"
chmod +x "$STAGED"
mv -f "$STAGED" "${INSTALL_DIR}/ctu-thesis"

printf '\nInstalled ctu-thesis %s to %s/ctu-thesis\n' "$VERSION" "$INSTALL_DIR"
if "$INSTALL_DIR/ctu-thesis" version >/dev/null 2>&1; then
    printf 'Installed binary reports:\n'
    "$INSTALL_DIR/ctu-thesis" version | sed 's/^/  /' | head -n 5
else
    printf 'warning: the installed binary did not run successfully; check %s/ctu-thesis manually\n' "$INSTALL_DIR" >&2
fi

# --- PATH guidance ----------------------------------------------------------
case ":${PATH}:" in
    *":${INSTALL_DIR}:"*)
        printf '\n%s is already on your PATH.\n' "$INSTALL_DIR"
        ;;
    *)
        printf '\n%s is not on your PATH yet. Add it for this session and your shell profile:\n' "$INSTALL_DIR"
        # shellcheck disable=SC2016 # $PATH here is literal text for the user's shell, not expansion here
        printf '  export PATH="%s:$PATH"\n' "$INSTALL_DIR"
        # shellcheck disable=SC2016
        printf '  # persist it, e.g.: echo '\''export PATH="%s:$PATH"'\'' >> ~/.bashrc   # or ~/.zshrc for zsh\n' "$INSTALL_DIR"
        ;;
esac

printf '\nNext steps:\n'
printf '  ctu-thesis version   # confirm the installed versions\n'
printf '  ctu-thesis doctor    # check Typst and fonts (Typst is needed to build a thesis)\n'
