#!/bin/sh
# Preen installation script
# https://github.com/youxufkhan/preen
#
# Usage:
#   curl -fsSL https://preen.yousufkhan.uk/install.sh | sh
#   curl -fsSL https://preen.yousufkhan.uk/install.sh | sh -s -- --cli

set -e

REPO="youxufkhan/preen"
FALLBACK_TAG="v0.1.3"

# ANSI colors
RED='\033[0;31m'
GREEN='\033[0;32m'
CYAN='\033[0;36m'
DIM='\033[0;90m'
NC='\033[0m'

say() {
    printf "${CYAN}==>${NC} %s\n" "$1"
}

success() {
    printf "${GREEN}==>${NC} %s\n" "$1"
}

warn() {
    printf "${RED}Warning:${NC} %s\n" "$1"
}

die() {
    printf "${RED}Error:${NC} %s\n" "$1" >&2
    exit 1
}

# Check OS and architecture
OS="$(uname -s)"
ARCH="$(uname -m)"

if [ "$OS" != "Linux" ]; then
    die "Preen is only available for Linux. Detected OS: $OS"
fi

BIN_ARCH="amd64"
PREFER_CLI="false"
case "$ARCH" in
    x86_64|amd64)
        ;;
    aarch64|arm64)
        BIN_ARCH="arm64"
        PREFER_CLI="true" # the desktop app is built for x86_64 only
        ;;
    *)
        die "Preen pre-built binaries are for x86_64 and arm64. Detected: $ARCH. You can build from source with 'make'."
        ;;
esac

# Parse arguments
for arg in "$@"; do
    case "$arg" in
        --cli)
            PREFER_CLI="true"
            ;;
    esac
done

# Check for download tool
if command -v curl >/dev/null 2>&1; then
    FETCH="curl -fsSL"
elif command -v wget >/dev/null 2>&1; then
    FETCH="wget -qO-"
else
    die "Either curl or wget is required to install Preen."
fi

# Detect latest version
say "Checking latest Preen release..."
TAG=""
if command -v curl >/dev/null 2>&1; then
    TAG=$(curl -s "https://api.github.com/repos/${REPO}/releases/latest" 2>/dev/null | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/' || true)
fi
if [ -z "$TAG" ]; then
    TAG="$FALLBACK_TAG"
fi
VERSION="${TAG#v}"
say "Installing Preen ${TAG}..."

# Detect sudo / root
SUDO=""
if [ "$(id -u)" -ne 0 ]; then
    if command -v sudo >/dev/null 2>&1; then
        SUDO="sudo"
    fi
fi

# The desktop .deb needs Qt 6.10 and KDE Kirigami 6 from the distribution
# (Ubuntu and Kubuntu 26.04 or newer). Anything else gets the command-line engine.
deb_supported() {
    command -v apt-get >/dev/null 2>&1 && [ -f /etc/debian_version ] || return 1
    QT_CANDIDATE=$(apt-cache policy libqt6core6t64 2>/dev/null | awk '/Candidate:/ {print $2}')
    [ -n "$QT_CANDIDATE" ] && [ "$QT_CANDIDATE" != "(none)" ] || return 1
    dpkg --compare-versions "$QT_CANDIDATE" ge 6.10 || return 1
    apt-cache show qml6-module-org-kde-kirigami >/dev/null 2>&1
}

# Elsewhere the desktop app comes as an AppImage with its own Qt and Kirigami. It needs
# glibc 2.39 (Ubuntu 24.04, Debian 13, Fedora 40 or newer) and a graphical session.
appimage_supported() {
    [ -n "${DISPLAY:-}${WAYLAND_DISPLAY:-}" ] || return 1
    GLIBC=$(ldd --version 2>/dev/null | head -n1 | awk '{print $NF}')
    [ -n "$GLIBC" ] && [ "$(printf '%s\n2.39\n' "$GLIBC" | sort -V | head -n1)" = "2.39" ]
}

fetch_to() {
    if command -v curl >/dev/null 2>&1; then
        curl -fSL "$1" -o "$2"
    else
        wget -q "$1" -O "$2"
    fi
}

# Installs into ~/.local without sudo. Returns non-zero if the release has no AppImage.
install_appimage() {
    APP_URL="https://github.com/${REPO}/releases/download/${TAG}/Preen-${VERSION}-x86_64.AppImage"
    APP_TMP="${TMP_DIR}/Preen.AppImage"
    fetch_to "$APP_URL" "$APP_TMP" 2>/dev/null || return 1
    chmod +x "$APP_TMP"
    BIN_DIR="${HOME}/.local/bin"
    mkdir -p "$BIN_DIR" "${HOME}/.local/share/applications" "${HOME}/.local/share/icons/hicolor/scalable/apps"
    install -m755 "$APP_TMP" "${BIN_DIR}/Preen.AppImage"
    ln -sf Preen.AppImage "${BIN_DIR}/preen" # the AppImage runs the engine when given a command
    (cd "$TMP_DIR" && APPIMAGE_EXTRACT_AND_RUN=1 "${BIN_DIR}/Preen.AppImage" --appimage-extract usr/share/icons/hicolor/scalable/apps/preen.svg >/dev/null 2>&1 &&
        install -m644 squashfs-root/usr/share/icons/hicolor/scalable/apps/preen.svg "${HOME}/.local/share/icons/hicolor/scalable/apps/preen.svg") || true
    cat > "${HOME}/.local/share/applications/preen.desktop" <<DESKTOP
[Desktop Entry]
Type=Application
Name=Preen
GenericName=System Cleaner
Comment=Clean caches, uninstall apps, see what uses disk space and watch system health
Exec=${BIN_DIR}/Preen.AppImage
Icon=preen
Terminal=false
Categories=Qt;System;Utility;
StartupWMClass=preen-gui
DESKTOP
    command -v fusermount3 >/dev/null 2>&1 || command -v fusermount >/dev/null 2>&1 ||
        warn "FUSE is not installed; if Preen does not start, install fuse3 or run it with APPIMAGE_EXTRACT_AND_RUN=1."
}

MODE="cli"
if [ "$PREFER_CLI" != "true" ]; then
    if deb_supported; then
        MODE="deb"
    elif appimage_supported; then
        MODE="appimage"
    elif command -v apt-get >/dev/null 2>&1; then
        say "No desktop session found, or this system is older than Ubuntu 24.04. Installing the command-line engine."
    fi
fi
IS_DEBIAN_BASED="false"
[ "$MODE" = "deb" ] && IS_DEBIAN_BASED="true"

TMP_DIR="$(mktemp -d -t preen-install.XXXXXX)"
cleanup() {
    rm -rf "$TMP_DIR"
}
trap cleanup EXIT

if [ "$MODE" = "appimage" ]; then
    say "Installing the desktop app (AppImage) into ~/.local..."
    if ! install_appimage; then
        warn "This release has no AppImage. Installing the command-line engine instead."
        MODE="cli"
    fi
fi

if [ "$MODE" = "deb" ]; then
    say "Debian/Ubuntu detected. Installing desktop package (.deb)..."
    DEB_URL="https://github.com/${REPO}/releases/download/${TAG}/preen_${VERSION}_amd64.deb"
    DEB_FILE="${TMP_DIR}/preen_${VERSION}_amd64.deb"

    if command -v curl >/dev/null 2>&1; then
        curl -fSL "$DEB_URL" -o "$DEB_FILE"
    else
        wget -q "$DEB_URL" -O "$DEB_FILE"
    fi

    if [ -n "$SUDO" ]; then
        $SUDO apt-get install -y "$DEB_FILE"
    else
        apt-get install -y "$DEB_FILE"
    fi
elif [ "$MODE" = "cli" ]; then
    say "Installing standalone Preen CLI binary..."
    BIN_URL="https://github.com/${REPO}/releases/download/${TAG}/preen-linux-${BIN_ARCH}"
    BIN_FILE="${TMP_DIR}/preen"

    if command -v curl >/dev/null 2>&1; then
        curl -fSL "$BIN_URL" -o "$BIN_FILE"
    else
        wget -q "$BIN_URL" -O "$BIN_FILE"
    fi
    chmod +x "$BIN_FILE"

    # Determine destination directory
    TARGET_DIR="/usr/local/bin"
    if [ -n "$SUDO" ]; then
        $SUDO install -Dm755 "$BIN_FILE" "${TARGET_DIR}/preen"
    elif [ "$(id -u)" -eq 0 ]; then
        install -Dm755 "$BIN_FILE" "${TARGET_DIR}/preen"
    else
        TARGET_DIR="${HOME}/.local/bin"
        mkdir -p "$TARGET_DIR"
        install -Dm755 "$BIN_FILE" "${TARGET_DIR}/preen"
        case ":$PATH:" in
            *:"$TARGET_DIR":*) ;;
            *)
                echo ""
                warn "${TARGET_DIR} is not in your PATH."
                echo "Add it with: export PATH=\"\$HOME/.local/bin:\$PATH\""
                ;;
        esac
    fi
fi

echo ""
success "Preen ${TAG} installed successfully!"
echo ""
echo "Quick start:"
echo "  preen clean --dry-run      # Preview reclaimable system space"
echo "  preen status --watch       # Real-time telemetry dashboard"
echo "  preen uninstall --list     # View installed applications"
echo "  preen --help               # View all commands and flags"
if [ "$MODE" = "deb" ]; then
    echo "  preen-gui                  # Launch the desktop app"
elif [ "$MODE" = "appimage" ]; then
    echo "  Preen.AppImage             # Launch the desktop app (also in your app menu)"
    case ":$PATH:" in *:"$HOME/.local/bin":*) ;; *) warn "Add ~/.local/bin to your PATH to run preen from a terminal." ;; esac
fi
echo ""
