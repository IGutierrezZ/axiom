#!/usr/bin/env bash
set -euo pipefail

# ============================================================================
# Axiom — Install Script
# Ecosystem, Frameworks, Workflows for AI coding agents.
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/IGutierrezZ/axiom/main/scripts/install.sh | bash
#
# Or download and run:
#   curl -fsSLO https://raw.githubusercontent.com/IGutierrezZ/axiom/main/scripts/install.sh
#   chmod +x install.sh
#   ./install.sh
# ============================================================================

GITHUB_OWNER="IGutierrezZ"
GITHUB_REPO="axiom"
BINARY_NAME="axiom"

# Release signing keys (minisign public keys, comma-separated during a
# rotation). They must match the MINISIGN_PUBLIC_KEYS repository variable that
# the release embeds in the binary, and $RELEASE_MINISIGN_PUBLIC_KEYS in
# scripts/install.ps1.
RELEASE_MINISIGN_PUBLIC_KEYS="RWRN6hEVI0IMOScISOw3RQOo0FdFhdoh+rSZVQ2rghaz9f6jM/DkEgmQ"

# ============================================================================
# Color support
# ============================================================================

setup_colors() {
    if [ -t 1 ] && [ "${TERM:-}" != "dumb" ]; then
        RED='\033[0;31m'
        GREEN='\033[0;32m'
        YELLOW='\033[1;33m'
        BLUE='\033[0;34m'
        CYAN='\033[0;36m'
        BOLD='\033[1m'
        DIM='\033[2m'
        NC='\033[0m'
    else
        RED='' GREEN='' YELLOW='' BLUE='' CYAN='' BOLD='' DIM='' NC=''
    fi
}

# ============================================================================
# Logging helpers
# ============================================================================

info()    { echo -e "${BLUE}[info]${NC}    $*"; }
success() { echo -e "${GREEN}[ok]${NC}      $*"; }
warn()    { echo -e "${YELLOW}[warn]${NC}    $*"; }
error()   { echo -e "${RED}[error]${NC}   $*" >&2; }
fatal()   { error "$@"; exit 1; }
step()    { echo -e "\n${CYAN}${BOLD}==>${NC} ${BOLD}$*${NC}"; }

# ============================================================================
# Help
# ============================================================================

show_help() {
    cat <<EOF
${BOLD}Axiom installer${NC}

Usage: install.sh [OPTIONS]

Options:
  --method METHOD   Force install method: go, binary (default: binary)
  --channel CHANNEL Axiom channel: stable (default), beta, or nightly (env: AXIOM_CHANNEL)
  --dir DIR         Custom install directory for binary method
  -h, --help        Show this help

The binary method needs minisign (brew install minisign, apt install minisign):
it verifies the signature of checksums.txt with the pinned release keys and the
archive's SHA-256 before installing anything.

Environment:
  AXIOM_VERSION=vX.Y.Z  Instala esa release en lugar de la última (por ejemplo, para
                        volver a la anterior), con la misma verificación. Solo admite
                        una etiqueta estable exacta y solo con el método binary.

Install methods:
  1. binary  — Pre-built binary from GitHub Releases (default)
  2. go      — go install from source (needs Go)

Examples:
  curl -fsSL https://raw.githubusercontent.com/${GITHUB_OWNER}/${GITHUB_REPO}/main/scripts/install.sh | bash
  ./install.sh --method binary
  ./install.sh --channel beta
  ./install.sh --method binary --dir \$HOME/.local/bin
  curl -fsSL https://raw.githubusercontent.com/${GITHUB_OWNER}/${GITHUB_REPO}/main/scripts/install.sh | AXIOM_VERSION=v3.10.0 bash

EOF
}

# ============================================================================
# Platform detection
# ============================================================================

detect_platform() {
    local uname_os uname_arch

    uname_os="$(uname -s)"
    uname_arch="$(uname -m)"

    case "$uname_os" in
        Darwin) OS="darwin"; OS_LABEL="macOS"; GORELEASER_OS="darwin" ;;
        Linux)  OS="linux";  OS_LABEL="Linux"; GORELEASER_OS="linux" ;;
        *)      fatal "Unsupported OS: $uname_os. Only macOS and Linux are supported." ;;
    esac

    case "$uname_arch" in
        x86_64|amd64)   ARCH="amd64" ;;
        arm64|aarch64)  ARCH="arm64" ;;
        *)              fatal "Unsupported architecture: $uname_arch. Only amd64 and arm64 are supported." ;;
    esac

    success "Platform: ${OS_LABEL} (${OS}/${ARCH})"
}

# ============================================================================
# GoReleaser archive naming
#
# From .goreleaser.yaml:
#   name_template: "{{ .ProjectName }}_{{ .Version }}_{{ .Os }}_{{ .Arch }}"
#
# GoReleaser v2 {{ .Os }} produces GOOS values (lowercase: darwin, linux)
# GoReleaser {{ .Arch }} produces GOARCH values (amd64, arm64)
# Examples:
#   axiom_1.0.0_darwin_arm64.tar.gz
#   axiom_1.0.0_linux_amd64.tar.gz
# ============================================================================

get_archive_name() {
    local version="$1"
    echo "${BINARY_NAME}_${version}_${GORELEASER_OS}_${ARCH}.tar.gz"
}

# ============================================================================
# Prerequisites
# ============================================================================

check_prerequisites() {
    step "Checking prerequisites"

    local missing=()

    if ! command -v curl &>/dev/null; then
        missing+=("curl")
    fi

    if [ ${#missing[@]} -gt 0 ]; then
        fatal "Missing required tools: ${missing[*]}. Please install them and try again."
    fi

    success "curl is available"
}

# ============================================================================
# Install method detection
# ============================================================================

detect_install_method() {
    if [ "${CHANNEL}" = "beta" ]; then
        if [ -n "${FORCE_METHOD:-}" ] && [ "${FORCE_METHOD}" != "go" ]; then
            fatal "--channel beta installs Axiom from main and only supports --method go"
        fi
        INSTALL_METHOD="go"
        info "Using beta channel — will install ${BINARY_NAME} from main via go install"
        return
    fi

    if [ -n "${FORCE_METHOD:-}" ]; then
        case "$FORCE_METHOD" in
            go|binary) INSTALL_METHOD="$FORCE_METHOD" ;;
            *) fatal "Unknown install method: $FORCE_METHOD. Use: go or binary" ;;
        esac
        info "Using forced method: $INSTALL_METHOD"
        return
    fi

    step "Detecting best install method"

    # Default: pre-built release archive from GitHub Releases, always up to
    # date. go install stays opt-in (--method go) because the Go module proxy
    # can lag behind new tags for up to 30 minutes, installing a stale version.
    INSTALL_METHOD="binary"
    info "Will download pre-built binary from GitHub Releases"
}

# ============================================================================
# Install via go install
# ============================================================================

install_go() {
    step "Installing via go install"

    if ! command -v go &>/dev/null; then
        fatal "Go 1.27.4 or newer is required for --method go. Install it from https://go.dev/dl/ or use the default binary method."
    fi

    local version="latest"
    if [ "${CHANNEL}" = "beta" ]; then
        version="main"
    fi
    # /v4 is part of the module path, not decoration: Go refuses to resolve a
    # module whose tags are v4.x unless the import path carries the major
    # version suffix. Keep the owner's exact case (IGutierrezZ): Go compares the
    # module path case-sensitively, so a lowercased owner makes go install fail.
    local go_package="github.com/${GITHUB_OWNER}/${GITHUB_REPO}/v4/cmd/${BINARY_NAME}@${version}"

    info "Running: go install ${go_package}"
    if [ "${CHANNEL}" = "beta" ]; then
        prepend_go_env_pattern GONOSUMDB github.com/IGutierrezZ/axiom/v4
        prepend_go_env_pattern GOPRIVATE github.com/IGutierrezZ/axiom/v4
        prepend_go_env_pattern GONOPROXY github.com/IGutierrezZ/axiom/v4
        export GONOSUMDB GOPRIVATE GONOPROXY

        if ! go install "$go_package"; then
            fatal "Failed to install via go install. Make sure Go is properly configured."
        fi
    elif ! go install "$go_package"; then
        fatal "Failed to install via go install. Make sure Go is properly configured."
    fi

    # Verify GOBIN / GOPATH/bin is in PATH
    local gobin
    gobin="$(go env GOBIN)"
    if [ -z "$gobin" ]; then
        gobin="$(go env GOPATH)/bin"
    fi

    ensure_dir_in_path "$gobin"

    success "Installed ${BINARY_NAME} via go install"
}

# ============================================================================
# PATH handling
# ============================================================================

PATH_MARKER="# axiom: PATH"
INSTALL_TMPDIR=""
INSTALL_STAGING=""

cleanup_install() {
    if [ -n "${INSTALL_STAGING:-}" ]; then
        rm -f -- "$INSTALL_STAGING" 2>/dev/null || true
    fi
    if [ -n "${INSTALL_TMPDIR:-}" ]; then
        rm -rf -- "$INSTALL_TMPDIR" 2>/dev/null || true
    fi
}

# path_rc_file SHELL_NAME OS -> prints the rc file of a recognized shell.
path_rc_file() {
    case "$1" in
        bash)
            if [ "$2" = "Darwin" ]; then
                printf '%s\n' "${HOME}/.bash_profile"
            else
                printf '%s\n' "${HOME}/.bashrc"
            fi
            ;;
        zsh)  printf '%s\n' "${HOME}/.zshrc" ;;
        fish) printf '%s\n' "${HOME}/.config/fish/config.fish" ;;
        *)    return 1 ;;
    esac
}

# path_rc_line SHELL_NAME DIR -> prints the marked line that adds DIR to PATH.
# DIR is quoted for the target shell so it cannot inject commands.
path_rc_line() {
    local shell_name="$1" dir="$2" quoted
    if [ "$shell_name" = "fish" ]; then
        quoted="${dir//\\/\\\\}"
        quoted="${quoted//\'/\\\'}"
        printf "fish_add_path '%s' %s\n" "$quoted" "$PATH_MARKER"
    else
        printf -v quoted '%q' "$dir"
        printf 'export PATH="$PATH":%s %s\n' "$quoted" "$PATH_MARKER"
    fi
}

# add_dir_to_shell_rc DIR SHELL_NAME OS: appends the marked line to the rc file
# unless a marked line for DIR already exists. Prints the rc file path only when
# it writes. Returns 1 when the shell is not recognized or the file cannot be
# written.
add_dir_to_shell_rc() {
    local dir="$1" shell_name="$2" os="$3" rc line
    case "$dir" in
        *$'\n'*) return 1 ;;
    esac
    rc="$(path_rc_file "$shell_name" "$os")" || return 1
    if [ -f "$rc" ] && grep -F -- "$PATH_MARKER" "$rc" | grep -qF -- "$dir"; then
        return 0
    fi
    line="$(path_rc_line "$shell_name" "$dir")"
    mkdir -p -- "$(dirname -- "$rc")" 2>/dev/null || return 1
    printf '\n%s\n' "$line" >> "$rc" 2>/dev/null || return 1
    printf '%s\n' "$rc"
}

# ensure_dir_in_path DIR: does nothing when DIR is already in PATH or
# AXIOM_NO_PERSISTENT_PATH=1. Otherwise it appends one marked line to the rc
# file of the detected shell, and falls back to the manual instruction when the
# shell is not recognized or the file cannot be written.
ensure_dir_in_path() {
    local dir="$1" shell_name rc
    if [[ ":$PATH:" == *":${dir}:"* ]]; then
        return 0
    fi
    shell_name="$(basename -- "${SHELL:-}")"
    if [ "${AXIOM_NO_PERSISTENT_PATH:-}" != "1" ] \
        && rc="$(add_dir_to_shell_rc "$dir" "$shell_name" "$(uname -s 2>/dev/null || true)")"; then
        if [ -n "$rc" ]; then
            success "Added ${dir} to PATH in ${rc}"
        fi
        warn "Open a new terminal (or reload your shell profile) to use '${BINARY_NAME}'"
        return 0
    fi
    warn "${dir} is not in your PATH"
    echo ""
    warn "Add this to your shell profile (~/.bashrc, ~/.zshrc, etc.):"
    echo -e "  ${DIM}export PATH=\"\$PATH:${dir}\"${NC}"
    echo ""
}

prepend_go_env_pattern() {
    local name="$1"
    local pattern="$2"
    local current="${!name:-}"

    if [ -z "$current" ]; then
        printf -v "$name" '%s' "$pattern"
        return
    fi

    case ",$current," in
        *",$pattern,"*) return ;;
        *) printf -v "$name" '%s,%s' "$pattern" "$current" ;;
    esac
}

# ============================================================================
# Install via binary download
# ============================================================================

get_latest_version() {
    local url="https://api.github.com/repos/${GITHUB_OWNER}/${GITHUB_REPO}/releases/latest"

    info "Fetching latest release from GitHub..."

    local response
    response="$(curl -fsSL -w "\n%{http_code}" "$url")" || fatal "Failed to fetch latest release"

    local http_code body
    http_code="$(echo "$response" | tail -n1)"
    body="$(echo "$response" | sed '$d')"

    if [ "$http_code" != "200" ]; then
        fatal "GitHub API returned HTTP $http_code. Rate limited? Try again later or use --method go"
    fi

    # Extract tag_name — works without jq
    LATEST_VERSION="$(echo "$body" | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -1)"

    if [ -z "$LATEST_VERSION" ]; then
        fatal "Could not determine latest version from GitHub API response"
    fi
    if ! is_stable_tag "$LATEST_VERSION"; then
        fatal "The latest release tag is not an exact stable version: '${LATEST_VERSION}'"
    fi

    RELEASE_TAG="$LATEST_VERSION"
    # Strip leading 'v' for archive naming (goreleaser uses version without v prefix)
    VERSION_NUMBER="${RELEASE_TAG#v}"

    success "Latest version: ${LATEST_VERSION}"
}

# The signed trusted comment names the release tag, so it must be an exact
# stable version like the ones the release pipeline signs.
is_stable_tag() {
    [[ "$1" =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]
}

# Stops unless the version requested with AXIOM_VERSION is an exact stable tag.
assert_requested_version() {
    if ! is_stable_tag "$1"; then
        fatal "AXIOM_VERSION='$1' no es una etiqueta estable exacta: usa el formato vX.Y.Z, por ejemplo v3.10.0. No se ha instalado nada."
    fi
}

# Sets RELEASE_TAG and VERSION_NUMBER: the release that AXIOM_VERSION names,
# without asking the GitHub API, or else the latest one. A tag that does not
# exist fails when its files are downloaded.
resolve_release_version() {
    if [ -z "${REQUESTED_VERSION:-}" ]; then
        get_latest_version
        return
    fi
    assert_requested_version "$REQUESTED_VERSION"
    RELEASE_TAG="$REQUESTED_VERSION"
    VERSION_NUMBER="${RELEASE_TAG#v}"
    info "Versión pedida: ${RELEASE_TAG} (no se consulta la última release)"
}

# ============================================================================
# Release verification
# ============================================================================

# require_verification_tools stops before anything is downloaded when minisign
# or a SHA-256 tool is missing: the binary method never installs an archive it
# could not verify.
require_verification_tools() {
    if ! command -v minisign &>/dev/null; then
        fatal "minisign is required to verify the release signature and was not found.\n  macOS:         brew install minisign\n  Debian/Ubuntu: sudo apt install minisign\n  Fedora:        sudo dnf install minisign\n  Arch:          sudo pacman -S minisign\nInstall it and run this installer again."
    fi
    if ! command -v sha256sum &>/dev/null && ! command -v shasum &>/dev/null; then
        fatal "No sha256sum or shasum tool found. Install coreutils (sha256sum) and run this installer again."
    fi
}

# sha256_of FILE prints the lowercase SHA-256 of FILE.
sha256_of() {
    if command -v sha256sum &>/dev/null; then
        sha256sum -- "$1" | awk '{print $1}'
    else
        shasum -a 256 -- "$1" | awk '{print $1}'
    fi
}

# expected_checksum MANIFEST ASSET prints the SHA-256 that checksums.txt lists
# for ASSET. The name must equal the second field of exactly one line of two
# fields: a prefix, a suffix or a second entry fails, so the manifest cannot be
# ambiguous about which digest applies.
expected_checksum() {
    local manifest="$1" asset="$2" result count fields digest
    result="$(awk -v f="$asset" '$2 == f { n++; nf = NF; d = $1 } END { print n + 0, nf + 0, d }' "$manifest")" \
        || fatal "Could not read checksums.txt"
    read -r count fields digest <<<"$result"
    if [ "$count" != "1" ]; then
        fatal "checksums.txt lists ${count} entries for ${asset}; expected exactly one. Nothing was installed."
    fi
    if [ "$fields" != "2" ] || ! [[ "$digest" =~ ^[0-9a-fA-F]{64}$ ]]; then
        fatal "checksums.txt has a malformed entry for ${asset}. Nothing was installed."
    fi
    printf '%s\n' "$digest" | tr 'A-F' 'a-f'
}

# verify_checksums_signature MANIFEST SIGNATURE TAG verifies the minisign
# signature of checksums.txt with each pinned release key and requires the
# signed trusted comment of this release, as `axiom upgrade` does. Any failure
# stops the install.
verify_checksums_signature() {
    local manifest="$1" signature="$2" tag="$3" key trusted keys
    local expected="repo=${GITHUB_OWNER}/${GITHUB_REPO};tag=${tag}"
    IFS=',' read -r -a keys <<<"$RELEASE_MINISIGN_PUBLIC_KEYS"
    for key in "${keys[@]}"; do
        if trusted="$(minisign -V -Q -m "$manifest" -x "$signature" -P "$key" 2>/dev/null)"; then
            if [ "$trusted" != "$expected" ]; then
                fatal "The checksums.txt signature belongs to another release: '${trusted}', expected '${expected}'. Nothing was installed."
            fi
            return 0
        fi
    done
    fatal "The minisign signature of checksums.txt does not verify with the pinned release keys. Nothing was installed."
}

install_binary() {
    step "Installing pre-built binary"

    require_verification_tools
    resolve_release_version

    local archive_name
    archive_name="$(get_archive_name "$VERSION_NUMBER")"
    local release_url="https://github.com/${GITHUB_OWNER}/${GITHUB_REPO}/releases/download/${RELEASE_TAG}"
    local download_url="${release_url}/${archive_name}"
    local checksums_url="${release_url}/checksums.txt"
    local signature_url="${release_url}/checksums.txt.minisig"

    # Create temp directory — clean up on exit
    local tmpdir
    tmpdir="$(mktemp -d)"
    INSTALL_TMPDIR="$tmpdir"
    # TERM/INT exit explicitly so the EXIT trap always runs the cleanup.
    trap cleanup_install EXIT
    trap 'exit 143' TERM
    trap 'exit 130' INT

    # Download archive
    info "Downloading ${archive_name}..."
    if ! curl -sfL -o "${tmpdir}/${archive_name}" "$download_url"; then
        fatal "Failed to download ${download_url}"
    fi

    # Verify file was actually downloaded (not a 404 HTML page)
    local file_size
    file_size="$(wc -c < "${tmpdir}/${archive_name}" | tr -d '[:space:]')"
    if [ "$file_size" -lt 1000 ]; then
        fatal "Downloaded file is suspiciously small (${file_size} bytes). Archive may not exist for this platform."
    fi

    success "Downloaded ${archive_name} (${file_size} bytes)"

    # Authenticate checksums.txt with its minisign signature, then check the
    # archive against it. Every step fails closed: there is no way to skip it.
    info "Verifying the release signature..."
    if ! curl -fsSL -o "${tmpdir}/checksums.txt" "$checksums_url"; then
        fatal "Could not download checksums.txt from:\n  ${checksums_url}\nNothing was installed."
    fi
    if ! curl -fsSL -o "${tmpdir}/checksums.txt.minisig" "$signature_url"; then
        fatal "Could not download checksums.txt.minisig from:\n  ${signature_url}\nNothing was installed."
    fi
    verify_checksums_signature "${tmpdir}/checksums.txt" "${tmpdir}/checksums.txt.minisig" "$RELEASE_TAG"
    success "Signature of checksums.txt verified with minisign"

    info "Verifying checksum..."
    local expected_digest actual_digest
    expected_digest="$(expected_checksum "${tmpdir}/checksums.txt" "$archive_name")" || exit 1
    actual_digest="$(sha256_of "${tmpdir}/${archive_name}")" || fatal "Could not compute the SHA-256 of ${archive_name}"
    if [ "$actual_digest" != "$expected_digest" ]; then
        fatal "Checksum mismatch!\n  Expected: ${expected_digest}\n  Got:      ${actual_digest}\nNothing was installed."
    fi
    success "Checksum verified"

    # Extract binary
    info "Extracting ${BINARY_NAME}..."
    if ! tar -xzf "${tmpdir}/${archive_name}" -C "$tmpdir"; then
        fatal "Failed to extract archive"
    fi

    if [ ! -f "${tmpdir}/${BINARY_NAME}" ]; then
        fatal "Binary '${BINARY_NAME}' not found in archive"
    fi

    # Determine install directory
    local install_dir="${INSTALL_DIR:-}"

    if [ -z "$install_dir" ]; then
        if [ -d "/usr/local/bin" ] && [ -w "/usr/local/bin" ]; then
            install_dir="/usr/local/bin"
        elif [ "$(id -u)" = "0" ]; then
            install_dir="/usr/local/bin"
        else
            install_dir="${HOME}/.local/bin"
        fi
    fi

    # Create install dir if needed
    mkdir -p "$install_dir"

    # Atomic install: stage next to the destination and rename in place. A
    # rename within one filesystem is atomic, so the previous binary either
    # survives intact or is fully replaced, never half-written. `install -m 0755`
    # fixes the mode regardless of the caller's umask. Paths are always passed as
    # arguments (also under sudo), never interpolated into a shell string.
    local final="${install_dir}/${BINARY_NAME}"
    local staging="${install_dir}/${BINARY_NAME}.staging.$$"
    INSTALL_STAGING="$staging"

    info "Installing to ${final}..."
    if install -m 0755 -- "${tmpdir}/${BINARY_NAME}" "$staging" 2>/dev/null \
        && mv -f -- "$staging" "$final"; then
        :
    elif command -v sudo &>/dev/null; then
        warn "Permission denied. Trying with sudo..."
        if ! sudo -- install -m 0755 -- "${tmpdir}/${BINARY_NAME}" "$staging" \
            || ! sudo -- mv -f -- "$staging" "$final"; then
            sudo -- rm -f -- "$staging" 2>/dev/null || true
            fatal "Could not install ${final} with sudo."
        fi
    else
        fatal "Cannot write to ${install_dir}. Run with sudo or use --dir to specify a writable directory."
    fi
    INSTALL_STAGING=""

    success "Installed ${BINARY_NAME} to ${final}"

    ensure_dir_in_path "$install_dir"
}

# ============================================================================
# Verify installation
# ============================================================================

verify_installation() {
    step "Verifying installation"

    # Allow PATH changes to take effect
    hash -r 2>/dev/null || true

    if command -v "$BINARY_NAME" &>/dev/null; then
        local version_output
        version_output="$("$BINARY_NAME" version 2>&1 || true)"
        success "${BINARY_NAME} is installed: ${version_output}"
        return 0
    fi

    # Check common locations even if not in PATH
    local locations=(
        "/usr/local/bin/${BINARY_NAME}"
        "${HOME}/.local/bin/${BINARY_NAME}"
        "$(go env GOPATH 2>/dev/null || echo "")/bin/${BINARY_NAME}"
    )

    for loc in "${locations[@]}"; do
        if [ -n "$loc" ] && [ -x "$loc" ]; then
            local version_output
            version_output="$("$loc" version 2>&1 || true)"
            success "Found ${BINARY_NAME} at ${loc}: ${version_output}"
            warn "Binary location is not in your PATH. Add it to use '${BINARY_NAME}' directly."
            return 0
        fi
    done

    warn "Could not verify installation. You may need to restart your shell."
    return 0
}

# ============================================================================
# Print next steps
# ============================================================================

print_banner() {
    echo ""
    echo -e "${CYAN}${BOLD}"
    echo "    _          _                 "
    echo "   / \   __  _(_) ___  _ __ ___  "
    echo "  / _ \  \ \/ / |/ _ \| '_ \` _ \ "
    echo " / ___ \  >  <| | (_) | | | | | |"
    echo "/_/   \_\/_/\_\_|\___/|_| |_| |_|"
    echo -e "${NC}"
    echo -e "  ${DIM}Axiom — Deterministic, Spec-Driven Software Engineering${NC}"
    echo ""
}

print_next_steps() {
    echo ""
    echo -e "${GREEN}${BOLD}Installation complete!${NC}"
    echo ""
    echo -e "${BOLD}Next steps:${NC}"
    if [ "${CHANNEL}" = "beta" ]; then
        echo -e "  ${CYAN}1.${NC} Run ${BOLD}AXIOM_CHANNEL=beta ${BINARY_NAME} install${NC} to keep using the beta channel"
    else
        echo -e "  ${CYAN}1.${NC} Run ${BOLD}${BINARY_NAME} install --agent <agent>${NC} to configure your AI agent (add ${BOLD}--dry-run${NC} to preview)"
    fi
    echo -e "  ${CYAN}2.${NC} Without --component, the default set is installed (Engram, SDD, skills, Context7, permissions and persona)"
    echo -e "  ${CYAN}3.${NC} Run ${BOLD}${BINARY_NAME}${NC} to open the local dashboard"
    echo ""
    echo -e "${DIM}For help: ${BINARY_NAME} --help${NC}"
    echo -e "${DIM}Docs:     https://github.com/${GITHUB_OWNER}/${GITHUB_REPO}${NC}"
    echo ""
}

# ============================================================================
# Main
# ============================================================================

main() {
    setup_colors

    # Parse arguments
    FORCE_METHOD=""
    INSTALL_DIR=""
    CHANNEL="${AXIOM_CHANNEL:-stable}"
    REQUESTED_VERSION="${AXIOM_VERSION:-}"

    while [ $# -gt 0 ]; do
        case "$1" in
            --method)
                [ $# -lt 2 ] && fatal "--method requires an argument"
                FORCE_METHOD="$2"; shift 2
                ;;
            --channel)
                [ $# -lt 2 ] && fatal "--channel requires an argument"
                CHANNEL="$2"; shift 2
                ;;
            --dir)
                [ $# -lt 2 ] && fatal "--dir requires an argument"
                INSTALL_DIR="$2"; shift 2
                ;;
            --insecure)
                fatal "--insecure was removed: the installer always verifies the minisign signature of checksums.txt and the archive's SHA-256. Install minisign and run this installer again without --insecure."
                ;;
            -h|--help)
                setup_colors
                show_help
                exit 0
                ;;
            *)
                fatal "Unknown option: $1. Use --help for usage."
                ;;
        esac
    done

    case "${CHANNEL}" in
        stable|beta|nightly) ;;
        *) fatal "Unknown channel: ${CHANNEL}. Use: stable, beta, or nightly" ;;
    esac
    if [ "${CHANNEL}" = "nightly" ]; then
        CHANNEL="beta"
    fi
    if [ -n "$REQUESTED_VERSION" ]; then
        assert_requested_version "$REQUESTED_VERSION"
        if [ "${CHANNEL}" = "beta" ] || [ "${FORCE_METHOD}" = "go" ]; then
            fatal "AXIOM_VERSION solo se aplica al binario publicado, que se verifica con minisign: no se combina con el canal beta ni con --method go. No se ha instalado nada."
        fi
    fi

    print_banner

    step "Detecting platform"
    detect_platform

    check_prerequisites
    detect_install_method

    case "$INSTALL_METHOD" in
        go)     install_go ;;
        binary) install_binary ;;
    esac

    verify_installation
    print_next_steps
}

main "$@"
